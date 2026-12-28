package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeTileDBVacuumHistory2954(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	input := "/workspace/scratch/59970b1bf780"
	out := filepath.Join(input, "zs-tiledb-nativehistory2954")
	must(os.Mkdir(out, 0700))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, name := range []string{"zs-tiledb-metalife2937", "zs-tiledb-metaoverlap2950"} {
		oldPath := filepath.Join(input, name+"-pre-vacuum")
		newPath := filepath.Join(input, name)
		inventory := func(source string) map[string][]byte {
			m := map[string][]byte{}
			must(filepath.WalkDir(source, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() {
					return nil
				}
				rel, e := filepath.Rel(source, p)
				if e != nil {
					return e
				}
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				m["/"+filepath.ToSlash(rel)] = b
				return nil
			}))
			return m
		}
		pre, post := inventory(oldPath), inventory(newPath)
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		must(filepath.WalkDir(oldPath, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				return nil
			}
			rel, e := filepath.Rel(oldPath, p)
			if e != nil {
				return e
			}
			if rel == "." {
				return nil
			}
			return w.MkdirAll("/"+filepath.ToSlash(rel), 0755)
		}))
		write := func(w *FileTree, p string, b []byte) {
			f, e := w.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
			must(e)
			if len(b) > 0 {
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal(n)
				}
			}
			must(f.Close())
		}
		for p, b := range pre {
			write(w, p, b)
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		old, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		edit, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		removed := 0
		for p := range pre {
			if _, ok := post[p]; !ok {
				must(edit.Remove(p))
				removed++
			}
		}
		for p, b := range post {
			if before, ok := pre[p]; !ok || !bytes.Equal(before, b) {
				write(edit, p, b)
			}
		}
		// Staged native removals never change the already published root.
		latest, e := s.FileTreeOpenReader(root.Tree, 0)
		must(e)
		if latest.Root().Gen != root.Gen {
			t.Fatal("premature head")
		}
		must(latest.Close())
		newRoot, e := edit.Commit()
		must(e)
		must(edit.Close())
		nr, e := s.FileTreeOpenReader(root.Tree, newRoot.Gen)
		must(e)
		export := func(r *FileTreeReader, dir string, expected map[string][]byte) {
			must(os.MkdirAll(dir, 0700))
			seen := map[string]bool{}
			must(r.Walk("/", func(info FileTreeInfo) error {
				rel := strings.TrimPrefix(info.Path, "/")
				dest := filepath.Join(dir, filepath.FromSlash(rel))
				if info.Type.IsDir() {
					return os.MkdirAll(dest, 0700)
				}
				want, ok := expected["/"+rel]
				if !ok {
					return fmt.Errorf("unexpected %s", rel)
				}
				f, e := r.Open(info.Path)
				if e != nil {
					return e
				}
				b := make([]byte, info.Size)
				n, e := f.ReadAt(b, 0)
				if n != len(b) || e != nil && e != io.EOF || !bytes.Equal(b, want) {
					return fmt.Errorf("source mismatch %s", rel)
				}
				seen["/"+rel] = true
				return os.WriteFile(dest, b, 0600)
			}))
			if len(seen) != len(expected) {
				t.Fatal("missing files", len(seen), len(expected))
			}
		}
		export(old, filepath.Join(out, name+"-pre-vacuum"), pre)
		export(nr, filepath.Join(out, name), post)
		must(old.Close())
		must(nr.Close())
		t.Logf("%s native generations %d→%d removed=%d pre-files=%d post-files=%d pre-root=%x post-root=%x", name, root.Gen, newRoot.Gen, removed, len(pre), len(post), root.Commitment(), newRoot.Commitment())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
