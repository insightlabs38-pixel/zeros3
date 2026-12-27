package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestBacklogNativePackagePEP4402169(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := "/tmp/zs-resume/studies/2169"
	raw, e := os.ReadFile(d + "/version-oracle.json")
	must(e)
	var pairs []struct {
		A, B      string
		Eq, Match bool
	}
	must(json.Unmarshal(raw, &pairs))
	for _, q := range pairs {
		if psPyVersionEq(q.A, q.B) != q.Eq || psPyLockVersionEq(q.A, q.B) != q.Match {
			t.Fatalf("packaging oracle %q %q eq=%v/%v match=%v/%v", q.A, q.B, psPyVersionEq(q.A, q.B), q.Eq, psPyLockVersionEq(q.A, q.B), q.Match)
		}
	}
	raw, e = os.ReadFile(d + "/manifest.json")
	must(e)
	var rows []struct{ Name, Version, Alias, File, SHA string }
	must(json.Unmarshal(raw, &rows))
	var legacy, newLock strings.Builder
	for _, q := range rows {
		fmt.Fprintf(&legacy, "%s==%s ; python_version < '0' --hash=sha256:%s\n", q.Name, q.Alias, q.SHA)
		fmt.Fprintf(&newLock, "%s==%s --hash=sha256:%s\n", q.Name, q.Alias, q.SHA)
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	original, e := s.stockPackagesBuild2169(ctx, PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true, Sources: []PackageSource{{Dir: "/tmp/zs-resume/studies/1937/wheels"}}, Locks: []PackageLockIn{{Name: "legacy", Ecosystem: "pypi", Data: []byte(legacy.String())}}})
	must(e)
	if original.Status != "committed" || len(original.Conditional) != len(rows) {
		t.Fatal("legacy actual generation", original)
	}
	check := func(tree string, g uint64, want string) {
		v, e := s.PackagesVerify(ctx, tree, g)
		must(e)
		if !v.OK || v.Root != want {
			t.Fatal("native package proof", v)
		}
	}
	check(original.Tree, original.Generation, original.Root)
	n, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: original.Tree, Expect: original.Generation, Locks: []PackageLockIn{{Name: "normalized", Ecosystem: "pypi", Data: []byte(newLock.String())}}})
	must(e)
	if n.Status != "committed" || n.Root == original.Root || len(n.Conditional) != len(rows) || n.Missing != nil {
		t.Fatal("actual alias generation", n)
	}
	check(original.Tree, original.Generation, original.Root)
	check(n.Tree, n.Generation, n.Root)
	g, e := s.psOpen(n.Tree, n.Generation)
	must(e)
	for _, l := range g.head.Locks {
		if l.Name == "legacy" {
			if l.VersionMatch != "" || len(l.Needs) != 0 {
				t.Fatal("rewrote legacy semantics", l)
			}
		} else if l.Name == "normalized" {
			if l.VersionMatch != "pep440-v1" || len(l.Needs) != len(rows) {
				t.Fatal("new immutable matching mode", l)
			}
		} else {
			t.Fatal(l)
		}
	}
	g.close()
	var out bytes.Buffer
	must(s.PackagesExport(ctx, n.Tree, n.Generation, "normalized", &out, nil))
	tr := tar.NewReader(&out)
	seen := map[string]string{}
	for {
		hdr, e := tr.Next()
		if e == io.EOF {
			break
		}
		must(e)
		body, e := io.ReadAll(tr)
		must(e)
		sum := sha256.Sum256(body)
		seen[hdr.Name] = hex.EncodeToString(sum[:])
	}
	for _, q := range rows {
		if seen[psPyFiles+q.File] != q.SHA {
			t.Fatal("actual wheel export hash", q.File, seen)
		}
	}
	wrong := strings.Replace(newLock.String(), rows[0].SHA, strings.Repeat("0", 64), 1)
	if _, e := s.PackagesBuild(ctx, PackagesBuild{Version: packagesAPI, Tree: n.Tree, Expect: n.Generation, Locks: []PackageLockIn{{Name: "wrong", Ecosystem: "pypi", Data: []byte(wrong)}}}); e == nil {
		t.Fatal("wrong hash accepted")
	}
	show, e := s.PackagesShow(n.Tree, 0, false)
	must(e)
	if show.Generation != n.Generation {
		t.Fatal("failed closure advanced generation")
	}
	check(n.Tree, n.Generation, n.Root)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("authentic wheel files=%d packaging26.4 pairs=%d legacy conditional=%d new locked exact wheels=%d old=%s new=%s", len(rows), len(pairs), len(original.Conditional), len(rows), original.Root, n.Root)
}
