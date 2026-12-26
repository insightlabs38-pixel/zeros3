package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type retainRoot1626 struct {
	gen     uint64
	created time.Time
	commit  [32]byte
}

// Reference policy only: retain at least newest N regardless of wall clock;
// older generations become eligible at the existing lifecycle UTC boundary.
// No discover-and-delete across arbitrary tree kinds or ownership graphs.
func agePlan1626(roots []retainRoot1626, now time.Time, days, keep int) ([]retainRoot1626, error) {
	if days <= 0 || keep < 1 {
		return nil, fmt.Errorf("positive age and count floor required")
	}
	for i, r := range roots {
		if r.gen == 0 || r.created.IsZero() || i > 0 && r.gen <= roots[i-1].gen {
			return nil, fmt.Errorf("incomplete generation inventory")
		}
	}
	var out []retainRoot1626
	for _, r := range roots[:max(0, len(roots)-keep)] {
		if !lifecycleMidnight(r.created, days).After(now) {
			out = append(out, r)
		}
	}
	return out, nil
}

func TestBacklogTypedRetention1626(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	tr, e := s.FileTreeCreate()
	ok(e)
	tree, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	ok(e)
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	var vu, tu []retainRoot1626
	vv := map[uint64][]byte{}
	tv := map[uint64][]byte{}
	for i := 0; i < 7; i++ {
		body := source[i*4096 : (i+1)*4096]
		n, e := w.WriteAt(body, 0)
		ok(e)
		if n != len(body) {
			t.Fatal("volume short")
		}
		r, e := w.Commit()
		ok(e)
		vu = append(vu, retainRoot1626{r.Gen, r.Created, r.commit})
		vv[r.Gen] = bytes.Clone(body)
		f, e := tree.OpenFile("body", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0600)
		ok(e)
		n, e = f.WriteAt(body, 0)
		ok(e)
		if n != len(body) {
			t.Fatal("tree short")
		}
		ok(f.Close())
		r2, e := tree.Commit()
		ok(e)
		tu = append(tu, retainRoot1626{r2.Gen, r2.Created, r2.commit})
		tv[r2.Gen] = bytes.Clone(body)
	}
	ok(w.Close())
	ok(tree.Close())
	// Hold one old generation of each actual native root; no other caller's
	// roots are considered. Inventory includes the original empty generation.
	vread, e := s.VolumeOpenReader(v.Volume, vu[0].gen)
	ok(e)
	tread, e := s.FileTreeOpenReader(tr.Tree, tu[0].gen)
	ok(e)
	for _, arm := range []struct {
		name, id string
		actual   []retainRoot1626
		list     func(string) ([]uint64, error)
		get      func(string, uint64) (retainRoot1626, error)
		del      func(string, uint64) error
	}{
		{"volume", v.Volume, vu, s.VolumeGenerations, func(id string, g uint64) (retainRoot1626, error) {
			r, e := s.VolumeRootAt(id, g)
			if e != nil {
				return retainRoot1626{}, e
			}
			return retainRoot1626{r.Gen, r.Created, r.commit}, nil
		}, s.VolumeDeleteGeneration},
		{"tree", tr.Tree, tu, s.FileTreeGenerations, func(id string, g uint64) (retainRoot1626, error) {
			r, e := s.FileTreeRootAt(id, g)
			if e != nil {
				return retainRoot1626{}, e
			}
			return retainRoot1626{r.Gen, r.Created, r.commit}, nil
		}, s.FileTreeDeleteGeneration},
	} {
		gens, e := arm.list(arm.id)
		ok(e)
		roots := make([]retainRoot1626, 0, len(gens))
		for _, g := range gens {
			r, e := arm.get(arm.id, g)
			ok(e)
			roots = append(roots, r)
		}
		now := roots[len(roots)-1].created
		early, e := agePlan1626(roots, now, 30, 2)
		ok(e)
		if len(early) != 0 {
			t.Fatal("young root eligible")
		}
		late := lifecycleMidnight(now, 30)
		due, e := agePlan1626(roots, late, 30, 2)
		ok(e)
		if len(due) != len(roots)-2 || due[len(due)-1].gen >= roots[len(roots)-2].gen {
			t.Fatal("keep floor")
		}
		var deleted, busy []uint64
		for _, r := range due {
			cur, e := arm.get(arm.id, r.gen)
			ok(e)
			if cur.commit != r.commit {
				t.Fatal("plan identity changed")
			}
			e = arm.del(arm.id, r.gen)
			if errors.Is(e, errVolumeBusy) {
				busy = append(busy, r.gen)
				continue
			}
			ok(e)
			deleted = append(deleted, r.gen)
		}
		left, e := arm.list(arm.id)
		ok(e)
		if len(busy) != 1 || busy[0] != arm.actual[0].gen || !slices.Equal(left, []uint64{busy[0], roots[len(roots)-2].gen, roots[len(roots)-1].gen}) {
			t.Fatal("actual generation holds or kept floor", arm.name, left, busy)
		}
		t.Logf("retention1626 kind=%s actual=%d due=%d deleted=%v busy=%v remaining=%v", arm.name, len(roots), len(due), deleted, busy, left)
	}
	b := make([]byte, 4096)
	n, e := vread.ReadAt(b, 0)
	ok(e)
	if n != len(b) || !bytes.Equal(b, vv[vu[0].gen]) {
		t.Fatal("held volume")
	}
	f, e := tread.Open("body")
	ok(e)
	n, e = f.ReadAt(b, 0)
	ok(e)
	if n != len(b) || !bytes.Equal(b, tv[tu[0].gen]) {
		t.Fatal("held tree")
	}
	ok(vread.Close())
	ok(tread.Close())
	// A later pass can prune the formerly pinned generation, not the newest two.
	ok(s.VolumeDeleteGeneration(v.Volume, vu[0].gen))
	ok(s.FileTreeDeleteGeneration(tr.Tree, tu[0].gen))
	for _, x := range vu[len(vu)-2:] {
		r, e := s.VolumeOpenReader(v.Volume, x.gen)
		ok(e)
		n, e = r.ReadAt(b, 0)
		ok(e)
		if n != len(b) || !bytes.Equal(b, vv[x.gen]) {
			t.Fatal("volume floor body")
		}
		ok(r.Close())
	}
	for _, x := range tu[len(tu)-2:] {
		r, e := s.FileTreeOpenReader(tr.Tree, x.gen)
		ok(e)
		f, e := r.Open("body")
		ok(e)
		n, e = f.ReadAt(b, 0)
		ok(e)
		if n != len(b) || !bytes.Equal(b, tv[x.gen]) {
			t.Fatal("tree floor body")
		}
		ok(r.Close())
	}
	rep, e := s.Verify(true)
	ok(e)
	if !rep.OK() {
		t.Fatal(rep.Issues)
	}
}

func TestBacklogTypedRetentionReference1626(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	// Out-of-order time stamps from a backward clock do not make newest
	// generations disposable; generation ordinals anchor the floor.
	rows := []retainRoot1626{{gen: 1, created: t0}, {gen: 2, created: t0.AddDate(0, 0, 20)}, {gen: 3, created: t0}, {gen: 4, created: t0.AddDate(0, 0, -10)}}
	due := lifecycleMidnight(t0, 30)
	got, e := agePlan1626(rows, due, 30, 2)
	if e != nil || len(got) != 1 || got[0].gen != 1 {
		t.Fatal(got, e)
	}
	got, e = agePlan1626(rows, due.Add(-time.Nanosecond), 30, 2)
	if e != nil || len(got) != 0 {
		t.Fatal(got, e)
	}
	if _, e = agePlan1626([]retainRoot1626{rows[1], rows[0]}, due, 30, 2); e == nil {
		t.Fatal("incomplete ordinal accepted")
	}
	if _, e = agePlan1626(rows, due, 30, 0); e == nil {
		t.Fatal("no head protection")
	}
}
