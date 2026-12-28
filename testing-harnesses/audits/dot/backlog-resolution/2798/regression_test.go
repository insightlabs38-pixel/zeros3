package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func fullShadowDebt2797(v *ftView) (int64, error) {
	visible := map[string][]byte{}
	it := v.iter("")
	for it.next() {
		if len(it.key) > 8 && it.key[8] == ftKindExtent {
			visible[it.key] = it.val
		}
	}
	if e := it.err(); e != nil {
		return 0, e
	}
	var n int64
	add := func(k string, old []byte) error {
		if len(k) <= 8 || k[8] != ftKindExtent || old == nil || bytes.Equal(old, visible[k]) {
			return nil
		}
		e, x := ftDecodeExtent(k, old)
		if x != nil {
			return x
		}
		n += e.n
		return nil
	}
	base := ftView{s: v.s, kind: v.kind, tree: v.tree}
	it = base.iter("")
	for it.next() {
		if e := add(it.key, it.val); e != nil {
			return 0, e
		}
	}
	if e := it.err(); e != nil {
		return 0, e
	}
	for _, r := range v.runs {
		for i, k := range r.keys {
			if e := add(k, r.vals[i]); e != nil {
				return 0, e
			}
		}
	}
	return n, nil
}

func TestBacklogTreeShadowNative2798(t *testing.T) {
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	const width = 1 << 20
	for _, variants := range []int{1, 2, 8} {
		t.Run(fmt.Sprintf("variants%d", variants), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			initial, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(initial.Tree, initial.Gen)
			must(e)
			for i := 0; i < 1024; i++ {
				must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/item-%04d", i), Data: raw[10000+i*64 : 10064+i*64], Mtime: "@1800000000.000000000"}))
			}
			must(w.Apply(&FileTreeOp{Op: "put", Path: "/hot", Data: raw[:width], Mtime: "@1800000000.000000000"}))
			initial, e = w.Commit()
			must(e)
			must(w.Close())
			last := initial
			folds := 0
			physicalFolds := 0
			maxDebt := int64(0)
			var totalTime time.Duration
			var totalSelective, totalFull time.Duration
			var peakShadow int64
			charge := func(gens []uint64) (n int64, count int) {
				var roots []volRootRefs
				for _, g := range gens {
					r, e := s.typedRoot(fileTreeKind, initial.Tree, g)
					must(e)
					roots = append(roots, r.refs())
				}
				data := map[[32]byte]int64{}
				s.volWalk(&volWalker{}, roots, func(_ *volWalkNode, p volParsed, e error) {
					must(e)
					for i, b := range p.blocks {
						if p.patch && i == 0 {
							continue
						}
						if old, ok := data[b.sum]; ok && old != b.n {
							t.Fatal("length disagreement")
						}
						data[b.sum] = b.n
					}
				})
				for k, l := range data {
					b, e := s.casRead(k)
					must(e)
					if int64(len(b)) != l || sha256.Sum256(b) != k {
						t.Fatal("data proof")
					}
					n += l
				}
				return n, len(data)
			}
			for i := 1; i <= 24; i++ {
				variant := i % variants
				at := time.Now()
				w, e = s.FileTreeOpen(initial.Tree, last.Gen)
				must(e)
				must(w.Apply(&FileTreeOp{Op: "put", Path: "/hot", Data: raw[variant*width : (variant+1)*width], Mtime: fmt.Sprintf("@%d.000000000", 1800000000+i)}))
				next, e := w.Commit()
				must(e)
				must(w.Close())
				totalTime += time.Since(at)
				if next.Gen == last.Gen {
					t.Fatal("actual metadata update did not publish")
				}
				if len(next.runs) == 0 && len(last.runs) > 0 {
					physicalFolds++
				}
				if next.dead < last.dead {
					folds++
				}
				maxDebt = max(maxDebt, next.dead)
				data, components := charge([]uint64{next.Gen})
				r, e := s.FileTreeOpenReader(initial.Tree, next.Gen)
				must(e)
				f, e := r.Open("/hot")
				must(e)
				buf := make([]byte, width)
				n, e := f.ReadAt(buf, 0)
				must(e)
				if n != width || !bytes.Equal(buf, raw[variant*width:(variant+1)*width]) {
					t.Fatal("actual hot data")
				}
				at2 := time.Now()
				bound, e := r.st.view.ftShadowDebt(1 << 62)
				must(e)
				totalSelective += time.Since(at2)
				at2 = time.Now()
				oracle, e := fullShadowDebt2797(&r.st.view)
				must(e)
				totalFull += time.Since(at2)
				if bound != oracle {
					t.Fatal("shadow row bound differs", bound, oracle)
				}
				peakShadow = max(peakShadow, bound)
				if variants == 1 && bound != 0 {
					t.Fatal("same data unexpectedly shadow-dead", bound)
				}
				must(r.Close())
				t.Logf("actual shadow debt variants=%d generation=%d recorded=%d exact-shadow-row=%d", variants, next.Gen, next.dead, bound)
				t.Logf("actual variants=%d gen=%d representation-runs=%d logical-debt=%d head-distinct-data=%d components=%d", variants, next.Gen, len(next.runs), next.dead, data, components)
				last = next
			}
			gens, e := s.FileTreeGenerations(initial.Tree)
			must(e)
			retained, components := charge(gens)
			old, e := s.FileTreeOpenReader(initial.Tree, initial.Gen)
			must(e)
			f, e := old.Open("/hot")
			must(e)
			buf := make([]byte, width)
			n, e := f.ReadAt(buf, 0)
			must(e)
			if n != width || !bytes.Equal(buf, raw[:width]) {
				t.Fatal("retained old data")
			}
			must(old.Close())
			verify, e := s.Verify(true)
			must(e)
			if !verify.OK() {
				t.Fatal(verify.Issues)
			}
			if variants == 1 && physicalFolds != 0 {
				t.Fatal("identical data unexpectedly caused physical fold", physicalFolds)
			}
			t.Logf("native shadow variants=%d peak=%d selective=%s full=%s physical-folds=%d", variants, peakShadow, totalSelective, totalFull, physicalFolds)
			t.Logf("actual variants=%d generations=%d debt-reset-events=%d max-logical-debt=%d retained-distinct-data=%d components=%d accrued-native-edit-wall=%s", variants, len(gens), folds, maxDebt, retained, components, totalTime)
		})
	}
}

func TestBacklogTreeShadowHighDebt2798(t *testing.T) {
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
	const width = 1 << 20
	for i := 0; i < 20; i++ {
		at := (i % 8) * width
		must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/large-%02d", i), Data: raw[at : at+width]}))
	}
	for i := 0; i < 1024; i++ {
		must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/item-%04d", i), Data: raw[10000+i*64 : 10064+i*64]}))
	}
	first, e := w.Commit()
	must(e)
	must(w.Close())
	w, e = s.FileTreeOpen(tr.Tree, first.Gen)
	must(e)
	for i := 0; i < 18; i++ {
		must(w.Apply(&FileTreeOp{Op: "remove", Path: fmt.Sprintf("/large-%02d", i)}))
	}
	// Nonidentical old rows still count even if several files share data.
	shadow, e := w.st.view.ftShadowDebt(ftDeadBytes + 1)
	must(e)
	if shadow != ftDeadBytes+1 || w.dead <= ftDeadBytes {
		t.Fatal("genuine high debt bound", w.dead, shadow)
	}
	next, e := w.Commit()
	must(e)
	must(w.Close())
	if len(next.runs) != 0 || next.dead != 0 {
		t.Fatal("genuine high debt not folded", next.dead, len(next.runs))
	}
	old, e := s.FileTreeOpenReader(tr.Tree, first.Gen)
	must(e)
	f, e := old.Open("/large-00")
	must(e)
	buf := make([]byte, width)
	n, e := f.ReadAt(buf, 0)
	must(e)
	if n != width || !bytes.Equal(buf, raw[:width]) {
		t.Fatal("old data")
	}
	must(old.Close())
	current, e := s.FileTreeOpenReader(tr.Tree, next.Gen)
	must(e)
	if _, e = current.Stat("/large-00"); e == nil {
		t.Fatal("removed path")
	}
	f, e = current.Open("/large-19")
	must(e)
	n, e = f.ReadAt(buf, 0)
	must(e)
	if n != width || !bytes.Equal(buf, raw[3*width:4*width]) {
		t.Fatal("current data")
	}
	must(current.Close())
	// Explicit existing clean must still fold even when exact data is unchanged.
	w, e = s.FileTreeOpen(tr.Tree, next.Gen)
	must(e)
	w.clean = true
	must(w.Apply(&FileTreeOp{Op: "put", Path: "/large-19", Data: raw[3*width : 4*width], Mtime: "@1800000000.000000000"}))
	final, e := w.Commit()
	must(e)
	must(w.Close())
	if len(final.runs) != 0 || final.dead != 0 {
		t.Fatal("explicit fold skipped")
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("native genuine logical old-row debt saturated at %d; actual fold and explicit clean/old-current exact, deep", shadow)
}
