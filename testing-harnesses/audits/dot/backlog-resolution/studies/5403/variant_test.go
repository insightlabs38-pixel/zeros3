package main

import (
	"fmt"
	"slices"
)

func annLinksOf5403(b []byte, first uint32, count, n, most, slabSize int, groups *[]int, allocs *[]int) (*annLinks, error) {
	*groups = make([]int, count)
	for i := range *groups {
		(*groups)[i] = -1
	}
	*allocs = nil
	used := 0
	active := -1
	l := &annLinks{kind: make([]byte, count), links: make([][]uint32, count)}
	bad := func(i int, why string) (*annLinks, error) {
		return nil, fmt.Errorf("%w: links of vertex %d: %s", errAnnCorrupt, int(first)+i, why)
	}
	r := ftReader{b: b}
	edges := 0
	var slab []uint32
	for i := range count {
		head := r.uint(uint64(4*most + 3))
		k, deg := byte(head&3), int(head>>2)
		if l.kind[i] = k; r.bad || deg > most || (k == annFree || k == annTwin) && deg > 0 {
			return bad(i, "form")
		}
		self := uint64(first) + uint64(i)
		switch k {
		case annTwin:
			c := r.uint(uint64(n - 1))
			if r.bad || c == self {
				return bad(i, "twin")
			}
			l.links[i] = []uint32{uint32(c)}
			(*groups)[i] = len(*allocs)
			*allocs = append(*allocs, 1)
			used++
		case annLinked, annTwinned:
			var out []uint32
			if deg == 0 {
				out = make([]uint32, 0)
			} else {
				if len(slab) < deg {
					slab = make([]uint32, max(deg, min(slabSize, len(r.b))))
					active = len(*allocs)
					*allocs = append(*allocs, cap(slab))
				}
				out = slab[:deg:deg]
				(*groups)[i] = active
				used += deg
				slab = slab[deg:]
			}
			var at int64
			for j := range out {
				if j == 0 {
					z := r.uint(uint64(2*n + 1))
					at = int64(self) + (int64(z>>1) ^ -int64(z&1))
				} else {
					at += 1 + int64(r.uint(uint64(n)))
				}
				if r.bad || at < 0 || at >= int64(n) || at == int64(self) {
					return bad(i, "a link")
				}
				out[j] = uint32(at)
			}
			l.links[i] = out
			if k == annTwinned {
				m := int(r.uint(uint64(n)))
				t := annList(&r, m, uint64(n))
				if r.bad || m == 0 || slices.Contains(t, uint32(self)) {
					return bad(i, "twins")
				}
				if l.twins == nil {
					l.twins = map[int][]uint32{}
				}
				l.twins[i] = t
				edges += m
			}
		}
		edges += deg
	}
	if r.bad || len(r.b) != 0 {
		return bad(count, "length")
	}
	total := 0
	for _, n := range *allocs {
		total += n
	}
	l.size = int64(len(b)) + int64(4*(edges+total-used)+26*count) + 100
	return l, nil
}
