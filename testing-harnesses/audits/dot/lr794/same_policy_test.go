package main

import (
	"container/heap"
	"math"
)

// Isolate ordering: reuse the exact incumbent byte-budget policy.
func lr794SamePolicy(tbl *digestTable, members []uint32, seqC []uint32, budget int64) *wholePlan {
	p := &wholePlan{seqM: members, seqR: make([]int32, 0, len(seqC))}
	scratch := wholeScratch(tbl)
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
			heap.Push(&far, wholeFarEnt{nu, c})
		case tbl.lens[c] <= budget:
			kept[c] = r
			keptNext[c] = nu
			used += tbl.lens[c]
			heap.Push(&far, wholeFarEnt{nu, c})
			for used > budget {
				e := heap.Pop(&far).(wholeFarEnt)
				if kept[e.c] < 0 || keptNext[e.c] != e.next {
					continue // stale
				}
				kept[e.c] = -1
				delete(keptNext, e.c)
				used -= tbl.lens[e.c]
			}
			p.peak = max(p.peak, used)
		}
	}
	return p
}
