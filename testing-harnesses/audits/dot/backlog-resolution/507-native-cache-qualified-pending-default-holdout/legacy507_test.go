package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
)

func (r *protReader) legacy507Row(s int, need []int) (map[int][]byte, error) {
	out := map[int][]byte{}
	var lost []int
	for _, j := range need {
		if lo, hi := r.g.span(j, s); lo == hi {
			continue
		}
		if b := r.slice(j, s); b != nil {
			out[j] = b
		} else {
			lost = append(lost, j)
		}
	}
	if len(lost) == 0 {
		return out, nil
	}
	var use []int
	got := make([][]byte, 0, r.g.k)
	for j := 0; j < r.g.k+r.g.m && len(use) < r.g.k; j++ {
		b, ok := out[j]
		if lo, hi := r.g.span(j, s); lo == hi {
			ok = true
		}
		if !ok && !slices.Contains(lost, j) {
			b = r.slice(j, s)
			ok = b != nil
		}
		if ok {
			use, got = append(use, j), append(got, b)
		}
	}
	if len(use) < r.g.k {
		return nil, fmt.Errorf("protect: %d of %d needed columns are intact in slice row %d", len(use), r.g.k, s)
	}
	inv, err := protDecoder(r.g.k, use)
	if err != nil {
		return nil, err
	}
	lo, hi := r.g.span(0, s)
	for _, j := range lost {
		v := make([]byte, hi-lo)
		for t := range use {
			protMulAdd(v, got[t], inv[j][t])
		}
		a, b := r.g.span(j, s)
		v = v[:b-a]
		if r.sums[j] != nil && sha256.Sum256(v) != r.sums[j][s] {
			return nil, fmt.Errorf("protect: column %d decodes to other bytes in slice row %d", j, s)
		}
		out[j] = v
	}
	return out, nil
}
