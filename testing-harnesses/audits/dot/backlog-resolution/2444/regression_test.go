package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestBacklogNativeExperimentProvenanceDiff2444(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	create := func(p []byte) *FileTreeRoot {
		r, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		must(expPut(w, "/data", p))
		r, e = w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	a := create(raw[:16<<10])
	b := create(raw[32<<10 : 48<<10])
	h := sha256.New()
	h.Write(raw[:1024])
	h.Write(raw[32<<10 : (32<<10)+1024])
	result := h.Sum(nil)
	o := create(result)
	series := newUUIDv7()
	take := func(new bool, builder string, from []string) *ExperimentRecord {
		req := CaptureRequest{Version: captureVersion, Series: series, New: new, Name: "provenance-study", Operation: newUUIDv7(), Members: []CaptureMember{
			{Name: "a", Kind: "tree", ID: a.Tree}, {Name: "b", Kind: "tree", ID: b.Tree}, {Name: "out", Kind: "tree", ID: o.Tree},
		}, Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "a", Role: "data"}, {Member: "b", Role: "data"}, {Member: "out", Role: "data", Builder: builder, From: from}}}}
		c, e := s.CaptureTake(req, nil)
		must(e)
		x, e := s.ExperimentShow(series, c.Generation, true)
		must(e)
		for _, v := range x.Available {
			if !v.Ready {
				t.Fatal("actual capsule not verified", v)
			}
		}
		return &x.ExperimentRecord
	}
	base := take(true, "prefix-digest-v1", []string{"a", "b"})
	same := take(false, "prefix-digest-v1", []string{"a", "b"})
	builder := take(false, "prefix-digest-v2", []string{"a", "b"})
	// Alter material outside this declared prefix-only stage's read set,
	// so output remains exactly the same despite a changed material identity.
	w, e := s.FileTreeOpen(a.Tree, a.Gen)
	must(e)
	f, e := w.OpenFile("/data", os.O_RDWR, 0644)
	must(e)
	_, e = f.WriteAt([]byte("changed material beyond read set"), 4096)
	must(e)
	must(f.Close())
	a, e = w.Commit()
	must(e)
	must(w.Close())
	material := take(false, "prefix-digest-v2", []string{"a", "b"})
	order := take(false, "prefix-digest-v2", []string{"b", "a"})
	removed := take(false, "prefix-digest-v2", nil)
	builderOnly := take(false, "prefix-digest-v3", nil)
	check := func(label string, p, q *ExperimentRecord, want []string) {
		d, e := s.ExperimentCompare(p, q)
		must(e)
		stock, e := stockExpCompareWith2444(p, q, s.expList)
		must(e)
		seen := false
		for i := range d.Members {
			m := &d.Members[i]
			if m.Member == "out" {
				seen = true
				if m.Status != "same" || !m.Physical || !m.Logical || !slices.Equal(m.ProvenanceChanges, want) {
					t.Fatalf("%s out diff=%+v want %v", label, *m, want)
				}
			} else if len(m.ProvenanceChanges) != 0 {
				t.Fatal("unrelated material provenance changed", m)
			}
			m.ProvenanceChanges = nil
		}
		if !seen || !reflect.DeepEqual(d, stock) {
			t.Fatal("existing report content fields changed", label, d, stock)
		}
		d, e = s.ExperimentCompare(p, q)
		must(e)
		wire, e := json.Marshal(d)
		must(e)
		if bytes.Contains(wire, []byte("provenance_changes")) != (len(want) > 0) {
			t.Fatal("optional field wire", label)
		}
		t.Logf("case=%s output_files_and_meaning_same=true provenance_changes=%v native_capsules=%d,%d", label, want, p.Generation, q.Generation)
	}
	check("unchanged", base, same, nil)
	check("builder", same, builder, []string{"builder"})
	check("material", builder, material, []string{"recorded_materials"})
	check("ordered-declaration", material, order, []string{"declared_materials"})
	check("removed", order, removed, []string{"declared_materials", "recorded_provenance"})
	check("builder-without-materials", removed, builderOnly, []string{"builder"})
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	x, e := s.ExperimentAt(series, builder.Generation)
	must(e)
	y, e := s.ExperimentAt(series, material.Generation)
	must(e)
	check("reopened-material", &x.ExperimentRecord, &y.ExperimentRecord, []string{"recorded_materials"})
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
