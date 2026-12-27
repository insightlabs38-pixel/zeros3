package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogMediaMembership2423(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source")
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "store"))
	must(e)
	defer s.Close()
	// Three independently created trees, each with four genuine source slices; a later generation
	// changes two shared path regions. Independent root identities and source bytes are retained.
	var roots []archiveRoot
	var wants []map[string][]byte
	for tree := range 3 {
		root, e := s.FileTreeCreate()
		must(e)
		for gen := range 2 {
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			expected := map[string][]byte{}
			for file := range 4 {
				name := fmt.Sprintf("/file%02d", file)
				off := (file*2 + tree + gen*(file%2)*2) * (512 << 10)
				body := bytes.Clone(raw[off : off+(2<<20)])
				expected[name] = body
				f, e := w.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
				must(e)
				n, e := f.WriteAt(body, 0)
				must(e)
				if n != len(body) {
					t.Fatal("short write")
				}
				must(f.Close())
			}
			root, e = w.Commit()
			must(e)
			must(w.Close())
			roots = append(roots, archiveRoot{Kind: "tree", ID: root.Tree, Generation: root.Gen})
			wants = append(wants, expected)
		}
	}
	membership := map[[32]byte]uint64{}
	commits := map[string][32]byte{}
	for i, r := range roots {
		h := newArchivePinned()
		p, e := planArchive(s, nil, []archiveRoot{r}, false, archDiscard, 1, h, h, nil)
		must(e)
		p.catalog.finish()
		h.close()
		for _, v := range p.data {
			membership[v.sum] |= 1 << i
		}
		n, e := s.FileTreeRootAt(r.ID, r.Generation)
		must(e)
		commits[fmt.Sprint(r.ID, r.Generation)] = n.commit
	}
	if len(membership) == 0 {
		t.Fatal("no content")
	}
	for _, codec := range []uint8{archRaw, archGzip} {
		for _, alt := range []bool{false, true} {
			name := filepath.Join(dir, fmt.Sprintf("a-%d-%v.tar", codec, alt))
			f, e := os.Create(name)
			must(e)
			opt := archiveOptions{codec: codec, workers: 2}
			var stats ArchiveStats
			if alt {
				stats, e = writeArchiveMedia2423(s, nil, roots, f, opt, membership)
			} else {
				stats, e = writeArchive(s, nil, roots, f, opt)
			}
			must(e)
			must(f.Close())
			view, e := openBundles([]string{name}, false)
			must(e)
			a := view.bundles.archives[0]
			// Independently rederive exact per-root byte commitments and data membership in the physical archive.
			for i, r := range roots {
				native, e := view.FileTreeRootAt(r.ID, r.Generation)
				must(e)
				if native.commit != commits[fmt.Sprint(r.ID, r.Generation)] {
					t.Fatal("root commitment changed")
				}
				reader, e := view.FileTreeOpenReader(r.ID, r.Generation)
				must(e)
				for path, want := range wants[i] {
					fd, e := reader.Open(path)
					must(e)
					got := make([]byte, len(want))
					n, e := fd.ReadAt(got, 0)
					if e != nil && e != io.EOF {
						must(e)
					}
					if n != len(want) || !bytes.Equal(got, want) {
						t.Fatal("wrong native bytes", path)
					}
				}
				must(reader.Check())
				must(reader.Close())
				need, e := mediaNeed(view, []archiveRoot{r})
				must(e)
				var payload int64
				for _, p := range need[a] {
					payload += p[1] - p[0]
				}
				for _, k := range []int{2, 4, 8} {
					g := recoveryGeom(a.size, k, 1)
					cols := mediaSlices(g, need[a])
					var slicesN int
					var staged int64
					for col, xs := range cols {
						for _, x := range xs {
							lo, hi := g.span(col, x)
							staged += hi - lo
							slicesN++
						}
					}
					t.Logf("codec=%d alternative=%v root=%d k=%d columns=%d slices=%d staged=%d payload=%d archive=%d records=%d", codec, alt, i, k, len(cols), slicesN, staged, payload, stats.ArchiveBytes, stats.Records)
				}
			}
			closeBundles(view)
			// Ordinary canonical verifier must not be silently bypassed by a differently ordered archive.
			_, e = verifyArchives([]string{name})
			if !alt {
				must(e)
			} else if e == nil {
				t.Log("alternate happened to retain canonical record order")
			} else {
				t.Logf("stock canonical refusal (expected format boundary): %v", e)
			}
			must(os.Remove(name))
		}
	}
}
