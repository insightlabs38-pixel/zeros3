package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"testing"
)

func TestBacklogNativeRecursiveProjection3881(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const base = "/workspace/scratch/59970b1bf780/zs-workset3718"
	var files []struct {
		Path, SHA string
		Size      int64
	}
	b, e := os.ReadFile(base + "/manifest.json")
	must(e)
	must(json.Unmarshal(b, &files))
	if len(files) != 1050 {
		t.Fatal("actual source manifest")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(base+"/source", "/", FileTreeSyncOptions{Checksum: true})
	must(e)
	original := "/" + files[0].Path
	must(w.MkdirAll("/links/empty", 0700))
	must(w.MkdirAll("/discard", 0755))
	must(w.Link(original, "/links/one"))
	must(w.Link(original, "/discard/twin"))
	must(w.Symlink("../"+files[0].Path, "/links/symbolic"))
	must(w.SetXattr("/links/one", "user.project", []byte("selected")))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	src, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	prior, e := src.Digest()
	must(e)
	all := map[string]FileTreeInfo{}
	must(src.Walk("/", func(x FileTreeInfo) error { all[x.Path] = x; return nil }))
	// Native source Walk is independent from the production selective walk's
	// selected scope. Explicit reference paths also bind original host file SHA.
	tests := []struct {
		name    string
		queries []FileTreeProjection
	}{
		{"overlap-mixed", []FileTreeProjection{{"/asyncio", true}, {"email/", true}, {"/email/mime", true}, {"xml", false}, {"LICENSE.txt", false}, {"links", true}, {"links//one", false}}},
		{"directory-only", []FileTreeProjection{{"/email", false}, {"email/mime", false}, {"links/empty", false}}},
		{"symlink", []FileTreeProjection{{"links/symbolic", true}}},
		{"empty", nil},
		{"root-recursive", []FileTreeProjection{{"/", true}, {"email", true}, {"LICENSE.txt", false}}},
	}
	for _, tr := range tests {
		want := map[string]bool{"": true}
		for _, q := range tr.queries {
			rel := strings.TrimPrefix(path.Clean("/"+q.Path), "/")
			if rel == "." {
				rel = ""
			}
			if _, ok := all[rel]; !ok {
				t.Fatal("reference scope missing", rel)
			}
			want[rel] = true
			if q.Recursive {
				for p := range all {
					if rel == "" || p == rel || strings.HasPrefix(p, rel+"/") {
						want[p] = true
					}
				}
			}
			for p := path.Dir(rel); p != "." && p != ""; p = path.Dir(p) {
				want[p] = true
			}
		}
		var paths []string
		for p := range want {
			if p != "" {
				paths = append(paths, p)
			}
		}
		reference, e := s.FileTreeProject(root.Tree, root.Gen, paths)
		must(e)
		selected, e := s.FileTreeProjectSelections(root.Tree, root.Gen, tr.queries)
		must(e)
		r, e := s.FileTreeOpenReader(reference.Tree, reference.Gen)
		must(e)
		a, e := r.Digest()
		must(e)
		must(r.Close())
		r, e = s.FileTreeOpenReader(selected.Tree, selected.Gen)
		must(e)
		d, e := r.Digest()
		must(e)
		if d != a || selected.Counts != reference.Counts || selected.OriginID != "" || selected.ParentGen != 0 {
			t.Fatal("recursive exact explicit projection", tr.name)
		}
		seen := map[string]bool{}
		must(r.Walk("/", func(x FileTreeInfo) error {
			if !want[x.Path] {
				return fmt.Errorf("excluded %s", x.Path)
			}
			seen[x.Path] = true
			return nil
		}))
		if len(seen) != len(want) {
			t.Fatal("exact path selection", tr.name, len(seen), len(want))
		}
		for _, f := range files {
			if !want[f.Path] {
				continue
			}
			h, e := r.Open("/" + f.Path)
			must(e)
			d := sha256.New()
			n, e := io.Copy(d, io.NewSectionReader(h, 0, f.Size))
			must(e)
			if n != f.Size || fmt.Sprintf("%x", d.Sum(nil)) != f.SHA {
				t.Fatal("actual source body", tr.name, f.Path)
			}
		}
		must(r.Close())
		var wire bytes.Buffer
		_, e = s.FileTreeBundleExport(selected.Tree, selected.Gen, 0, &wire)
		must(e)
		dest, e := OpenStore(t.TempDir())
		must(e)
		receipt, e := dest.FileTreeBundleImport(&wire, false)
		must(e)
		rr, e := dest.FileTreeOpenReader(receipt.Root.Tree, receipt.Root.Gen)
		must(e)
		got, e := rr.Digest()
		must(e)
		if got != d {
			t.Fatal("portable recursive projection", tr.name)
		}
		must(rr.Close())
		z, e := dest.Verify(true)
		must(e)
		if !z.OK() {
			t.Fatal(z.Issues)
		}
		must(dest.Close())
		t.Logf("actual recursive %s exact paths=%d files=%d dirs=%d links=%d digest=%x", tr.name, len(want), selected.Counts.Files, selected.Counts.Dirs, selected.Counts.Links, d)
	}
	before, e := s.FileTrees()
	must(e)
	_, e = s.FileTreeProjectSelections(root.Tree, root.Gen, []FileTreeProjection{{"/email", true}, {"/email/does-not-exist", false}})
	if !errors.Is(e, os.ErrNotExist) {
		t.Fatal("covered missing explicit selection", e)
	}
	after, e := s.FileTrees()
	must(e)
	if len(after) != len(before) {
		t.Fatal("refusal published")
	}
	got, e := src.Digest()
	must(e)
	must(src.Close())
	if got != prior {
		t.Fatal("original mutated")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
