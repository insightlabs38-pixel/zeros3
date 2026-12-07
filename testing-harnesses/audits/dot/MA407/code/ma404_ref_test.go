package main

import (
	"cmp"
	"slices"
)

func (x *rsIndex) ma404Reference(v int32, size int64, ok func(int32) bool, extra []int32, share []int32) []rsCand {
	tf := x.feats[v]
	if len(tf) == 0 {
		return nil
	}
	lt := x.lvl[v]
	pl := make([][]int32, len(tf))
	rare, common := map[int32]int64{}, map[int32]int64{}
	for i, f := range tf {
		ps := x.postings(f.h)
		pl[i] = ps
		n := 0
		for _, u := range ps {
			if u == v || f.lvl < x.lvl[u] {
				continue
			}
			w := int64(1) << max(lt, x.lvl[u])
			if len(ps) <= x.p.Rare+1 {
				rare[u] += w
			} else if n++; n <= x.p.Rare {
				common[u] += w
			} else {
				break
			}
		}
	}
	type sc struct {
		u int32
		s int64
	}
	top := func(m map[int32]int64, k int) []int32 {
		var all []sc
		for u, s := range m {
			if ok(u) {
				all = append(all, sc{u, s})
			}
		}
		slices.SortFunc(all, func(a, b sc) int { return cmp.Or(cmp.Compare(b.s, a.s), cmp.Compare(a.u, b.u)) })
		var out []int32
		for _, c := range all[:min(len(all), k)] {
			out = append(out, c.u)
		}
		return out
	}
	short := top(rare, x.p.Short)
	short = append(short, top(common, max(2, x.p.Short/6))...)
	for _, u := range extra {
		if u != v && ok(u) {
			short = append(short, u)
		}
	}
	slices.Sort(short)
	short = slices.Compact(short)
	var out []rsCand
	for _, u := range short {
		l := max(lt, x.lvl[u])
		c := rsCand{u: u, bits: make([]uint64, (len(tf)+63)/64), w: int64(1) << l, lvl: l, share: share}
		for i, f := range tf {
			if f.lvl >= l && rsHolds(pl[i], u) {
				c.bits[i/64] |= 1 << (i % 64)
				c.cov += c.weight(i)
			}
		}
		c.cov = min(c.cov, size)
		if c.cov > 0 {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b rsCand) int { return cmp.Or(cmp.Compare(b.cov, a.cov), cmp.Compare(a.u, b.u)) })
	return out
}
