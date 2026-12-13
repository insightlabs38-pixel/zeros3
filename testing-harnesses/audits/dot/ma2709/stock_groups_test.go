package main

import (
	"cmp"
	"maps"
	"slices"
)

func ma2709StockWholeGroups(tbl *digestTable, ms []wholeMember, at []packLoc) [][]int32 {
	parent := make([]int32, len(ms))
	for j := range parent {
		parent[j] = int32(j)
	}
	var root func(j int32) int32
	root = func(j int32) int32 {
		for parent[j] != j {
			parent[j] = parent[parent[j]]
			j = parent[j]
		}
		return j
	}
	owner := make([]int32, tbl.len())
	for i := range owner {
		owner[i] = -1
	}
	nrefs := 0
	for j := range ms {
		nrefs += len(ms[j].refs)
		for _, c := range ms[j].refs {
			if o := owner[c]; o < 0 {
				owner[c] = int32(j)
			} else if a, b := root(o), root(int32(j)); a != b {
				parent[max(a, b)] = min(a, b)
			}
		}
	}
	// group members by root; a group sorts at its earliest first chunk
	groups := map[int32][]int32{}
	for j := range ms {
		r := root(int32(j))
		groups[r] = append(groups[r], int32(j))
	}
	keys := slices.Collect(maps.Keys(groups))
	first := func(g []int32) packLoc {
		b := at[g[0]]
		for _, j := range g[1:] {
			if a := at[j]; a.pack < b.pack || a.pack == b.pack && a.off < b.off {
				b = a
			}
		}
		return b
	}
	pos := make(map[int32]packLoc, len(keys))
	for _, r := range keys {
		pos[r] = first(groups[r])
	}
	slices.SortFunc(keys, func(a, b int32) int {
		pa, pb := pos[a], pos[b]
		return cmp.Or(cmp.Compare(pa.pack, pb.pack), cmp.Compare(pa.off, pb.off), cmp.Compare(a, b))
	})
	out := make([][]int32, len(keys))
	for i, r := range keys {
		out[i] = groups[r]
	}
	return out
}
