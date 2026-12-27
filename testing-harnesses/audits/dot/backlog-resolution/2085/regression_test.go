package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogFixedExperiment2085(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	must(err)
	root, err := s.FileTreeCreate()
	must(err)
	tree := root.Tree
	var roots []*FileTreeRoot
	var bodies [][]byte
	for i := 0; i < 4; i++ {
		want := bytes.Repeat([]byte(fmt.Sprintf("exact run generation %d\n", i)), 67+i)
		w, e := s.FileTreeOpen(tree, root.Gen)
		must(e)
		f, e := w.OpenFile("state", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
		must(e)
		n, e := f.WriteAt(want, 0)
		must(e)
		if n != len(want) {
			t.Fatal("short write")
		}
		must(f.Close())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
		bodies = append(bodies, want)
	}
	roles := []ExperimentRole{{Member: "training", Role: "data"}, {Member: "validation", Role: "data"}, {Member: "live", Role: "data"}}
	x := &ExperimentRequest{Roles: roles}
	a, e := expMember("training=tree:"+tree+"@"+fmt.Sprint(roots[0].Gen), x)
	must(e)
	b, e := expMember("validation=tree:"+tree+"@"+fmt.Sprint(roots[1].Gen), x)
	must(e)
	c, e := expMember("live=tree:"+tree, x)
	must(e)
	if a.ID != tree || b.ID != tree || c.ID != tree || len(x.Fixed) != 2 {
		t.Fatal("CLI fixed parse")
	}
	for _, spec := range []string{"bad=tree:" + tree + "@0", "bad=tree:" + tree + "@bad", "bad=tree:" + tree + "@1@2", "training=tree:" + tree + "@2"} {
		if _, e := expMember(spec, x); e == nil {
			t.Fatalf("accepted %s", spec)
		}
	}
	req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "backlog-fixed-capsule", Members: []CaptureMember{a, b, c}, Experiment: x}
	got, e := s.CaptureTake(req, nil)
	must(e)
	check := func(gen uint64, wanted []int) {
		t.Helper()
		g, e := s.ExperimentShow(req.Series, gen, true)
		must(e)
		if len(g.Capture.Members) != len(wanted) || len(g.Parts) != len(wanted) {
			t.Fatal("member count")
		}
		for i, j := range wanted {
			r := roots[j]
			m := g.Capture.Members[i]
			p := g.Parts[i]
			if m.Generation != r.Gen || m.Commitment != fmt.Sprintf("%x", r.commit) || p.Generation != r.Gen || p.Commitment != m.Commitment || m.Made {
				t.Fatalf("member %d exact generation %d was %+v / %+v", i, r.Gen, m, p)
			}
		}
		for _, a := range g.Available {
			if !a.Ready {
				t.Fatalf("not ready %+v", a)
			}
		}
	}
	check(got.Generation, []int{0, 1, 3})
	again, e := s.CaptureTake(req, nil)
	must(e)
	if !again.Present || again.Commitment != got.Commitment {
		t.Fatal("idempotence")
	}
	take := CaptureRequest{Version: captureVersion, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{Fixed: map[string]uint64{"training": roots[2].Gen}}}
	second, e := s.CaptureTake(take, nil)
	must(e)
	check(second.Generation, []int{2, 3, 3})
	// Fixed members are per operation, not silently inherited.
	third, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: req.Series, Operation: newUUIDv7()}, nil)
	must(e)
	check(third.Generation, []int{3, 3, 3})
	for _, sel := range []map[string]uint64{{"unknown": 1}, {"training": 0}, {"training": roots[3].Gen + 100}} {
		bad := CaptureRequest{Version: captureVersion, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{Fixed: sel}}
		if _, e := s.CaptureTake(bad, nil); e == nil {
			t.Fatalf("accepted invalid fixed %+v", sel)
		}
		h, e := s.CaptureAt(req.Series, 0, false)
		must(e)
		if h.Generation != third.Generation {
			t.Fatal("invalid request advanced")
		}
	}
	// Existing generations remain pinned by actual durable capsule roots.
	if e := s.FileTreeDeleteGeneration(tree, roots[0].Gen); e == nil {
		t.Fatal("deleted retained historical generation")
	}
	_, e = s.FileTreeRetain(tree, 1)
	must(e)
	for _, r := range roots {
		if _, e := s.FileTreeRootAt(tree, r.Gen); e != nil {
			t.Fatal("retention lost capsule generation", r.Gen, e)
		}
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	check(got.Generation, []int{0, 1, 3})
	dest := filepath.Join(t.TempDir(), "restore")
	rec, e := s.ExperimentRestore(req.Series, got.Generation, dest, false)
	must(e)
	if !rec.Recovered {
		t.Fatalf("restore %+v", rec)
	}
	for i, j := range []int{0, 1, 3} {
		p := filepath.Join(dest, roles[i].Member, "state")
		v, e := os.ReadFile(p)
		must(e)
		if !bytes.Equal(v, bodies[j]) {
			t.Fatal("restored wrong fixed bytes", p)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual historical gens=%d,%d live=%d, next explicit=%d, ordinary head=%d; retained, reopened and independently restored exact bytes", roots[0].Gen, roots[1].Gen, roots[3].Gen, roots[2].Gen, roots[3].Gen)
}
