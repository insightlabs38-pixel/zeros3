package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func lookup146MakeRun(t *testing.T, s *Store, dir string, name string, packNo uint32, tierName tier, rows [][]byte) (packInfo, *locIndex, [][32]byte) {
	t.Helper()
	b, e := s.newPackBuilder(tierName, nil, len(rows))
	if e != nil {
		t.Fatal(e)
	}
	keys := make([][32]byte, 0, len(rows))
	for _, q := range rows {
		d := sha256.Sum256(q)
		b.Add(d, q)
		keys = append(keys, d)
	}
	staged, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierName, staged, entries)
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(info.path)
	if e != nil {
		t.Fatal(e)
	}
	identity, e := readPackIndexIdentity(f, info.size)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	recs := make([]locRec, len(entries))
	for i := range entries {
		recs[i] = mkLocRec(&entries[i], 0, tierName)
	}
	ix := buildLocIndex(recs, func(*locRec, *locRec) { t.Fatal("unexpected in-pack duplicate") })
	var stats locRunStats
	w, e := newLocRunWriter(dir, len(ix.recs))
	if e != nil {
		t.Fatal(e)
	}
	for i := range ix.recs {
		if e = w.add(&ix.recs[i]); e != nil {
			t.Fatal(e)
		}
	}
	w.packs = []locRunPack{{info: info, indexCRC: identity.indexCRC, rows: len(ix.recs)}}
	run, e := w.finish(dir, name, &stats)
	if e != nil {
		t.Fatal(e)
	}
	// Reopen the actual run from disk, as in native startup.
	rr, e := openLocRun(dir, name, &stats)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { rr.f.Close(); run.f.Close() })
	lv := &locRunLevel{run: rr, bind: []uint32{packNo}, paths: []string{info.path}}
	return info, &locIndex{run: lv}, keys
}
func lookup146Combined(t *testing.T, dir string, infos []packInfo, bind []uint32) *locIndex {
	t.Helper()
	var recs []locRec
	var packs []locRunPack
	var paths []string
	for i, info := range infos {
		_, es, e := loadPackFile(info.path)
		if e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(info.path)
		if e != nil {
			t.Fatal(e)
		}
		identity, e := readPackIndexIdentity(f, info.size)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		packs = append(packs, locRunPack{info: info, indexCRC: identity.indexCRC, rows: len(es)})
		paths = append(paths, info.path)
		for k := range es {
			recs = append(recs, mkLocRec(&es[k], uint32(i), info.tier))
		}
	}
	slices.SortFunc(recs, func(a, b locRec) int { return cmpLocRec(&a, &b) })
	var stats locRunStats
	w, e := newLocRunWriter(dir, len(recs))
	if e != nil {
		t.Fatal(e)
	}
	for i := range recs {
		if e = w.add(&recs[i]); e != nil {
			t.Fatal(e)
		}
	}
	w.packs = packs
	name := "r0000000000000004.zlr"
	run, e := w.finish(dir, name, &stats)
	if e != nil {
		t.Fatal(e)
	}
	rr, e := openLocRun(dir, name, &stats)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { rr.f.Close(); run.f.Close() })
	return &locIndex{run: &locRunLevel{run: rr, bind: bind, paths: paths}}
}

func TestBacklogLookup146(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	p, e := os.ReadFile(filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	var rows [][]byte
	for off := 0; off+64 <= len(p) && len(rows) < 220000; off += 64 {
		q := p[off : off+64]
		h := sha256.Sum256(q)
		if !seen[h] {
			seen[h] = true
			rows = append(rows, q)
		}
	}
	if len(rows) < 180000 {
		t.Fatalf("unique rows %d", len(rows))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dir := t.TempDir()
	// Two actual persisted native runs with a substantial overlapping region.
	// A warm older pack and hot newer pack establish actual tier preference.
	p0, ix0, k0 := lookup146MakeRun(t, s, dir, "r0000000000000001.zlr", 0, tierWarm, rows[:120000])
	p1, ix1, k1 := lookup146MakeRun(t, s, dir, "r0000000000000002.zlr", 1, tierHot, rows[60000:])
	st := &packState{packs: []packInfo{p0, p1}, levels: []*locIndex{ix0, ix1}}
	for _, q := range [][][32]byte{k0, k1} {
		for i, h := range q {
			if i%251 == 0 {
				got, ok := st.lookup(h)
				if !ok {
					t.Fatal("positive missing")
				}
				p, e := st.readPacked(h, got)
				if e != nil || sha256.Sum256(p) != h {
					t.Fatal("actual packed body identity", e)
				}
			}
		}
	}
	// Reclaim markers must prefer the surviving copy, including overlap.
	ret := st.withoutPacks([]int32{1})
	fbLevel := &locRunLevel{run: ix1.run.run, bind: []uint32{1}, paths: []string{p1.path}}
	fbLevel.rebuild(fmt.Errorf("test explicit rebuild of derived locator"))
	fallback := &packState{packs: st.packs, levels: []*locIndex{ix0, {run: fbLevel}}}
	p2, _, _ := lookup146MakeRun(t, s, dir, "r0000000000000003.zlr", 0, tierHot, rows[70000:80000])
	combined := lookup146Combined(t, dir, []packInfo{p1, p2}, []uint32{1, 0})
	sameRun := &packState{packs: []packInfo{p2, p1}, levels: []*locIndex{combined}}
	sameRet := sameRun.withoutPacks([]int32{0})
	for _, lane := range []struct {
		name  string
		state *packState
		mode  int
	}{
		{"all-positive", st, 0},
		{"mixed", st, 1},
		{"negative", st, 2},
		{"retired-hot", ret, 0},
		{"derived-fallback", fallback, 0},
		{"resident-positive", s.packSnap(), 0},
		{"resident-mixed", s.packSnap(), 1},
		{"same-run-rebound", sameRun, 0},
		{"same-run-retired", sameRet, 0},
	} {
		t.Run(lane.name, func(t *testing.T) {
			queries := make([][32]byte, 160000)
			for i := range queries {
				h := sha256.Sum256(rows[(i*7919)%len(rows)])
				if lane.mode == 2 || lane.mode == 1 && i%2 == 0 {
					var b [16]byte
					binary.LittleEndian.PutUint64(b[:8], uint64(i))
					binary.LittleEndian.PutUint64(b[8:], 0xfedcba9876543210)
					h = sha256.Sum256(b[:])
				}
				queries[i] = h
			}
			// Exact existing pointer API is the oracle; no weakened row checks.
			var expected uint64
			for _, h := range queries {
				r := lane.state.best(&h)
				got, ok := lane.state.lookup(h)
				if (r != nil) != ok || ok && r.loc() != got {
					t.Fatalf("lookup differs %x", h)
				}
				if ok {
					expected += got.off + uint64(got.pack) + 1
				}
			}
			for rep := 0; rep < 6; rep++ {
				for k := 0; k < 2; k++ {
					legacy := (k+rep)%2 == 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var check uint64
					if legacy {
						for _, h := range queries {
							if row := lane.state.best(&h); row != nil {
								loc := row.loc()
								check += loc.off + uint64(loc.pack) + 1
							}
						}
					} else {
						for _, h := range queries {
							if loc, ok := lane.state.lookup(h); ok {
								check += loc.off + uint64(loc.pack) + 1
							}
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if check != expected {
						t.Fatal("result differs")
					}
					t.Logf("rep=%d legacy=%t queries=%d found_sum=%d ns/op=%d B/op=%.2f allocs/op=%.3f", rep, legacy, len(queries), expected, elapsed.Nanoseconds()/int64(len(queries)), float64(b.TotalAlloc-a.TotalAlloc)/float64(len(queries)), float64(b.Mallocs-a.Mallocs)/float64(len(queries)))
				}
			}
		})
	}
}
