package main

import (
	"cmp"
	"slices"
)

func baselineProjectionBuild4044(boundary [32]byte, rows []projectionRow) (*projectionTree, error) {
	if len(rows) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	t := &projectionTree{boundary: boundary, leaves: make(map[int][]projectionRow)}
	for _, row := range rows {
		n := projectionLeafNumber(t.boundary, row.key)
		t.leaves[n] = append(t.leaves[n], row)
	}
	for level := range t.levels {
		t.levels[level] = make([][32]byte, 1<<(4*level))
	}
	for n, entries := range t.leaves {
		slices.SortFunc(entries, func(a, b projectionRow) int { return cmp.Compare(a.key, b.key) })
		for i := 1; i < len(entries); i++ {
			if entries[i-1].key == entries[i].key {
				return nil, errProjectionProof
			}
		}
		t.levels[namespaceProjectionDepth][n] = projectionLeaf(entries)
	}
	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		down := t.levels[level+1]
		for n := range t.levels[level] {
			t.levels[level][n] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[n*namespaceProjectionWidth:]))
		}
	}
	t.rows = len(rows)
	return t, nil
}
