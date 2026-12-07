package main

import (
	"cmp"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

type lr207P struct {
	h    uint64
	node int32
}

func lr207Cmp(a, b lr207P) int {
	return cmp.Or(cmp.Compare(a.h, b.h), cmp.Compare(a.node, b.node))
}

// Only reuse rows whose content identity and feature bytes the caller supplied,
// and only if their ordinals preserve order. Otherwise rebuild; changing the
// order of equal hashes can change a capped discovery shortlist.
func lr207Merge(old *rsIndex, remap []int32, p rsParams, feats [][]rsFeat, levels []uint8) (*rsIndex, bool) {
	if old == nil || len(old.feats) != len(remap) {
		return newRSIndex(p, feats, levels), false
	}
	keep := make([]bool, len(feats))
	last := int32(-1)
	for i, z := range remap {
		if z == -1 {
			continue
		}
		if z <= last || int(z) >= len(feats) || old.lvl[i] != levels[z] || !slices.Equal(old.feats[i], feats[z]) {
			return newRSIndex(p, feats, levels), false
		}
		last = z
		keep[z] = true
	}
	var n, add int
	for v, fs := range feats {
		n += len(fs)
		if !keep[v] {
			add += len(fs)
		}
	}
	extra := make([]lr207P, 0, add)
	for v, fs := range feats {
		if keep[v] {
			continue
		}
		for _, f := range fs {
			extra = append(extra, lr207P{f.h, int32(v)})
		}
	}
	slices.SortFunc(extra, lr207Cmp)
	b := min(max(bits.Len(uint(n/4)), 8), 22)
	out := &rsIndex{p: p, hs: make([]uint64, n), nodes: make([]int32, n), dir: make([]uint32, 1<<b+1), shift: uint8(64 - b), feats: feats, lvl: levels}
	i, j, k := 0, 0, 0
	for at := range n {
		for i < len(old.hs) && remap[old.nodes[i]] < 0 {
			i++
		}
		var use lr207P
		if i == len(old.hs) || j < len(extra) && lr207Cmp(extra[j], lr207P{old.hs[i], remap[old.nodes[i]]}) < 0 {
			use = extra[j]
			j++
		} else {
			use = lr207P{old.hs[i], remap[old.nodes[i]]}
			i++
		}
		out.hs[at], out.nodes[at] = use.h, use.node
		bucket := int(use.h >> out.shift)
		for k <= bucket {
			out.dir[k] = uint32(at)
			k++
		}
	}
	for ; k < len(out.dir); k++ {
		out.dir[k] = uint32(n)
	}
	return out, true
}
func lr207Same(t *testing.T, a, b *rsIndex) {
	t.Helper()
	if a.shift != b.shift || !slices.Equal(a.hs, b.hs) || !slices.Equal(a.nodes, b.nodes) || !slices.Equal(a.dir, b.dir) {
		t.Fatal("rebuild arrays differ")
	}
}
func lr207Shape(n, per, changed int, skew bool) (*rsIndex, []int32, [][]rsFeat, []uint8) {
	r := rand.New(rand.NewPCG(207, 403))
	old := make([][]rsFeat, n)
	before := make([]uint8, n)
	next := make([][]rsFeat, 0, n)
	after := make([]uint8, 0, n)
	remap := make([]int32, n)
	gen := func() []rsFeat {
		fs := make([]rsFeat, per)
		for i := range fs {
			h := r.Uint64()
			if skew && i%4 == 0 {
				h = uint64(i)
			}
			fs[i] = rsFeat{h: h, pos: uint32(i), lvl: 9}
		}
		return fs
	}
	for i := range old {
		old[i] = gen()
		before[i] = 8
		replace := changed > 0 && i%1000 < changed
		if replace {
			remap[i] = -1
			if i&1 == 0 {
				continue
			}
			next = append(next, gen())
		} else {
			remap[i] = int32(len(next))
			next = append(next, old[i])
		}
		after = append(after, 8)
	}
	for len(next) < n {
		next = append(next, gen())
		after = append(after, 8)
	}
	return newRSIndex(rsDefaultParams(), old, before), remap, next, after
}
func TestLR207ExactRebuild(t *testing.T) {
	for _, skew := range []bool{false, true} {
		for _, change := range []int{0, 5, 50, 200, 800, 1000} {
			old, remap, next, lvl := lr207Shape(1100, 60, change, skew)
			got, ok := lr207Merge(old, remap, old.p, next, lvl)
			if !ok {
				t.Fatal("unexpected fallback", change)
			}
			lr207Same(t, newRSIndex(old.p, next, lvl), got)
			if change == 0 {
				bad := slices.Clone(remap)
				bad[0], bad[1] = bad[1], bad[0]
				got, ok = lr207Merge(old, bad, old.p, next, lvl)
				if ok {
					t.Fatal("reordered rows were reused")
				}
				lr207Same(t, newRSIndex(old.p, next, lvl), got)
				next[1] = slices.Clone(next[1])
				next[1][0].pos++
				if _, ok = lr207Merge(old, remap, old.p, next, lvl); ok {
					t.Fatal("changed metadata was not rejected")
				}
			}
		}
	}
}

func TestLR207NativeNodeMap(t *testing.T) {
	l := df24Lab(t)
	makeGraph := func() *rgGraph { return df24Graph(t, l.s, OptimizePolicy{}) }
	a := makeGraph()
	for i := range 6 {
		l.put(fmt.Sprintf("lr207-%03d", i), b5Text(uint64(207+i), 45<<10))
	}
	l.reclaim()
	b := makeGraph()
	if a.rs == nil || b.rs == nil {
		t.Fatal("expected regional discovery index")
	}
	remap := make([]int32, len(a.rs.feats))
	for i := range remap {
		remap[i] = -1
		v, hit := b.idx[a.nodes[i].sha]
		if hit && int(v) < len(b.rs.feats) {
			remap[i] = v
		}
	}
	got, reused := lr207Merge(a.rs, remap, b.rs.p, b.rs.feats, b.rs.lvl)
	lr207Same(t, b.rs, got)
	t.Logf("LR207 native old_postings %d new %d monotone_validated %t", len(a.rs.hs), len(b.rs.hs), reused)
}

var lr207Result *rsIndex

func BenchmarkLR207(b *testing.B) {
	for _, skew := range []bool{false, true} {
		for _, churn := range []int{0, 5, 50, 200, 800} {
			old, remap, next, lvl := lr207Shape(5000, 200, churn, skew)
			for _, reuse := range []bool{false, true} {
				b.Run(fmt.Sprintf("skew%t/churn%d/merge%t", skew, churn, reuse), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if reuse {
							lr207Result, _ = lr207Merge(old, remap, old.p, next, lvl)
						} else {
							lr207Result = newRSIndex(old.p, next, lvl)
						}
					}
					lr207Result = nil
				})
			}
		}
	}
}
