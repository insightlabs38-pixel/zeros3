package main

import (
	"container/heap"
	"math"
)

func ma2712StockPlan(tbl *digestTable, ms []wholeMember, groups [][]int32, budget int64, scratch []int32) *wholePlan {
	nrefs := 0
	for _, g := range groups {
		for _, j := range g {
			nrefs += len(ms[j].refs)
		}
	}
	p := &wholePlan{seqM: make([]uint32, 0, nrefs), seqR: make([]int32, 0, nrefs)}
	seqC := make([]uint32, 0, nrefs)
	type cur struct {
		off int64
		j   int32
		i   int32
	}
	var h []cur // min-heap by (off, j)
	less := func(a, b cur) bool { return a.off < b.off || a.off == b.off && a.j < b.j }
	down := func(i int) {
		for {
			l := 2*i + 1
			if l >= len(h) {
				return
			}
			if r := l + 1; r < len(h) && less(h[r], h[l]) {
				l = r
			}
			if !less(h[l], h[i]) {
				return
			}
			h[i], h[l] = h[l], h[i]
			i = l
		}
	}
	for _, g := range groups {
		h = h[:0]
		for _, j := range g {
			h = append(h, cur{0, j, 0})
		}
		for i := len(h)/2 - 1; i >= 0; i-- {
			down(i)
		}
		for len(h) > 0 {
			c := &h[0]
			m := &ms[c.j]
			ci := m.refs[c.i]
			p.seqM = append(p.seqM, uint32(c.j))
			seqC = append(seqC, ci)
			c.off += tbl.lens[ci]
			if c.i++; int(c.i) == len(m.refs) {
				h[0] = h[len(h)-1]
				h = h[:len(h)-1]
			}
			down(0)
		}
	}
	// next use of the same chunk, for each reference
	const never = math.MaxInt32
	next := make([]int32, len(seqC))
	last := scratch // last position of each chunk, from the end
	for _, c := range seqC {
		last[c] = never
	}
	for q := len(seqC) - 1; q >= 0; q-- {
		c := seqC[q]
		next[q] = last[c]
		last[c] = int32(q)
	}
	// Belady's MIN with a byte budget: keep a read's bytes while its next use is
	// among the nearest; evict the farthest next use first.
	kept := scratch // reuse: read kept for each chunk, or -1
	for _, c := range seqC {
		kept[c] = -1
	}
	defer func() {
		for _, c := range p.reads {
			kept[c] = -1
		}
	}()
	keptNext := make(map[uint32]int32)
	var far wholeFar
	var used int64
	for q, c := range seqC {
		r := kept[c]
		if r < 0 {
			r = int32(len(p.reads))
			p.reads = append(p.reads, c)
			p.uses = append(p.uses, 0)
		}
		p.seqR = append(p.seqR, r)
		p.uses[r]++
		nu := next[q]
		switch {
		case nu == never:
			if kept[c] >= 0 {
				kept[c] = -1
				delete(keptNext, c)
				used -= tbl.lens[c]
			}
		case kept[c] >= 0:
			keptNext[c] = nu
			far.pushTyped(wholeFarEnt{nu, c})
		case tbl.lens[c] <= budget:
			kept[c] = r
			keptNext[c] = nu
			used += tbl.lens[c]
			far.pushTyped(wholeFarEnt{nu, c})
			for used > budget {
				e := far.popTyped()
				if kept[e.c] < 0 || keptNext[e.c] != e.next {
					continue // stale
				}
				kept[e.c] = -1
				delete(keptNext, e.c)
				used -= tbl.lens[e.c]
			}
			p.peak = max(p.peak, used)
		}
		if len(far) > 2*len(keptNext)+64 {
			l := far[:0]
			for _, e := range far {
				if kept[e.c] >= 0 && keptNext[e.c] == e.next {
					l = append(l, e)
				}
			}
			far = l
			heap.Init(&far)
		}
	}
	return p
}
