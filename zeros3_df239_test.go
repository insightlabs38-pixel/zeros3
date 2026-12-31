package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"strings"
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
	// Retention beside branch bases (section 16zu2): a copy of another store is no branch of this one's trees, so at most one common
	// generation each is held, and the work stays (DF239 with DF238).
	for _, series := range []string{w.Series, x.Series} {
		for _, m := range df211Members(t, home, series) {
			if m.Kind != "tree" {
				continue
			}
			holds := must2(home.ftHolds(m.ID))
			if trees := must2(home.rootIDs(fileTreeKind)); len(holds) >= len(trees) {
				t.Fatalf("%s holds %v", m.Name, holds)
			}
			must2(home.FileTreeRetain(m.ID, 1))
		}
	}
	df211Same(t, "after retention", df211State(t, home, w.Series, 0), want)
	must2(home.WorkspaceDelete(x.Series))
	mustOK(t, home.Close())
	home = df163Open(t, dir+"/home")
	df211Same(t, "reopened", df211State(t, home, w.Series, 0), want)
	if rep := must2(home.Verify(true)); !rep.OK() {
		t.Fatal(rep.Issues)
	}
}

// TestDF239Owners: below an owner's prefix the file tree API and workspaces are served for the owner's trees and series: a tree is
// made, written, forked, merged and listed; an application of the owner's is forked, worked on and brought back; another owner sees
// none of it and can fork none of it.
func TestDF239Owners(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	team := df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	at, rival := df231At(c, "team"), df231At(c, "rival")
	tc, rc := treeClient{at}, treeClient{rival}
	var made FileTreeRoot
	mustOK(t, tc.do(http.MethodPost, "create", nil, nil, &made))
	if o := s.ownerOf("tree", made.Tree); o == nil || o.id != team.id {
		t.Fatalf("a tree made below the prefix is not the owner's: %+v", made)
	}
	batch := func(ops ...string) []byte { return []byte(strings.Join(ops, "\n")) }
	q := url.Values{"tree": {made.Tree}}
	mustOK(t, tc.do(http.MethodPost, "apply", q, batch(`{"op":"put","path":"a","text":"one"}`, `{"op":"put","path":"b","text":"two"}`), nil))
	if err := tc.do(http.MethodPost, "apply", q, batch(`{"op":"put","path":"c","chunks":[{"sha256":"`+strings.Repeat("0", 64)+`","length":1}]}`), nil); err == nil {
		t.Fatal("a batch below an owner's prefix named chunks by digest")
	}
	var fork FileTreeRoot
	mustOK(t, tc.do(http.MethodPost, "fork", q, nil, &fork))
	mustOK(t, tc.do(http.MethodPost, "apply", url.Values{"tree": {fork.Tree}}, batch(`{"op":"put","path":"a","text":"branch"}`), nil))
	var m TreeMerged
	body, _ := json.Marshal(TreeMergeRequest{From: TransactionFrom{ID: fork.Tree}})
	mustOK(t, tc.do(http.MethodPost, "merge", q, body, &m))
	if m.Status != "fast-forward" && m.Status != "merged" {
		t.Fatalf("%+v", m)
	}
	var diff map[string]any
	mustOK(t, tc.do(http.MethodGet, "diff", url.Values{"tree": {made.Tree}, "with": {fork.Tree}}, nil, &diff))
	var list struct{ Trees []FileTreeRoot }
	mustOK(t, tc.do(http.MethodGet, "list", nil, nil, &list))
	if len(list.Trees) != 2 {
		t.Fatalf("the owner's trees: %+v", list)
	}
	mustOK(t, rc.do(http.MethodGet, "list", nil, nil, &list))
	for _, x := range [][2]string{{"GET", "show"}, {"POST", "fork"}, {"DELETE", "delete"}} {
		if err := rc.do(x[0], x[1], q, nil, nil); len(list.Trees) != 0 || err == nil {
			t.Fatalf("another owner: %s %v %+v", x[1], err, list)
		}
	}
	var x bytes.Buffer // a branch of the owner's tree that the other owner was given
	must2(s.FileTreeBundleExport(made.Tree, 0, 0, &x))
	own := must2(s.FileTreeBundleImport(&x, true)).Root
	mustOK(t, s.ownClaims([]ownClaim{{must2(s.ownFind("rival")), ownKey{"tree", own.Tree}}}))
	if err := rc.do(http.MethodPost, "merge", url.Values{"tree": {own.Tree}}, body, nil); err == nil {
		t.Fatal("another owner merged the owner's branch into its own tree")
	}
	if err := rc.do(http.MethodGet, "diff", url.Values{"tree": {own.Tree}, "with": {fork.Tree}}, nil, nil); err == nil {
		t.Fatal("another owner compared its tree with the owner's")
	}

	// An application of the owner's: a bucket and the tree.
	mustOK(t, s.ownCreateBucket(team, "teamb"))
	must2(s.PutObject("teamb", "docs/x", []byte("x"), "", nil))
	app := &CaptureResult{}
	mustOK(t, captureCall(at, http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "app", Operation: newUUIDv7(),
		Members: []CaptureMember{{Name: "docs", Kind: "snapshot", Bucket: "teamb", Prefix: "docs"}, {Name: "conf", Kind: "tree", ID: made.Tree}}}, app))
	ws := &CaptureResult{}
	fork1 := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "work", Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: app.Series}}
	if err := captureCall(rival, http.MethodPost, url.Values{}, fork1, ws); err == nil {
		t.Fatal("another owner forked the application")
	}
	mustOK(t, captureCall(at, http.MethodPost, url.Values{}, fork1, ws))
	for _, x := range ws.Members {
		k, id := x.Kind, x.ID
		if k == "snapshot" {
			k, id = "bucket", x.Bucket
		}
		if o := s.ownerOf(k, id); o == nil || o.id != team.id {
			t.Fatalf("member %s of the workspace is not the owner's", x.Name)
		}
	}
	conf := df211Members(t, s, ws.Series)["conf"].ID
	mustOK(t, tc.do(http.MethodPost, "apply", url.Values{"tree": {conf}}, batch(`{"op":"put","path":"b","text":"worked on"}`), nil))
	saved := &CaptureResult{}
	mustOK(t, captureCall(at, http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: ws.Series, Operation: newUUIDv7()}, saved))
	applied := &CaptureApplied{}
	if err := captureCall(rival, http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: app.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: ws.Series}}, applied); err == nil {
		t.Fatal("another owner applied")
	}
	mustOK(t, captureCall(at, http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: app.Series, Operation: newUUIDv7(), Apply: &CaptureApply{Of: ws.Series}}, applied))
	if applied.Capture == nil || applied.Conflicts != 0 {
		t.Fatalf("%+v", applied)
	}
	if got := df211State(t, s, app.Series, 0)["conf|b"]; !strings.Contains(got, "worked on") {
		t.Fatalf("not applied: %q", got)
	}
	var dropped WorkspaceDropped
	if err := captureCall(rival, http.MethodDelete, url.Values{"series": {ws.Series}, "workspace": {"1"}}, nil, &dropped); err == nil {
		t.Fatal("another owner deleted the workspace")
	}
	mustOK(t, captureCall(at, http.MethodDelete, url.Values{"series": {ws.Series}, "workspace": {"1"}}, nil, &dropped))
	if dropped.Captures == 0 {
		t.Fatalf("%+v", dropped)
	}
}
