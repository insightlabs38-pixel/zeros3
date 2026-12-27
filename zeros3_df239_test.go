package main

import (
	"encoding/hex"
	"maps"
	"strings"
	"bytes"
	"errors"
	"testing"
)

// TestDF239CopiesApart: a branch from another copy of a tree, whose line went on there past where this one is, is not taken
// as a descendant of this one's head. Before DF239 the newer number was believed, the base was this store's own generation of
// that number, and a merge removed what only this store had.
func TestDF239CopiesApart(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	w := df150New(t, s)
	df150Put(t, w, "f", []byte("f"))
	root := df150Commit(t, w).Tree
	mustOK(t, w.Close())
	main := root
	g := must2(s.FileTreeFork(main, 0)).Tree
	df208Put(t, s, main, "m", "m")
	df208Put(t, s, g, "g", "g")
	if m := must2(df208Try(t, s, main, g)); m.Status != "merged" { // main says what it includes from here on
		t.Fatalf("%+v", m)
	}
	b := OpenStoreT(t, df191Copy(t, dir))
	df208Put(t, s, main, "here", "h")    // next: here
	df208Put(t, b, main, "there", "t")   // next: there
	df208Put(t, b, main, "there2", "t2") // and on
	f := must2(b.FileTreeFork(main, 0)).Tree
	df208Put(t, b, f, "branch", "b")
	var x bytes.Buffer
	mustOK2(b.FileTreeBundleExport(f, 0, 0, &x))
	mustOK2(s.FileTreeBundleImport(&x, false))
	m, err := df208Try(t, s, main, f)
	if !errors.Is(err, errTreeNoBase) {
		t.Fatalf("a branch of another copy was merged: %+v %v; now %v", m, err, df208At(t, s, main, 0))
	}
	// Named, the base is used; files that both copies made since then are two files, whatever their numbers.
	base := must2(s.FileTreeRootAt(main, 3))
	m, err = s.FileTreeMerge(main, TreeMergeRequest{From: TransactionFrom{ID: f}, Base: &TransactionFrom{ID: main, Generation: 3, Commitment: hex.EncodeToString(base.commit[:])}})
	if err != nil || m.Status != "merged" {
		t.Fatalf("%+v %v", m, err)
	}
	r := must2(s.FileTreeOpenReader(main, 0))
	defer r.Close()
	seen := map[uint64]bool{}
	for _, p := range []string{"f", "m", "g", "here", "there", "there2", "branch"} {
		in, err := r.Stat(p)
		if err != nil || seen[in.Ino] {
			t.Fatalf("%s: %+v %v", p, in, err)
		}
		seen[in.Ino] = true
	}
}

// TestDF239WorkspaceCopies: two copies of one workspace, in two stores, both go on from a capture that they share. The other copy's
// changes come as a file, land beside this one and are applied by three ways: what one side changed is taken, files that both
// copies made under the same numbers are two files, and what both changed is a conflict until a side is chosen.
func TestDF239WorkspaceCopies(t *testing.T) {
	dir := t.TempDir()
	home, away := df163Open(t, dir+"/home"), df163Open(t, dir+"/away")
	a := newDF211App(t, home, 3)
	df211Send(t, home, away, a.series, 1)
	w := df211Fork(t, home, a.series)
	a.edit(home, w.Series, "docs", "both", []byte("start"))
	df179Take(t, home, w.Series) // W@2, which both copies have
	file, _ := df211Export(t, home, w.Series, 2, 0, false)
	must2(df211Import(away, file))
	base := df211State(t, home, w.Series, 2)

	big := a.bytes(50_000)
	a.edit(home, w.Series, "docs", "here", []byte("h"))
	a.edit(home, w.Series, "docs", "both", []byte("home's"))
	a.edit(home, w.Series, "conf", "made-here", big[:9000])
	a.edit(home, w.Series, "conf", "f03", []byte("home's f03"))
	a.edit(home, w.Series, "conf", "f04", nil)
	df179Take(t, home, w.Series)
	a.edit(away, w.Series, "docs", "there", []byte("t"))
	a.edit(away, w.Series, "docs", "both", []byte("away's"))
	a.edit(away, w.Series, "conf", "made-there", big[9000:30_000]) // the same number as made-here
	a.edit(away, w.Series, "conf", "f03", []byte("away's f03"))
	a.edit(away, w.Series, "conf", "f05", big[30_000:])
	a.edit(away, w.Series, "disk", "8192", big[:4096])
	df179Take(t, away, w.Series)
	df179Take(t, away, w.Series) // a generation more than at home
	ours, theirs := df211State(t, home, w.Series, 0), df211State(t, away, w.Series, 0)
	back, _ := df211Export(t, away, w.Series, 0, 2, false)

	if _, err := df211Import(home, back); err == nil || !strings.Contains(err.Error(), "-beside") {
		t.Fatalf("two copies that went on were taken as one: %v", err)
	}
	got := must2(importBeside(rootTransferConfig{Dest: home.viewClient(), Workers: 2, WireMbit: 100}, back))
	x := got.Beside
	if got.Status != "beside" || x == nil || x.Fork == nil || !x.Fork.Copy || x.Fork.Of != w.Series+"@2" || x.Series == w.Series {
		t.Fatalf("%+v", got)
	}
	df211Same(t, "the other copy, beside", df211State(t, home, x.Series, 0), theirs)
	df211Same(t, "this copy, unchanged", df211State(t, home, w.Series, 0), ours)

	r := must2(df211Apply(home, w.Series, x.Series))
	if r.Capture != nil || r.Base != w.Series+"@2" || r.Conflicts != 2 {
		t.Fatalf("both changed f03 and docs/both: %+v %+v", r, r.Members)
	}
	for _, m := range r.Members {
		if want := map[string]string{"docs": "conflict", "conf": "conflict", "disk": "taken"}[m.Name]; m.Status != want || m.Name != "disk" && len(m.Conflicts) != 1 {
			t.Fatalf("%+v", r.Members)
		}
	}
	df211Same(t, "refused", df211State(t, home, w.Series, 0), ours)

	r = must2(df211Apply(home, w.Series, x.Series, "docs", "theirs", "conf", "ours"))
	want := maps.Clone(ours)
	for k := range theirs {
		if theirs[k] != base[k] && k != "conf|f03" {
			want[k] = theirs[k]
		}
	}
	for k := range base {
		if _, ok := theirs[k]; !ok {
			delete(want, k)
		}
	}
	if r.Capture == nil || r.Capture.Applied.Of != x.Series+"@1" {
		t.Fatalf("%+v", r)
	}
	df211Same(t, "both copies' work", df211State(t, home, w.Series, 0), want)
	tree := df211Members(t, home, w.Series)["conf"].ID
	h, there := must2(df208Stat(home, tree, "made-here")), must2(df208Stat(home, tree, "made-there"))
	if h.Ino == there.Ino {
		t.Fatalf("two files under one number: %+v %+v", h, there)
	}
	// What was applied is in; the copy beside can be removed, and the store stays whole.
	if again := must2(df211Apply(home, w.Series, x.Series)); again.Capture != nil {
		t.Fatalf("%+v", again)
	}
	must2(home.WorkspaceDelete(x.Series))
	mustOK(t, home.Close())
	home = df163Open(t, dir+"/home")
	df211Same(t, "reopened", df211State(t, home, w.Series, 0), want)
	if rep := must2(home.Verify(true)); !rep.OK() {
		t.Fatal(rep.Issues)
	}
}
