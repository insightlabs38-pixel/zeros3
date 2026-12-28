package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogTreeRepeatedDebt2795(t *testing.T) {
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
				must(w.Apply(&FileTreeOp{Op: "put", Path: fmt.Sprintf("/item-%04d", i), Data: raw[10000+i*64 : 10064+i*64], Mtime: "@1800000000.0"}))
			}
			must(w.Apply(&FileTreeOp{Op: "put", Path: "/hot", Data: raw[:width], Mtime: "@1800000000.0"}))
			initial, e = w.Commit()
			must(e)
			must(w.Close())
			last := initial
			folds := 0
			maxDebt := int64(0)
			var totalTime time.Duration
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
				must(w.Apply(&FileTreeOp{Op: "put", Path: "/hot", Data: raw[variant*width : (variant+1)*width], Mtime: fmt.Sprintf("@%d.0", 1800000000+i)}))
				next, e := w.Commit()
				must(e)
				must(w.Close())
				totalTime += time.Since(at)
				if next.Gen == last.Gen {
					t.Fatal("actual metadata update did not publish")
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
				must(r.Close())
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
			t.Logf("actual variants=%d generations=%d debt-reset-events=%d max-logical-debt=%d retained-distinct-data=%d components=%d accrued-native-edit-wall=%s", variants, len(gens), folds, maxDebt, retained, components, totalTime)
		})
	}
}
