package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
	"time"
)

func ma2016DryStock(s *Store, ids []string) RemoteRecallReport {
	rep := RemoteRecallReport{DryRun: true}
	var todo []packInfo
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) == nil || len(ids) > 0 && !slices.Contains(ids, p.id) {
			continue
		}
		rep.Packs++
		rep.Bytes += p.size
		todo = append(todo, p)
	}
	return rep
}
func TestMA2016DryRecallSelectionExact(t *testing.T) {
	r := newDF22Remote(t)
	dir, want := df38Setup(t, r, "ma2016", 36, 4<<20)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rs, e := remoteStoreFor(dir)
	if e != nil {
		t.Fatal(e)
	}
	before := rs.snapshot()
	var ids []string
	for _, p := range s.packSnap().packs {
		if remoteBodyAt(p.path) != nil {
			ids = append(ids, p.id)
		}
	}
	if len(ids) < 33 {
		t.Fatalf("fixture has only %d offloaded packs", len(ids))
	}
	wide := append(slices.Clone(ids[:2]), ids[:2]...)
	for i := range 120 {
		wide = append(wide, fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "absent-%d", i))))
	}
	for _, filter := range [][]string{nil, ids[:1], ids[4:23], ids[:32], ids, wide, wide[4:]} {
		old := ma2016DryStock(s, filter)
		got, e := s.remoteRecall(filter, false)
		if e != nil || got != old {
			t.Fatalf("filter %d stock=%+v new=%+v %v", len(filter), old, got, e)
		}
	}
	end := rs.snapshot()
	if end.Gets != before.Gets || end.Puts != before.Puts {
		t.Fatalf("dry run moved payload")
	}
	for _, f := range []struct {
		name string
		ids  []string
	}{{"all", nil}, {"wide", wide}, {"small", ids[4:6]}} {
		old := testing.AllocsPerRun(200, func() { ma2016DryStock(s, f.ids) })
		new := testing.AllocsPerRun(200, func() { s.remoteRecall(f.ids, false) })
		t.Logf("MA2016 dry %s packs=%d ids=%d alloc_old=%.2f alloc_new=%.2f", f.name, len(ids), len(f.ids), old, new)
	}
	old := ma2016DryStock(s, wide)
	got, e := s.remoteRecall(wide, true)
	if e != nil || got.Packs != old.Packs || got.Bytes != old.Bytes || got.DryRun {
		t.Fatalf("apply stock selection %+v updated %+v %v", old, got, e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	df38Read(t, dir, want)
}
func TestMA2016SelectionWork(t *testing.T) {
	ids := make([]string, 65536)
	for i := range ids {
		ids[i] = fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "pack-id-%d", i)))
	}
	for _, shape := range []struct{ n, k, loops int }{{1024, 1, 2048}, {1024, 16, 512}, {1024, 64, 128}, {8192, 256, 4}, {32768, 4096, 1}, {65536, 16384, 1}} {
		keys := make([]string, shape.k)
		for i := range keys {
			keys[i] = ids[4*i]
		}
		want := 0
		for _, id := range ids[:shape.n] {
			if slices.Contains(keys, id) {
				want++
			}
		}
		timeLane := func(candidate bool) (time.Duration, int) {
			found := 0
			start := time.Now()
			for range shape.loops {
				var chosen recallSelection
				if candidate {
					chosen = recallIDs(keys, shape.n)
				}
				for _, p := range ids[:shape.n] {
					if candidate {
						if chosen.contains(p) {
							found++
						}
					} else if slices.Contains(keys, p) {
						found++
					}
				}
			}
			return time.Since(start), found
		}
		for i := range 3 {
			var b, c time.Duration
			var bn, cn int
			if i%2 == 0 {
				b, bn = timeLane(false)
				c, cn = timeLane(true)
			} else {
				c, cn = timeLane(true)
				b, bn = timeLane(false)
			}
			if bn != shape.loops*want || cn != bn {
				t.Fatalf("membership mismatch: %d/%d expected %d", bn, cn, shape.loops*want)
			}
			t.Logf("MA2016 model n=%d k=%d rep=%d baseline_us=%.2f candidate_us=%.2f", shape.n, shape.k, i, float64(b.Microseconds())/float64(shape.loops), float64(c.Microseconds())/float64(shape.loops))
		}
	}
}
