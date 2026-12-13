package main

import (
	"cmp"
	"slices"
)

func ma2674GuessedNew(boundary [32]byte, rows []projectionRow) (*projectionTree, error) {
	if len(rows) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	t := &projectionTree{boundary: boundary, leaves: make(map[int][]projectionRow)}
	for _, row := range rows {
		n := projectionLeafNumber(t.boundary, row.key)
		t.leaves[n] = append(t.leaves[n], row)
	}
	for depth := range t.levels {
		level := &t.levels[depth]
		level.size = 1 << (4 * depth)
		if depth < 3 || len(t.leaves) >= level.size/namespaceProjectionWidth {
			level.dense = make([][32]byte, level.size)
		} else {
			level.banks = make(map[int]*[namespaceProjectionWidth][32]byte)
		}
	}
	for n, entries := range t.leaves {
		slices.SortFunc(entries, func(a, b projectionRow) int { return cmp.Compare(a.key, b.key) })
		for i := 1; i < len(entries); i++ {
			if entries[i-1].key == entries[i].key {
				return nil, errProjectionProof
			}
		}
		t.levels[namespaceProjectionDepth].put(n, projectionLeaf(entries))
	}
	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		down := &t.levels[level+1]
		up := &t.levels[level]
		if down.dense != nil {
			for n := range up.size {
				up.put(n, projectionBranch(level, down.bank(n)))
			}
		} else {
			for n, children := range down.banks {
				up.put(n, projectionBranch(level, children))
			}
		}
	}
	t.rows = len(rows)
	return t, nil
}
