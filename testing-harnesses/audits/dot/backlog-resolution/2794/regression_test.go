package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogTreeFoldCharge2794(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	const files = 256
	const width = 16384
	for _, removed := range []int{1, 8, 64} {
		for _, force := range []bool{false, true} {
			t.Run(fmt.Sprintf("remove%d-force%t", removed, force), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				tr, e := s.FileTreeCreate()
				must(e)
				w, e := s.FileTreeOpen(tr.Tree, tr.Gen)
				must(e)
				for i := 0; i < files; i++ {
					must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/item-%03d", i), Data: raw[i*width : (i+1)*width], Mtime: "@1800000000.0"}))
				}
				initial, e := w.Commit()
				must(e)
				must(w.Close())
				type charge struct {
					components      int
					total           int64
					containsRemoved int
					data            int64
				}
				closure := func(gens []uint64) charge {
					var roots []volRootRefs
					for _, g := range gens {
						r, e := s.typedRoot(fileTreeKind, tr.Tree, g)
						must(e)
						roots = append(roots, r.refs())
					}
					all := map[[32]byte]int64{}
					data := map[[32]byte]int64{}
					add := func(m map[[32]byte]int64, k [32]byte, n int64) {
						if x, ok := m[k]; ok && x != n {
							t.Fatal("length mismatch")
						}
						m[k] = n
					}
					s.volWalk(&volWalker{}, roots, func(n *volWalkNode, p volParsed, e error) {
						must(e)
						add(all, n.ref.sum, int64(n.ref.n))
						for i, b := range p.blocks {
							add(all, b.sum, b.n)
							if !p.patch || i != 0 {
								add(data, b.sum, b.n)
							}
						}
					})
					var c charge
					c.components = len(all)
					for k, n := range all {
						b, e := s.casRead(k)
						must(e)
						if int64(len(b)) != n || sha256.Sum256(b) != k {
							t.Fatal("component proof")
						}
						c.total += n
					}
					for _, n := range data {
						c.data += n
					}
					// Initial file data may split; compare against native initial file body
					// chunk identity where whole16KiB was one data component.
					for i := 0; i < removed; i++ {
						if data[sha256.Sum256(raw[i*width:(i+1)*width])] == width {
							c.containsRemoved++
						}
					}
					return c
				}
				baseline := closure([]uint64{initial.Gen})
				if baseline.data < int64(files*width) || baseline.containsRemoved != removed {
					t.Fatal("initial data geometry", baseline)
				}
				w, e = s.FileTreeOpen(tr.Tree, initial.Gen)
				must(e)
				w.clean = force
				at := time.Now()
				for i := 0; i < removed; i++ {
					must(w.Apply(&FileTreeOp{Op: "remove", Path: fmt.Sprintf("/item-%03d", i)}))
				}
				result, e := w.Commit()
				must(e)
				elapsed := time.Since(at)
				must(w.Close())
				head := closure([]uint64{result.Gen})
				gens, e := s.FileTreeGenerations(tr.Tree)
				must(e)
				retained := closure(gens)
				// Complete visible native contents in both arms.
				rd, e := s.FileTreeOpenReader(tr.Tree, result.Gen)
				must(e)
				entries, e := rd.ReadDir("/")
				must(e)
				if len(entries) != files-removed {
					t.Fatal("visible file set")
				}
				buf := make([]byte, width)
				for i := removed; i < files; i++ {
					f, e := rd.Open(fmt.Sprintf("/item-%03d", i))
					must(e)
					n, e := f.ReadAt(buf, 0)
					must(e)
					if n != width || !bytes.Equal(buf, raw[i*width:(i+1)*width]) {
						t.Fatal("visible body", i)
					}
				}
				must(rd.Close())
				old, e := s.FileTreeOpenReader(tr.Tree, initial.Gen)
				must(e)
				f, e := old.Open("/item-000")
				must(e)
				n, e := f.ReadAt(buf, 0)
				must(e)
				if n != width || !bytes.Equal(buf, raw[:width]) {
					t.Fatal("retained old body")
				}
				must(old.Close())
				if retained.containsRemoved != removed {
					t.Fatal("retained original data no longer reachable")
				}
				if force && head.containsRemoved != 0 {
					t.Fatal("forced native fold still retains removed data")
				}
				// Explicitly retire only our own test generations; no physical GC.
				_, e = s.FileTreeRetain(tr.Tree, 1)
				must(e)
				gens, e = s.FileTreeGenerations(tr.Tree)
				must(e)
				after := closure(gens)
				if len(gens) != 1 || after != head {
					t.Fatal("retained single head closure differs", after, head)
				}
				verify, e := s.Verify(true)
				must(e)
				if !verify.OK() {
					t.Fatal(verify.Issues)
				}
				t.Logf("actual tree remove=%d force=%t initial=%+v head=%+v all-retained=%+v after local owned history retire=%+v elapsed=%s initial-runs=%d head-runs=%d", removed, force, baseline, head, retained, after, elapsed, len(initial.runs), len(result.runs))
			})
		}
	}
}
