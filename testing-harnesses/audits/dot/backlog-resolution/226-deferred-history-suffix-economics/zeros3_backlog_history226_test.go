package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type hist226Base struct {
	payload []byte
	strs    []string
	suffix  []*historyVersionEntry
}

// Reference: validated immutable base bytes plus separately owned appended
// history rows. The base is copied explicitly to price ownership; no raw
// page lifetime assumption, no change to the native append/commit path.
func hist226Deferred(payload []byte, strs []string, newRows []*historyVersionEntry) (hist226Base, error) {
	// Existing complete framing scan, no point selected or early termination.
	// The source generation's strings remain owned for the experiment.
	if _, _, e := scanNamespaceHistory(payload, nil, strs, nil, "", true, true); e != nil {
		return hist226Base{}, e
	}
	return hist226Base{payload: bytes.Clone(payload), strs: strs, suffix: append([]*historyVersionEntry(nil), newRows...)}, nil
}
func (h hist226Base) materialize() ([]*historyVersionEntry, error) {
	g := &nsGen{strs: h.strs}
	rows, e := g.decodeHistory(h.payload)
	if e != nil {
		return nil, e
	}
	return append(rows, h.suffix...), nil
}
func TestBacklogHistory226Deferred(t *testing.T) {
	for _, depth := range []int{8, 64, 256} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const nkeys = 24
			// These are actual distinct history identities and their retained rows,
			// not a synthetic encoded-record generator.
			for k := 0; k < nkeys; k++ {
				key := fmt.Sprintf("stream/%03d", k)
				for j := 0; j <= depth; j++ {
					if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("history %d/%d", k, j)), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			type item struct {
				payload []byte
				strs    []string
				suffix  [2][]*historyVersionEntry
				want    [2][]*historyVersionEntry
			}
			vars := make([]item, nkeys)
			for k := 0; k < nkeys; k++ {
				key := fmt.Sprintf("stream/%03d", k)
				s.mu.Lock()
				_, raw, disk, e := s.histSourceCK(nsKey("b", key))
				if e != nil || !disk {
					s.mu.Unlock()
					t.Fatal("not persisted", key, e)
				}
				vars[k].payload = bytes.Clone(raw)
				vars[k].strs = append([]string(nil), s.ns.hist.g.strs...)
				s.mu.Unlock()
				for j := 0; j < 8; j++ {
					if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("appended %d/%d", k, j)), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
					if j == 0 || j == 7 {
						v := 0
						if j == 7 {
							v = 1
						}
						rows, _, e := s.ListVersions("b", key)
						if e != nil || len(rows) != depth+j+1 {
							t.Fatal(key, e, len(rows))
						}
						vars[k].want[v] = rows
						vars[k].suffix[v] = append([]*historyVersionEntry(nil), rows[depth:]...)
						h, e := hist226Deferred(vars[k].payload, vars[k].strs, vars[k].suffix[v])
						if e != nil {
							t.Fatal(e)
						}
						got, e := h.materialize()
						if e != nil || !reflect.DeepEqual(got, rows) {
							t.Fatal("exact merged history", key, e)
						}
					}
				}
			}
			var rawBytes int
			for _, v := range vars {
				rawBytes += len(v.payload)
			}
			t.Logf("depth=%d real_keys=%d encoded_base_bytes=%d", depth, nkeys, rawBytes)
			for _, suffix := range []int{0, 1} {
				for _, readPct := range []int{0, 10, 50, 100} {
					for rep := 0; rep < 3; rep++ {
						for _, deferMerge := range []bool{rep%2 == 1, rep%2 == 0} {
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							const ops = 2048
							for i := 0; i < ops; i++ {
								v := vars[i%nkeys]
								var rows []*historyVersionEntry
								if deferMerge {
									h, e := hist226Deferred(v.payload, v.strs, v.suffix[suffix])
									if e != nil {
										t.Fatal(e)
									}
									if i%100 < readPct {
										rows, e = h.materialize()
										if e != nil {
											t.Fatal(e)
										}
									}
								} else {
									g := &nsGen{strs: v.strs}
									rows, e = g.decodeHistory(v.payload)
									if e != nil {
										t.Fatal(e)
									}
									rows = append(rows, v.suffix[suffix]...)
								}
								if rows != nil && (len(rows) != len(v.want[suffix]) || rows[len(rows)-1].seq != v.want[suffix][len(v.want[suffix])-1].seq) {
									t.Fatal("history length or order")
								}
							}
							wall := time.Since(at)
							runtime.ReadMemStats(&z)
							t.Logf("depth=%d suffix=%d read_pct=%d rep=%d deferred=%t ops=%d wall=%s alloc=%d mallocs=%d", depth, []int{1, 8}[suffix], readPct, rep, deferMerge, ops, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
						}
					}
				}
			}
			// Native oracle remains valid after actual independent reopen.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for k, v := range vars {
				key := fmt.Sprintf("stream/%03d", k)
				rows, _, e := s.ListVersions("b", key)
				if e != nil || !reflect.DeepEqual(rows, v.want[1]) {
					t.Fatal("native reopen", key, e)
				}
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
		})
	}
}
