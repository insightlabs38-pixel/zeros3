package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDF211GroupMerge: a tree of a workspace is changed in a store of its own while the application renames and edits files of the same tree at home. The file of
// changes carries what the tree says of its branches, and the merge is part of the one transaction with objects and the volume.
func TestDF211GroupMerge(t *testing.T) {
	home, away := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	a := newDF211App(t, home, 9)
	df211Send(t, home, away, a.series, 1)
	w := df211Fork(t, home, a.series)
	df179Take(t, home, w.Series)
	file, _ := df211Export(t, home, w.Series, 2, 0, false)
	must2(df211Import(away, file))

	a.edit(away, w.Series, "conf", "f02", []byte("edited away"))
	a.edit(away, w.Series, "conf", "away", []byte("made away"))
	a.edit(away, w.Series, "docs", "away", []byte("made away"))
	a.edit(away, w.Series, "disk", "1000000", []byte("written away"))
	df179Take(t, away, w.Series)
	theirs := df211State(t, away, w.Series, 0)

	tree := df211Members(t, home, a.series)["conf"].ID
	ft := must2(home.FileTreeOpen(tree, 0))
	mustOK(t, ft.Mkdir("dir", 0o755))
	mustOK(t, ft.Rename("f02", "dir/moved"))
	df150Put(t, ft, "home", []byte("made at home")) // under a number that the other side does not give to its new file
	df150Commit(t, ft)
	mustOK(t, ft.Close())
	a.edit(home, a.series, "docs", "home", []byte("made at home"))
	want := maps.Clone(df211State(t, home, a.series, 0))
	for _, k := range []string{"docs|away", "conf|away", "disk"} {
		want[k] = theirs[k]
	}
	want["conf|dir/moved"] = theirs["conf|f02"]

	back, st := df211Export(t, away, w.Series, 3, 2, false)
	must2(df211Import(home, back))
	r := must2(df211Apply(home, a.series, w.Series))
	if r.Refused != "" || r.Members[0].Status != "merged" || r.Members[1].Status != "merged" || r.Members[2].Status != "taken" || st.Content > 100_000 {
		t.Fatalf("%+v, %+v", r, st)
	}
	df211Same(t, "merged", df211State(t, home, a.series, 0), want)
	if c := must2(home.CaptureVerify(a.series, 0)); len(c.Missing) > 0 || c.Members[1].Files != 42 {
		t.Fatalf("%+v", c.Members)
	}
	// Into the workspace, and so on until both are one.
	if r := must2(df211Apply(home, w.Series, a.series)); r.Refused != "" {
		t.Fatalf("%+v", r)
	}
	df211Same(t, "the workspace", df211State(t, home, w.Series, 0), want)
	// A raw disk beside the application follows it through what the workspace brought: the generations are of one volume, the blocks of its fork.
	disk := filepath.Join(t.TempDir(), "disk")
	m := df211Members(t, home, a.series)["disk"]
	checkout := func(id string, gen uint64) DiskCheckoutResult {
		t.Helper()
		src := &volStoreSource{s: home}
		defer src.close()
		return must2(checkoutDisk(context.Background(), DiskCheckout{Volume: id, Gen: gen, Out: disk, Source: src}))
	}
	checkout(m.ID, must2(home.CaptureAt(a.series, 1, false)).Members[2].Generation)
	if d := checkout(w.Members[2].ID, 0); d.How != "changes" || d.Fetched > 1<<20 || string(must2(os.ReadFile(disk))) != want["disk"] {
		t.Fatalf("%+v", d)
	}
	if d := checkout(m.ID, m.Generation); d.Written != 0 || string(must2(os.ReadFile(disk))) != want["disk"] {
		t.Fatalf("%+v", d)
	}
	// For who has only the bytes of the first state: a patch between the application's volume and the workspace's, read by another decoder.
	first := must2(home.CaptureAt(a.series, 1, false)).Members[2]
	patch, _ := df210Get(t, home.viewClient(), &ComposeSource{Volume: first.ID, Generation: first.Generation}, ComposeSource{Volume: w.Members[2].ID})
	if b := must2(df210RFC([]byte(df211State(t, home, a.series, 1)["disk"]), patch)); string(b) != want["disk"] || len(patch) > 64<<10 {
		t.Fatalf("a patch of %d bytes gives %d", len(patch), len(b))
	}
	a.edit(home, w.Series, "conf", "f03", []byte("w"))
	a.edit(home, a.series, "conf", "f03", []byte("a"))
	r = must2(df211Apply(home, a.series, w.Series))
	if r.Conflicts != 1 || r.Members[1].Conflicts[0].Path != "f03" || r.Members[1].Conflicts[0].Kind != "content" {
		t.Fatalf("%+v", r)
	}
	gens := len(must2(home.FileTreeGenerations(tree)))
	r = must2(df211Apply(home, a.series, w.Series, "conf", "ours"))
	if st := df211State(t, home, a.series, 0); r.Refused != "" || !strings.HasSuffix(st["conf|f03"], " a") {
		t.Fatalf("%+v: %q", r, st["conf|f03"])
	}
	if n := len(must2(home.FileTreeGenerations(tree))); n > gens+1 {
		t.Fatal(fmt.Errorf("%d generations", n-gens))
	}
	if _, err := df211Apply(home, a.series, a.series); err == nil || errors.Is(err, errWorkspaceBase) {
		t.Fatal(err)
	}
	for _, s := range []*Store{home, away} {
		if rep := must2(s.Verify(true)); !rep.OK() {
			t.Fatal(rep.Issues)
		}
	}
}
