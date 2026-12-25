package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func cpu958() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogSnapOrdinal958(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_958_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	const keys = 4096
	key := func(i int) string { return fmt.Sprintf("family/%04d/item-%05d", i/128, i) }
	body := func(i, ep int) []byte { off := ((i%1024)*353 + ep*7919) % (len(raw) - 256); return raw[off : off+256] }
	versions := make([]int, keys)
	put := func(i, ep int) {
		b := body(i, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		versions[i] = ep
	}
	for i := range keys {
		put(i, 0)
	}
	snaps := 0
	for _, target := range []int{4, 16} {
		for snaps < target {
			for j := 0; j < 64; j++ {
				put((j*127+snaps*59)%keys, snaps+1)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil || len(entries) != keys {
				t.Fatal("snapshot", len(entries), e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
			snaps++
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
		rr, rep := graph271Mark(t, s, true, false)
		if s.graph == nil {
			t.Fatal("graph", rep.GraphMark)
		}
		full, e := s.reachabilityScan(false, nil)
		if e != nil || !full.OK() {
			t.Fatal("full native", e, full.Issues)
		}
		c, m := graph271Sets(rr)
		fc, fm := graph271Sets(full)
		if !maps.Equal(c, fc) || !maps.Equal(m, fm) {
			t.Fatal("native membership")
		}
		g := s.graph
		// Exact native tuples (including odd UUID and tier) are interned by
		// value, independent of mutable rcTable ordinals.
		ids := slices.Sorted(maps.Keys(g.snaps))
		for trial := 0; trial < 3; trial++ {
			runtime.GC()
			var ma, mb runtime.MemStats
			runtime.ReadMemStats(&ma)
			at, cp := time.Now(), cpu958()
			catalog := make([]graphSnapRoot, 0)
			ord := map[graphSnapRoot]uint32{}
			vectors := map[string][]uint32{}
			var count int
			for _, id := range ids {
				sn := g.snaps[id]
				if !sn.kept {
					t.Fatal("fixture exceeds kept snapshot budget")
				}
				v := make([]uint32, 0, len(sn.roots))
				for _, r := range sn.roots {
					k, ok := ord[r]
					if !ok {
						k = uint32(len(catalog))
						catalog = append(catalog, r)
						ord[r] = k
					}
					v = append(v, k)
					count++
				}
				vectors[id] = v
			}
			encodeCPU := cpu958() - cp
			runtime.ReadMemStats(&mb)
			allocation := mb.TotalAlloc - ma.TotalAlloc
			var catalogBytes int
			for _, r := range catalog {
				catalogBytes += 32 + 16 + 1 + len(r.odd) + binary.MaxVarintLen32
			} // explicit conservative field budget, not Go struct compression
			// Simple exact variable-length representation: first vector raw varints,
			// subsequent snapshots encode consecutive unchanged ordinal runs or new literals.
			var wire []byte
			var prev []uint32
			for _, id := range ids {
				v := vectors[id]
				wire = binary.AppendUvarint(wire, uint64(len(v)))
				for i := 0; i < len(v); {
					if i < len(prev) && v[i] == prev[i] {
						end := i + 1
						for end < len(v) && end < len(prev) && v[end] == prev[end] {
							end++
						}
						wire = binary.AppendUvarint(wire, uint64(end-i)<<1)
						i = end
					} else {
						wire = binary.AppendUvarint(wire, uint64(v[i])<<1|1)
						i++
					}
				}
				prev = v
			}
			decStart := time.Now()
			var decoded []uint32
			pos := 0
			for _, id := range ids {
				n, k := binary.Uvarint(wire[pos:])
				if k < 1 {
					t.Fatal("length")
				}
				pos += k
				next := make([]uint32, 0, int(n))
				for len(next) < int(n) {
					x, k := binary.Uvarint(wire[pos:])
					if k < 1 {
						t.Fatal("row")
					}
					pos += k
					if x&1 == 1 {
						next = append(next, uint32(x>>1))
					} else {
						lo := len(next)
						hi := lo + int(x>>1)
						if hi <= lo || hi > len(decoded) || hi > int(n) {
							t.Fatal("run bound")
						}
						next = append(next, decoded[lo:hi]...)
					}
				}
				sn := g.snaps[id]
				if len(next) != sn.n || len(next) != len(sn.roots) {
					t.Fatal("root count")
				}
				for j, k := range next {
					if int(k) >= len(catalog) || catalog[k] != sn.roots[j] {
						t.Fatal("exact native root tuple", id, j)
					}
				}
				if !slices.Equal(next, vectors[id]) {
					t.Fatal("ordinal replay")
				}
				decoded = next
			}
			if pos != len(wire) {
				t.Fatal("terminal consumption")
			}
			tupleBytes := int64(count) * int64(unsafe.Sizeof(graphSnapRoot{}))
			vectorBytes := int64(count)*4 + int64(len(catalog))*int64(unsafe.Sizeof(graphSnapRoot{}))
			t.Logf("ordinal958 snapshots=%d trial=%d roots=%d unique=%d graph=%d tuplebytes=%d vectorbytes=%d wirebytes=%d catalogwirebudget=%d alloc=%d encodeCPU=%s totalwall=%s decodewall=%s", target, trial, count, len(catalog), rep.GraphBytes, tupleBytes, vectorBytes, len(wire), catalogBytes, allocation, encodeCPU, time.Since(at), time.Since(decStart))
		}

		for i := 0; i < keys; i += 137 {
			ent, m, e := s.headServed("b", key(i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, versions[i])) {
				t.Fatal("original body", i, e)
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("full deep", e, v.Issues)
		}
	}
}
