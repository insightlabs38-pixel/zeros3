package main

import (
	"cmp"
	"slices"
)

func (x *rsIndex) postingsStock3859(h uint64) []int32 {
	lo, hi := int(x.dir[h>>x.shift]), int(x.dir[h>>x.shift+1])
	i, j := lo, hi // first posting >= h
	for i < j {
		if m := int(uint(i+j) >> 1); x.hs[m] < h {
			i = m + 1
		} else {
			j = m
		}
	}
	k := hi // first posting > h: O(log n) for common fingerprints
	for j := i; j < k; {
		if m := int(uint(j+k) >> 1); x.hs[m] <= h {
			j = m + 1
		} else {
			k = m
		}
	}
	return x.nodes[i:k]
}

func (x *rsIndex) rankStock3859(v int32, size int64, ok func(int32) bool, extra []int32, share []int32) []rsCand {
	tf := x.feats[v]
	if len(tf) == 0 {
		return nil
	}
	lt := x.lvl[v]
	pl := make([][]int32, len(tf))
	sc := x.scratch()
	defer x.sc.Put(sc)
	rare, common := &sc.rare, &sc.common
	for i, f := range tf {
		ps := x.postingsStock3859(f.h)
		pl[i] = ps
		n := 0
		for _, u := range ps {
			if u == v || f.lvl < x.lvl[u] {
				continue
			}
			w := int64(1) << max(lt, x.lvl[u])
			if len(ps) <= x.p.Rare+1 {
				rare.add(u, w)
			} else if n++; n <= x.p.Rare {
				common.add(u, w)
			} else {
				break
			}
		}
	}
	type scored struct {
		u int32
		s int64
	}
	top := func(m *rsScores, k int) []int32 {
		var all []scored
		for _, u := range m.at {
			if ok(u) {
				all = append(all, scored{u, m.s[u]})
			}
			m.s[u] = 0
		}
		m.at = m.at[:0]
		slices.SortFunc(all, func(a, b scored) int { return cmp.Or(cmp.Compare(b.s, a.s), cmp.Compare(a.u, b.u)) })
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
	cs := make([]rsCand, len(short))
	for k, u := range short {
		l := max(lt, x.lvl[u])
		cs[k] = rsCand{u: u, bits: make([]uint64, (len(tf)+63)/64), w: int64(1) << l, lvl: l, share: share}
		sc.slot[u] = int32(k + 1)
	}
	hold := func(k, i int) {
		if c, bit := &cs[k], uint64(1)<<(i%64); tf[i].lvl >= c.lvl && c.bits[i/64]&bit == 0 {
			c.bits[i/64] |= bit
			c.cov += c.weight(i)
		}
	}
	// DF153: one walk of a fingerprint's holders finds every shortlisted one among them; only a fingerprint that far
	// more contents hold is searched for each. The versions of a history hold most fingerprints in common.
	for i, ps := range pl {
		if len(ps) > 8*len(short) {
			for k, u := range short {
				if rsHolds(ps, u) {
					hold(k, i)
				}
			}
			continue
		}
		for _, u := range ps {
			if k := sc.slot[u]; k > 0 {
				hold(int(k-1), i)
			}
		}
	}
	for _, u := range short {
		sc.slot[u] = 0
	}
	out := cs[:0]
	for _, c := range cs {
		if c.cov = min(c.cov, size); c.cov > 0 {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b rsCand) int { return cmp.Or(cmp.Compare(b.cov, a.cov), cmp.Compare(a.u, b.u)) })
	return out
}
