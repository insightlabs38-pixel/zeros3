package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type graph269Delta struct {
	n, net int64
	dt     tierDelta
}
type graph269Root struct {
	data []byte
	sign int64
	t    tier
}
type graph269Leaf struct {
	rows []byte
	net  int64
	dt   tierDelta
}

func graph269Add(m map[[32]byte]*graph269Delta, k [32]byte, n, net int64, dt tierDelta) bool {
	e := m[k]
	if e == nil {
		e = &graph269Delta{n: n}
		m[k] = e
	} else if e.n != n {
		return false
	}
	e.net += net
	for i, v := range dt {
		e.dt[i] += v
	}
	return true
}
func graph269Rows(m map[[32]byte]*graph269Delta, rows []byte, net int64, dt tierDelta) bool {
	for ; len(rows) > 0; rows = rows[manifestBinChunk:] {
		if !graph269Add(m, [32]byte(rows[:32]), int64(binary.LittleEndian.Uint32(rows[32:])), net, dt) {
			return false
		}
	}
	return true
}
func graph269Walk(s *Store, roots []graph269Root, shared, cohort bool) (map[[32]byte]*graph269Delta, int, int, error) {
	m := map[[32]byte]*graph269Delta{}
	leaves := map[[32]byte]*graph269Leaf{}
	var h *packHandles
	if shared {
		h = &packHandles{}
		defer h.close()
	}
	get := s.listNodeStored(h)
	rows, examined := 0, 0
	for _, v := range roots {
		var dt tierDelta
		dt[v.t] = v.sign
		ok := true
		if !cohort {
			_, raw, e := expandManifest(v.data, false, false, nil, get, func(r *listRef, _ []byte, e error) {
				if e == nil {
					ok = ok && graph269Add(m, r.sum, int64(r.n), v.sign, dt)
				}
			})
			if e != nil {
				return nil, 0, 0, e
			}
			rows += len(raw) / manifestBinChunk
			examined += len(raw) / manifestBinChunk
			ok = ok && graph269Rows(m, raw, v.sign, dt)
		} else {
			man, tail, e := decodePagedManifest(v.data, false, false, nil)
			if e != nil {
				return nil, 0, 0, e
			}
			l := &man.pages.list
			e = listWalk(l, 0, 0, l.bytes, get, func(r *listRef, data, nodeRows []byte, _ int64, e error) {
				if e != nil {
					return
				}
				ok = ok && graph269Add(m, r.sum, int64(r.n), v.sign, dt)
				if r.level == 0 {
					examined += len(nodeRows) / manifestBinChunk
					leaf := leaves[r.sum]
					if leaf == nil {
						leaf = &graph269Leaf{rows: bytes.Clone(nodeRows)}
						leaves[r.sum] = leaf
					} else if !bytes.Equal(leaf.rows, nodeRows) {
						ok = false
						return
					}
					leaf.net += v.sign
					leaf.dt[v.t] += v.sign
				}
			})
			if e != nil {
				return nil, 0, 0, e
			}
			n := len(tail) / manifestBinChunk
			rows += n
			examined += n
			ok = ok && graph269Rows(m, tail, v.sign, dt)
		}
		if !ok {
			panic("exact valid list row disagreement")
		}
	}
	for _, leaf := range leaves {
		rows += len(leaf.rows) / manifestBinChunk
		if !graph269Rows(m, leaf.rows, leaf.net, leaf.dt) {
			panic("exact valid aggregated row disagreement")
		}
	}
	return m, rows, examined, nil
}
func TestBacklogGraph269LeafCohorts(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path string
		size int
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20},
	} {
		t.Run(filepath.Base(v.path), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, v.size)
			for off := 0; off < len(body); {
				off += copy(body[off:], raw)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			var roots []graph269Root
			for i := 0; i < 24; i++ {
				data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || !isPagedManifest(data) {
					t.Fatal("actual paged source", e)
				}
				sign := int64(1)
				if i%2 == 0 {
					sign = -1
				}
				roots = append(roots, graph269Root{data, sign, tierHot})
				extra := raw[i*1024 : (i+1)*1024]
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, mix := range []bool{false, true} {
				if mix {
					for i := range roots {
						switch i % 3 {
						case 0:
							roots[i].t = tierWarm
						case 1:
							roots[i].t = tierCold
						case 2:
							roots[i].t = tierHot
						}
					}
				}
				for _, shared := range []bool{false, true} {
					a, ar, ax, e := graph269Walk(s, roots, shared, false)
					if e != nil {
						t.Fatal(e)
					}
					b, br, bx, e := graph269Walk(s, roots, shared, true)
					if e != nil || !reflect.DeepEqual(a, b) || ax != bx {
						t.Fatal("all exact signed data nodes including zero net", e)
					}
					t.Logf("family=%s mix=%t memo=%t events_original=%d cohort_updates=%d examined=%d distinct=%d", filepath.Base(v.path), mix, shared, ar, br, ax, len(a))
					for rep := 0; rep < 4; rep++ {
						for _, cohort := range []bool{rep%2 == 1, rep%2 == 0} {
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							for i := 0; i < 16; i++ {
								m, _, _, e := graph269Walk(s, roots, shared, cohort)
								if e != nil {
									t.Fatal(e)
								}
								runtime.KeepAlive(m)
							}
							d := time.Since(at)
							runtime.ReadMemStats(&b)
							t.Logf("family=%s mix=%t memo=%t rep=%d cohort=%t wall=%s alloc=%d", filepath.Base(v.path), mix, shared, rep, cohort, d, b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
			}
		})
	}
}
