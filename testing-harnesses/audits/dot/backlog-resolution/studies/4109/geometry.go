package main

import (
	"fmt"
	"sort"
)

type binGeometry4109 struct {
	shift, depth uint
	capacity     uint64
	limit        uint64
}

func newBinGeometry4109(shift, depth uint) (binGeometry4109, error) {
	if shift == 0 || depth > 10 || shift+3*depth >= 63 {
		return binGeometry4109{}, fmt.Errorf("invalid bin geometry")
	}
	return binGeometry4109{shift, depth, 1 << (shift + 3*depth), ((1 << (3 * (depth + 1))) - 1) / 7}, nil
}
func (g binGeometry4109) checkSorted(ids []uint32) error {
	for i, k := range ids {
		if uint64(k) >= g.limit || i > 0 && ids[i-1] >= k {
			return fmt.Errorf("invalid bin directory")
		}
	}
	return nil
}
func (g binGeometry4109) selectBins(ids []uint32, a, z uint64, dst []uint32) ([]uint32, error) {
	if a >= z || z > g.capacity {
		return nil, fmt.Errorf("coordinate range")
	}
	for l := uint(0); l <= g.depth; l++ {
		shift := g.shift + 3*(g.depth-l)
		base := ((uint64(1) << (3 * l)) - 1) / 7
		lo, hi := base+(a>>shift), base+((z-1)>>shift)
		p := sort.Search(len(ids), func(i int) bool { return uint64(ids[i]) >= lo })
		q := sort.Search(len(ids), func(i int) bool { return uint64(ids[i]) > hi })
		dst = append(dst, ids[p:q]...)
	}
	return dst, nil
}
func (g binGeometry4109) geometricOracle(ids []uint32, a, z uint64) []uint32 {
	return g.geometricOracleInto(ids, a, z, nil)
}
func (g binGeometry4109) geometricOracleInto(ids []uint32, a, z uint64, out []uint32) []uint32 {
	for _, k := range ids {
		for l := int(g.depth); l >= 0; l-- {
			base := ((uint64(1) << (3 * uint(l))) - 1) / 7
			if uint64(k) >= base {
				shift := g.shift + 3*(g.depth-uint(l))
				lo := (uint64(k) - base) << shift
				hi := lo + (uint64(1) << shift)
				if lo < z && hi > a {
					out = append(out, k)
				}
				break
			}
		}
	}
	return out
}
