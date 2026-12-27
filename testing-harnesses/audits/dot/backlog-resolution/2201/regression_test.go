package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeCargoExperimentCapsule2201(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	root := "/tmp/zs-resume/studies"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	raw, e := os.ReadFile(root + "/2173/results.json")
	must(e)
	var rows []struct {
		Prefix, Sequential bool
		Exit               int
		Result             struct{ Path, Version, Sum, GoModSum string }
	}
	must(json.Unmarshal(raw, &rows))
	var goLock strings.Builder
	for _, q := range rows {
		if q.Prefix || q.Sequential {
			continue
		}
		if q.Exit != 0 {
			t.Fatal(q)
		}
		fmt.Fprintf(&goLock, "%s %s %s\n%s %s/go.mod %s\n", q.Result.Path, q.Result.Version, q.Result.Sum, q.Result.Path, q.Result.Version, q.Result.GoModSum)
	}
	goSrc := PackageSource{Dir: "/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download"}
	old, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, Only: true, hostDirs: true, Sources: []PackageSource{goSrc}, Locks: []PackageLockIn{{Name: "go.sum", Ecosystem: "go", Data: []byte(goLock.String())}}})
	must(e)
	if old.Root != "3841bdaf963a44e5adab96437e6445398148f474fe92729dd723df25dcd08507" {
		t.Fatal("historical old Go set root drift", old.Root)
	}
	b, e := os.ReadFile(root + "/2178/combined.Cargo.lock")
	must(e)
	fresh, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, Only: true, hostDirs: true, Sources: []PackageSource{{Dir: root + "/2179/actual"}, goSrc}, Locks: []PackageLockIn{{Name: "combined", Ecosystem: "cargo", Data: b}, {Name: "go.sum", Ecosystem: "go", Data: []byte(goLock.String())}}})
	must(e)
	for _, q := range []*PackagesBuilt{old, fresh} {
		v, e := s.PackagesVerify(ctx, q.Tree, q.Generation)
		must(e)
		if !v.OK {
			t.Fatal(v)
		}
	}
	capture := func(p *PackagesBuilt, parent string) *CaptureResult {
		req := CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "package-proof-capsule", Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "deps", Role: "packages"}}, Parent: parent}, Members: []CaptureMember{{Name: "deps", Kind: "tree", ID: p.Tree}}}
		r, e := s.CaptureTake(req, nil)
		must(e)
		return r
	}
	a := capture(old, "")
	bcap := capture(fresh, fmt.Sprintf("%s@%d", a.Series, a.Generation))
	for i, cap := range []*CaptureResult{a, bcap} {
		p := old
		if i == 1 {
			p = fresh
		}
		x, e := s.ExperimentShow(cap.Series, cap.Generation, true)
		must(e)
		if len(x.Parts) != 1 || x.Parts[0].Packages == nil || x.Parts[0].Packages.Root != p.Root || len(x.Available) != 1 || !x.Available[0].Ready {
			t.Fatal("exact package semantic part", x)
		}
		out := filepath.Join(t.TempDir(), "capsule")
		restored, e := s.ExperimentRestore(cap.Series, cap.Generation, out, false)
		must(e)
		if !restored.Recovered {
			t.Fatal(restored)
		}
		pv, e := PackagesCheck(ctx, filepath.Join(out, "deps"))
		must(e)
		if !pv.OK || pv.Root != p.Root {
			t.Fatal("offline recovered package identity", pv)
		}
		t.Logf("actual package capsule=%s@%d root=%s members=%d files=%d bytes=%d offline recovered=%t", cap.Series, cap.Generation, p.Root, p.Members, p.Files, p.Bytes, restored.Recovered)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
