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

// Estimate only shadowed extent-row logical bytes in the current graph,
// not physical bytes or quota. Every former row is considered by exact key/value.
func shadowDebt2797(v *ftView) (int64, error) {
	keys := map[string]bool{}
	for _, r := range v.runs {
		for _, k := range r.keys {
			if len(k) > 8 && k[8] == ftKindExtent {
				keys[k] = true
			}
		}
	}
	if v.delta != nil {
		for _, b := range v.delta.blocks {
			for _, r := range b {
				if len(r.key) > 8 && r.key[8] == ftKindExtent {
					keys[r.key] = true
				}
			}
		}
	}
	base := ftView{s: v.s, kind: v.kind, tree: v.tree}
	var sum int64
	for k := range keys {
		last, _, e := v.get(k)
		if e != nil {
			return 0, e
		}
		add := func(old []byte) error {
			if old == nil || bytes.Equal(old, last) {
				return nil
			}
			x, e := ftDecodeExtent(k, old)
			if e != nil {
				return e
			}
			sum += x.n
			return nil
		}
		old, ok, e := base.get(k)
		if e != nil {
			return 0, e
		}
		if ok {
			if e = add(old); e != nil {
				return 0, e
			}
		}
		for _, r := range v.runs {
			if i, ok := slices.BinarySearch(r.keys, k); ok {
				if e = add(r.vals[i]); e != nil {
					return 0, e
				}
			}
		}
	}
	return sum, nil
}
func TestBacklogTreeRetentionFold2799(t *testing.T) {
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

				at := time.Now()
				for i := 0; i < removed; i++ {
					must(w.Apply(&FileTreeOp{Op: "remove", Path: fmt.Sprintf("/item-%03d", i)}))
				}
				shadow, e := shadowDebt2797(&w.st.view)
				must(e)
				view := &w.st.view
				overlay := view.delta.bytes
				for _, r := range view.runs {
					overlay += r.size
				}
				limit := max(ftFoldFactor*overlay, shadow/4)
				cost := int64(view.tree.level) * int64(ftNodeTarget)
				var keys []string
				for _, block := range view.delta.blocks {
					for _, row := range block {
						keys = append(keys, row.key)
					}
				}
				cost, e = view.ftTouched(keys, cost, limit)
				must(e)
				for i := len(view.runs) - 1; i >= 0 && cost <= limit; i-- {
					cost, e = view.ftTouched(view.runs[i].keys, cost, limit)
					must(e)
				}
				selected := force && shadow > 0 && cost <= limit && cost > ftFoldFactor*overlay
				w.clean = selected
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
				// Exercise native retention with an active reader holding the previous generation.
				_, e = s.FileTreeRetain(tr.Tree, 1)
				must(e)
				heldGens, e := s.FileTreeGenerations(tr.Tree)
				must(e)
				if !slices.Contains(heldGens, initial.Gen) {
					t.Fatal("active old reader no longer retains its generation")
				}
				n, e = f.ReadAt(buf, 0)
				must(e)
				if n != width || !bytes.Equal(buf, raw[:width]) {
					t.Fatal("held old body")
				}
				must(old.Close())
				if retained.containsRemoved != removed {
					t.Fatal("retained original data no longer reachable")
				}
				if selected && head.containsRemoved != 0 {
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
				t.Logf("retention model adaptive=%t remove=%d exact-shadow=%d existing-cost-limit=%d extended=%d cost=%d selected=%t", force, removed, shadow, ftFoldFactor*overlay, limit, cost, selected)
				t.Logf("actual tree remove=%d force=%t initial=%+v head=%+v all-retained=%+v after local owned history retire=%+v elapsed=%s initial-runs=%d head-runs=%d", removed, force, baseline, head, retained, after, elapsed, len(initial.runs), len(result.runs))
			})
		}
	}
}
