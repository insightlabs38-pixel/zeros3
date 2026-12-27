package main

import "encoding/binary"

func recipeMeta2167(b []byte, lim hcLz4z3Limits) (hcLz4z3Recipe, int, error) {
	lim = lim.norm()
	var r hcLz4z3Recipe
	if len(b) < 1 {
		return r, 0, hcLz4z3_recipeErr("empty recipe")
	}
	r.Kind = int(b[0])
	i := 1
	uv := func() (uint64, bool) {
		v, n := binary.Uvarint(b[i:])
		if n <= 0 {
			return 0, false
		}
		i += n
		return v, true
	}
	switch r.Kind {
	case hcLz4z3KindExplicit:
	case hcLz4z3KindPredicted, hcLz4z3KindHybrid:
		if len(b) < 2 {
			return r, 0, hcLz4z3_recipeErr("truncated predictor id")
		}
		r.Pred = int(b[1])
		i = 2
		a, ok := uv()
		if !ok || a < 1 || a > 1<<20 {
			return r, 0, hcLz4z3_recipeErr("acceleration")
		}
		r.Accel = int(a)
		if r.Kind == hcLz4z3KindHybrid {
			p, ok := uv()
			if !ok || p > uint64(lim.MaxSeqs) {
				return r, 0, hcLz4z3_recipeErr("prefix")
			}
			r.Prefix = int(p)
		}
	default:
		return r, 0, hcLz4z3_recipeErr("kind %d", r.Kind)
	}
	if r.Kind != hcLz4z3KindPredicted {
		n, ok := uv()
		if !ok || n > uint64(lim.MaxSeqs) || n > uint64(len(b)-i) {
			return r, 0, hcLz4z3_recipeErr("sequence count")
		}
		for k := uint64(0); k < n; k++ {
			l, ok := uv()
			if !ok || l > uint64(lim.MaxDecoded) {
				return r, 0, hcLz4z3_recipeErr("literal run")
			}
			_ = l
			if k == n-1 {
				break // the final sequence is literal-only
			}
			m, ok1 := uv()
			o, ok2 := uv()
			if !ok1 || !ok2 || m > uint64(lim.MaxDecoded) || o < 1 || o > hcLz4z3_maxOff {
				return r, 0, hcLz4z3_recipeErr("match fields")
			}
			_ = m
			_ = o
		}
	}
	return r, i, nil
}
