package main

import (
	"math/bits"
	"slices"
)

func adaptive119(c *repCLCtx, q []repCLSlot) ([]int, error) {
	var out []int
	seen := map[uint32]struct{}{}
	var marks []uint64
	// Large heaps stay sparse. For eligible heaps, spend the dense
	// bitmap only after observing enough distinct aliases to justify it.
	threshold := max(48, len(c.str)/2048)
	eligible := len(c.str) <= 1<<20
	count := 0
	for i := range q {
		s := &q[i]
		if s.Sp != repCLSpStr {
			continue
		}
		v := int(s.Val)
		if v >= len(c.str) {
			return nil, repCLunsup("#Strings offset %d outside the heap", v)
		}
		if v == 0 || c.str[v-1] == 0 {
			continue
		}
		if marks == nil {
			if _, ok := seen[s.Val]; ok {
				continue
			}
			seen[s.Val] = struct{}{}
			out = append(out, v)
			if eligible && len(out) == threshold {
				marks = make([]uint64, (len(c.str)+63)/64)
				for _, x := range out {
					marks[x>>6] |= uint64(1) << uint(x&63)
				}
				count = len(out)
				out = out[:0]
				seen = nil
			}
			continue
		}
		w, m := v>>6, uint64(1)<<uint(v&63)
		if marks[w]&m == 0 {
			marks[w] |= m
			count++
		}
	}
	if marks == nil {
		if out == nil {
			out = []int{}
		}
		slices.Sort(out)
		return out, nil
	}
	if cap(out) < count {
		out = make([]int, 0, count)
	}
	for i, v := range marks {
		for v != 0 {
			out = append(out, i*64+bits.TrailingZeros64(v))
			v &= v - 1
		}
	}
	return out, nil
}

// Keep the first few distinct aliases in a scratch buffer. This makes
// zero and one alias allocation-free apart from the result itself and
// avoids a heap-sized bitset on files with very sparse live references.
func hybrid119(c *repCLCtx, q []repCLSlot) ([]int, error) {
	if len(c.str) > 1<<20 {
		return map119(c, q)
	}
	var small [8]int
	var marks []uint64
	count := 0
	for i := range q {
		s := &q[i]
		if s.Sp != repCLSpStr {
			continue
		}
		v := int(s.Val)
		if v >= len(c.str) {
			return nil, repCLunsup("#Strings offset %d outside the heap", v)
		}
		if v == 0 || c.str[v-1] == 0 {
			continue
		}
		if marks == nil {
			already := false
			for j := 0; j < count; j++ {
				if small[j] == v {
					already = true
					break
				}
			}
			if already {
				continue
			}
			if count < len(small) {
				small[count] = v
				count++
				continue
			}
			marks = make([]uint64, (len(c.str)+63)/64)
			for _, v := range small {
				marks[v>>6] |= uint64(1) << uint(v&63)
			}
		}
		w, m := v>>6, uint64(1)<<uint(v&63)
		if marks[w]&m == 0 {
			marks[w] |= m
			count++
		}
	}
	if marks == nil {
		out := make([]int, count)
		copy(out, small[:count])
		slices.Sort(out)
		return out, nil
	}
	out := make([]int, 0, count)
	for i, v := range marks {
		for v != 0 {
			out = append(out, i*64+bits.TrailingZeros64(v))
			v &= v - 1
		}
	}
	return out, nil
}
