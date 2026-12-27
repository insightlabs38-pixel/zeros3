package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestDF223GroupPackages: a package set of section 16zj7 (DF222) as a part of a release: named by its root, verified as
// packages verify does it, kept while its set moves on, and exported as the GOPROXY directory go reads, which packages check
// accepts by itself.
func TestDF223GroupPackages(t *testing.T) {
	a := df223New(t)
	s := a.r.s
	a.release(t, 1)
	m1 := df222Mod(t, "example.com/lib", "v1.0.0", nil, map[string]string{"lib.go": "package lib\n"})
	m2 := df222Mod(t, "example.com/lib", "v1.1.0", nil, map[string]string{"lib.go": "package lib\n\nconst V = 2\n"})
	src := t.TempDir()
	df222Write(t, filepath.Join(src, "cache", "download"), m1, m2)
	set := newUUIDv7()
	df222Build(t, s, PackagesBuild{Tree: set, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "app.sum", Data: []byte(m1.sum())}}})
	roles := []ExperimentRole{{Member: "src", Role: "data"}, {Member: "mods", Role: "packages"}, {Member: "bin", Role: "data", From: []string{"src", "mods"}}}
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "r", Experiment: &ExperimentRequest{Roles: roles},
		Members: []CaptureMember{{Name: "src", Kind: "tree", ID: a.src.id}, {Name: "mods", Kind: "tree", ID: set}, {Name: "bin", Kind: "tree", ID: a.bin.id}}}
	must2(s.CaptureTake(req, nil))
	x := must2(s.ExperimentAt(req.Series, 0))
	p := df219Part(t, x, "mods").Packages
	if h := df222Head(t, s, set, 0); p == nil || p.Root != h.Root || p.Members != 2 || len(p.Locks) != 1 {
		t.Fatalf("packages: %+v", p)
	}
	df223Ready(t, "show -verify", must2(s.ExperimentShow(x.Series, 0, true)).Available)

	// The set moves on and is retained to one generation; the capsule keeps its generation, and refuses to be made of a damaged set.
	df222Build(t, s, PackagesBuild{Tree: set, Sources: []PackageSource{{Dir: src}}, Locks: []PackageLockIn{{Name: "app.sum", Data: []byte(m2.sum())}}, Unlock: []string{"app.sum"}})
	must2(s.FileTreeRetain(set, 1))
	if err := s.FileTreeDeleteGeneration(set, df219Part(t, x, "mods").Generation); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("deleting the held set: %v", err)
	}
	w, err := s.FileTreeOpen(set, 0)
	mustOK(t, err)
	df150Put(t, w, "go/example.com/lib/@v/v1.1.0.zip", []byte("not the module"))
	df150Commit(t, w)
	w.Close()
	if _, err := s.CaptureTake(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}, nil); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a set whose files are not its head's: %v", err)
	}
	df223Ready(t, "kept", must2(s.ExperimentShow(x.Series, 1, true)).Available)

	out := filepath.Join(t.TempDir(), "x")
	res := must2(s.ExperimentExportLayout(x.Series, 1, out))
	df223Ready(t, "export", res.Parts)
	if v, err := PackagesCheck(context.Background(), filepath.Join(out, "mods")); err != nil || !v.OK || v.Root != p.Root {
		t.Fatalf("packages check of the export: %+v %v", v, err)
	}
	if _, err := os.Stat(filepath.Join(out, "mods", "go", "example.com", "lib", "@v", "v1.0.0.zip")); err != nil {
		t.Fatal(err)
	}
}
