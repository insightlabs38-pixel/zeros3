package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

func TestBacklogTreeKeepFold2801(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	const files = 256
	const width = 16384
	for _, removed := range []int{1, 8, 64} {
		for _, candidate := range []bool{false, true} {
			t.Run(fmt.Sprintf("remove%d-candidate%t", removed, candidate), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				tr, e := s.FileTreeCreate()
				must(e)
				w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
				must(e)
				for i := 0; i < files; i++ {
					must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/item-%03d", i), Data: raw[i*width : (i+1)*width], Mtime: "@1800000000.000000000"}))
				}
				first, e := w.Commit()
				must(e)
				must(w.Close())
				hold := removed == 64
				var old *FileTreeReader
				if hold {
					old, e = s.FileTreeOpenReader(tr.Tree, first.Gen)
					must(e)
				}
				var ops []FileTreeOp
				for i := 0; i < removed; i++ {
					ops = append(ops, FileTreeOp{Op: "remove", Path: fmt.Sprintf("/item-%03d", i)})
				}
				opt := FileTreeApplyOptions{Expect: first.Gen, Commitment: first.commit, Keep: 1}
				// Existing explicit plan callback returning false preserves the ordinary
				// stock cost path, and tests the contract of not overriding that callback.
				if !candidate {
					opt.plan = func(*FileTreeRoot) (bool, error) { return false, nil }
				}
				at := time.Now()
				applied, e := s.FileTreeApply(tr.Tree, opt, func(fn func(int, *FileTreeOp) error) error {
					for i := range ops {
						if e := fn(i+1, &ops[i]); e != nil {
							return e
						}
					}
					return nil
				})
				must(e)
				elapsed := time.Since(at)
				result := applied.Root
				if result == nil || applied.Status != "committed" || result.Gen != first.Gen+1 {
					t.Fatal("native batch result", applied.Status)
				}
				folded := len(result.runs) == 0
				if folded != (candidate && removed >= 8) {
					t.Fatal("unexpected fold decision", removed, candidate, folded)
				}
				gens, e := s.FileTreeGenerations(tr.Tree)
				must(e)
				if hold {
					if !slices.Contains(gens, first.Gen) {
						t.Fatal("reader-held root retired")
					}
					f, e := old.Open("/item-000")
					must(e)
					b := make([]byte, width)
					n, e := f.ReadAt(b, 0)
					must(e)
					if n != width || !bytes.Equal(b, raw[:width]) {
						t.Fatal("held body")
					}
					must(old.Close())
					_, e = s.FileTreeRetain(tr.Tree, 1)
					must(e)
				} else if len(gens) != 1 {
					t.Fatal("ordinary keep-one retained extra generations", gens)
				}
				gens, e = s.FileTreeGenerations(tr.Tree)
				must(e)
				if len(gens) != 1 || gens[0] != result.Gen {
					t.Fatal("final retain", gens)
				}
				r, e := s.FileTreeOpenReader(tr.Tree, result.Gen)
				must(e)
				list, e := r.ReadDir("/")
				must(e)
				if len(list) != files-removed {
					t.Fatal("visible count")
				}
				buf := make([]byte, width)
				for i := removed; i < files; i++ {
					f, e := r.Open(fmt.Sprintf("/item-%03d", i))
					must(e)
					n, e := f.ReadAt(buf, 0)
					must(e)
					if n != width || !bytes.Equal(buf, raw[i*width:(i+1)*width]) {
						t.Fatal("native visible bytes", i)
					}
				}
				must(r.Close())
				head, e := s.typedRoot(fileTreeKind, tr.Tree, 0)
				must(e)
				all := map[[32]byte]int64{}
				data := map[[32]byte]int64{}
				add := func(m map[[32]byte]int64, k [32]byte, n int64) {
					if p, ok := m[k]; ok && p != n {
						t.Fatal("length disagreement")
					}
					m[k] = n
				}
				s.volWalk(&volWalker{}, []volRootRefs{head.refs()}, func(n *volWalkNode, p volParsed, e error) {
					must(e)
					add(all, n.ref.sum, int64(n.ref.n))
					for i, b := range p.blocks {
						add(all, b.sum, b.n)
						if !p.patch || i != 0 {
							add(data, b.sum, b.n)
						}
					}
				})
				var total, body int64
				for k, n := range all {
					b, e := s.casRead(k)
					must(e)
					if int64(len(b)) != n || sha256.Sum256(b) != k {
						t.Fatal("component proof")
					}
					total += n
				}
				for _, n := range data {
					body += n
				}
				expected := int64(files * width)
				if folded {
					expected -= int64(removed * width)
				}
				if body != expected {
					t.Fatal("data closure", body, expected)
				}
				verify, e := s.Verify(true)
				must(e)
				if !verify.OK() {
					t.Fatal(verify.Issues)
				}
				t.Logf("actual native keep=1 remove=%d candidate=%t held-reader=%t folded=%t head-components=%d head-closure=%d data=%d elapsed=%s", removed, candidate, hold, folded, len(all), total, body, elapsed)
			})
		}
	}
}
func TestBacklogTreeKeepSameData2801(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	tr, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	must(e)
	for i := 0; i < 1024; i++ {
		must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/item-%04d", i), Data: raw[10000+i*64 : 10064+i*64]}))
	}
	must(w.Apply(&FileTreeOp{Op: "put", Path: "/hot", Data: raw[:1<<20]}))
	first, e := w.Commit()
	must(e)
	must(w.Close())
	op := FileTreeOp{Op: "put", Path: "/hot", Data: raw[:1<<20], Mtime: "@1800000000.000000000"}
	res, e := s.FileTreeApply(tr.Tree, FileTreeApplyOptions{Expect: first.Gen, Keep: 1}, func(fn func(int, *FileTreeOp) error) error { return fn(1, &op) })
	must(e)
	if res.Root == nil || len(res.Root.runs) == 0 {
		t.Fatal("same identical data caused retention-only fold")
	}
	r, e := s.FileTreeOpenReader(tr.Tree, res.Root.Gen)
	must(e)
	f, e := r.Open("/hot")
	must(e)
	buf := make([]byte, 1<<20)
	n, e := f.ReadAt(buf, 0)
	must(e)
	if n != len(buf) || !bytes.Equal(buf, raw[:1<<20]) {
		t.Fatal("same data")
	}
	must(r.Close())
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
