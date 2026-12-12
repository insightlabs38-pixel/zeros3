package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

func ma2019DryStock(s *Store, ids []string) RemoteRecallReport {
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
func TestMA2019DryRecallSelectionExact(t *testing.T) {
	r := newDF22Remote(t)
	dir, want := df38Setup(t, r, "ma2019", 36, 4<<20)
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
		old := ma2019DryStock(s, filter)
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
		old := testing.AllocsPerRun(200, func() { ma2019DryStock(s, f.ids) })
		new := testing.AllocsPerRun(200, func() { s.remoteRecall(f.ids, false) })
		t.Logf("MA2019 dry %s packs=%d ids=%d alloc_old=%.2f alloc_new=%.2f", f.name, len(ids), len(f.ids), old, new)
		if f.name != "wide" && new != 0 {
			t.Fatalf("short or all dry-run allocated %f", new)
		}
	}
	old := ma2019DryStock(s, wide)
	got, e := s.remoteRecall(wide, true)
	if e != nil || got.Packs != old.Packs || got.Bytes != old.Bytes || got.DryRun {
		t.Fatalf("apply stock selection %+v updated %+v %v", old, got, e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	df38Read(t, dir, want)
}
