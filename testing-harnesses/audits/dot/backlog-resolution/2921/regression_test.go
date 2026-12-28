package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBacklogNativeTileDBGeneration2919(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	input := "/workspace/scratch/59970b1bf780/zs-tiledb-history2918"
	out := "/workspace/scratch/59970b1bf780/zs-tiledb-native2921"
	must(os.Mkdir(out, 0700))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	type item struct {
		rel string
		d   fs.DirEntry
		ts  int
	}
	for _, kind := range []string{"dense", "sparse"} {
		source := filepath.Join(input, kind)
		var all []item
		must(filepath.WalkDir(source, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(source, p)
			if e != nil {
				return e
			}
			if rel == "." {
				return nil
			}
			f := strings.Split(filepath.ToSlash(rel), "/")
			ts := 0
			if len(f) >= 2 && (f[0] == "__fragments" || f[0] == "__commits") {
				name := strings.TrimPrefix(f[1], "__")
				a := strings.Split(name, "_")
				ts, e = strconv.Atoi(a[0])
				if e != nil {
					return e
				}
			}
			all = append(all, item{filepath.ToSlash(rel), d, ts})
			return nil
		}))
		root, e := s.FileTreeCreate()
		must(e)
		var gens []uint64
		expected := map[string][]byte{}
		dirs := map[string]bool{"/": true}
		for _, ts := range []int{1000, 2000, 3000} {
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			// Ensure every initial directory and new fragment directory, but do not
			// rewrite old producer files. Native head remains unchanged until commit.
			newFiles := 0
			var sourceBytes int64
			for _, x := range all {
				if x.ts > ts || x.ts != 0 && x.ts != ts || !x.d.IsDir() {
					continue
				}
				p := "/" + x.rel
				must(w.MkdirAll(p, 0755))
				dirs[p] = true
			}
			writeFile := func(x item) {
				p := "/" + x.rel
				b, e := os.ReadFile(filepath.Join(source, filepath.FromSlash(x.rel)))
				must(e)
				f, e := w.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal(n)
				}
				must(f.Close())
				expected[p] = b
				sourceBytes += int64(len(b))
				newFiles++
			}
			for _, x := range all {
				if x.d.IsDir() || x.ts > ts || x.ts != 0 && x.ts != ts || strings.HasPrefix(x.rel, "__commits/") {
					continue
				}
				if _, ok := expected["/"+x.rel]; !ok {
					writeFile(x)
				}
			}
			old, e := s.FileTreeOpenReader(root.Tree, 0)
			must(e)
			if old.Root().Gen != root.Gen {
				t.Fatal("premature native generation")
			}
			// Staged fragment data by itself is not visible through native head.
			for _, x := range all {
				if x.ts == ts && !x.d.IsDir() {
					if _, e = old.Stat("/" + x.rel); e == nil {
						t.Fatal("uncommitted native producer file visible", x.rel)
					}
				}
			}
			must(old.Close())
			for _, x := range all {
				if x.d.IsDir() || x.ts != ts || !strings.HasPrefix(x.rel, "__commits/") {
					continue
				}
				writeFile(x)
			}
			root, e = w.Commit()
			must(e)
			must(w.Close())
			gens = append(gens, root.Gen)
			r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			native := filepath.Join(out, kind, strconv.Itoa(ts))
			must(os.MkdirAll(native, 0700))
			seen := map[string]bool{}
			must(r.Walk("/", func(info FileTreeInfo) error {
				rel := strings.TrimPrefix(info.Path, "/")
				p := filepath.Join(native, filepath.FromSlash(rel))
				if info.Type.IsDir() {
					return os.MkdirAll(p, 0700)
				}
				logicalPath := "/" + strings.TrimPrefix(info.Path, "/")
				want, ok := expected[logicalPath]
				if !ok {
					return fmt.Errorf("unexpected native file %s", info.Path)
				}
				f, e := r.Open(info.Path)
				if e != nil {
					return e
				}
				b := make([]byte, info.Size)
				n, e := f.ReadAt(b, 0)
				if n != len(b) || e != nil && e != io.EOF || !bytes.Equal(b, want) {
					return fmt.Errorf("exact native file %s", info.Path)
				}
				seen[logicalPath] = true
				if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
					return e
				}
				return os.WriteFile(p, b, 0600)
			}))
			if len(seen) != len(expected) {
				t.Fatal("native file closure count", kind, ts, len(seen), len(expected))
			}
			must(r.Close())
			st, e := s.computeStats(statsScope{})
			must(e)
			t.Logf("actual producer=%s ts=%d native_gen=%d files=%d new=%d source_add=%d native_reachable=%d root=%x", kind, ts, root.Gen, len(seen), newFiles, sourceBytes, st.UniqueReachableChunkBytes, root.Commitment())
		}
		// Immutable old head view remains independent at latest native generation.
		old, e := s.FileTreeOpenReader(root.Tree, gens[0])
		must(e)
		for p := range expected {
			if strings.Contains(p, "__3000_3000_") {
				if _, e = old.Stat(p); e == nil {
					t.Fatal("old root saw later fragment")
				}
			}
		}
		must(old.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	// Receipt is external, not an assertion based only on the source manifest.
	var b bytes.Buffer
	for _, kind := range []string{"dense", "sparse"} {
		for _, ts := range []int{1000, 2000, 3000} {
			fmt.Fprintf(&b, "%s\t%d\n", kind, ts)
		}
	}
	sum := sha256.Sum256(b.Bytes())
	t.Logf("actual expected six native exports receipt=%x", sum)
}
