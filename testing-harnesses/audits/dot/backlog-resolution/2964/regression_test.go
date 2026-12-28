package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBacklogNativeTileDBGroupCapture2964(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	input := "/workspace/scratch/59970b1bf780/zs-tiledb-group2959"
	out := "/workspace/scratch/59970b1bf780/zs-tiledb-group-native2964"
	must(os.Mkdir(out, 0700))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	type source struct {
		name      string
		data      []byte
		groupTime int
	}
	var files []source
	var dirs []string
	must(filepath.WalkDir(input, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(input, p)
		if e != nil {
			return e
		}
		if rel == "." {
			return nil
		}
		n := "/" + filepath.ToSlash(rel)
		if d.IsDir() {
			dirs = append(dirs, n)
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		t := 0
		if strings.HasPrefix(n, "/__group/") {
			a := strings.Split(strings.TrimPrefix(filepath.Base(n), "__"), "_")
			if len(a) < 2 {
				return fmt.Errorf("group name")
			}
			t, e = strconv.Atoi(a[0])
			if e != nil {
				return e
			}
		}
		files = append(files, source{n, b, t})
		return nil
	}))
	root, e := s.FileTreeCreate()
	must(e)
	expected := map[string][]byte{}
	for _, ts := range []int{2000, 4000} {
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		for _, d := range dirs {
			must(w.MkdirAll(d, 0755))
		}
		for _, f := range files {
			if f.groupTime > ts {
				continue
			}
			if _, ok := expected[f.name]; ok {
				continue
			}
			wr, e := w.OpenFile(f.name, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			if len(f.data) > 0 {
				_, e = wr.WriteAt(f.data, 0)
				must(e)
			}
			must(wr.Close())
			expected[f.name] = f.data
		}
		old, e := s.FileTreeOpenReader(root.Tree, 0)
		must(e)
		if old.Root().Gen != root.Gen {
			t.Fatal("premature group root")
		}
		must(old.Close())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		dest := filepath.Join(out, strconv.Itoa(ts))
		must(os.Mkdir(dest, 0700))
		seen := map[string]bool{}
		must(r.Walk("/", func(info FileTreeInfo) error {
			rel := strings.TrimPrefix(info.Path, "/")
			p := filepath.Join(dest, filepath.FromSlash(rel))
			if info.Type.IsDir() {
				return os.MkdirAll(p, 0700)
			}
			b, ok := expected["/"+rel]
			if !ok {
				return fmt.Errorf("unexpected file %s", rel)
			}
			f, e := r.Open(info.Path)
			if e != nil {
				return e
			}
			data := make([]byte, info.Size)
			n, e := f.ReadAt(data, 0)
			if e != nil && e != io.EOF || n != len(data) || !bytes.Equal(data, b) {
				return fmt.Errorf("exact group file %s", rel)
			}
			seen["/"+rel] = true
			return os.WriteFile(p, data, 0600)
		}))
		if len(seen) != len(expected) {
			t.Fatal("source closure")
		}
		must(r.Close())
		t.Logf("group as-of=%d native gen=%d exact files=%d commitment=%x", ts, root.Gen, len(seen), root.Commitment())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
