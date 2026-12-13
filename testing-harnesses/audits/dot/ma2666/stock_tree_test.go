package main

import (
	"cmp"
	"slices"
)

type ma2666DenseTree struct {
	boundary [32]byte
	levels   [namespaceProjectionDepth + 1][][32]byte
	leaves   map[int][]projectionRow
	rows     int
}

func ma2666StockTree(boundary [32]byte, rows []projectionRow) (*ma2666DenseTree, error) {
	if len(rows) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	t := &ma2666DenseTree{boundary: boundary, leaves: make(map[int][]projectionRow)}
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

func (t *ma2666DenseTree) root() [32]byte { return t.levels[0][0] }

func (t *ma2666DenseTree) affected(edits []projectionEdit) (map[int][]projectionRow, []byte, int, error) {
	leaves := make(map[int][]projectionRow)
	status := make([]byte, len(edits))
	var previous string
	for i, edit := range edits {
		if len(edit.key) > metaPageKeyMax || i > 0 && edit.key <= previous {
			return nil, nil, 0, errProjectionProof
		}
		previous = edit.key
		id := projectionLeafNumber(t.boundary, edit.key)
		rows, copied := leaves[id]
		if !copied {
			rows = slices.Clone(t.leaves[id])
		}
		at, found := slices.BinarySearchFunc(rows, edit.key, func(row projectionRow, k string) int {
			return cmp.Compare(row.key, k)
		})
		switch {
		case edit.remove && found:
			rows = slices.Delete(rows, at, at+1)
			status[i] = 3 // removed
		case edit.remove:
		case found && rows[at].sum == edit.sum:
			if edit.guard != [32]byte{} {
				rows[at].guard = edit.guard
			}
		case found:
			rows[at] = newProjectionRow(t.boundary, edit.key, edit.sum)
			rows[at].guard = edit.guard
			status[i] = 2 // changed
		default:
			rows = slices.Insert(rows, at, newProjectionRow(t.boundary, edit.key, edit.sum))
			rows[at].guard = edit.guard
			status[i] = 1 // added
		}
		leaves[id] = rows
	}
	count := t.rows
	for id, rows := range leaves {
		count += len(rows) - len(t.leaves[id])
	}
	if count > namespaceProjectionRows {
		return nil, nil, 0, errProjectionUnavailable
	}
	return leaves, status, count, nil
}

// fold rebuilds affected ancestors. When commit is false it is a dry
// proof against a peer root and retains the original live projection.
func (t *ma2666DenseTree) fold(leaves map[int][]projectionRow, commit bool) [32]byte {
	if len(leaves) == 0 {
		return t.root()
	}
	lvl := namespaceProjectionDepth
	changed := make(map[int][32]byte, len(leaves))
	for id, rows := range leaves {
		changed[id] = projectionLeaf(rows)
		if commit {
			if len(rows) > 0 {
				t.leaves[id] = rows
			} else {
				delete(t.leaves, id)
			}
		}
	}
	for {
		if commit {
			for id, sum := range changed {
				t.levels[lvl][id] = sum
			}
		}
		if lvl == 0 {
			return changed[0]
		}
		parents := make(map[int][32]byte, len(changed)/namespaceProjectionWidth+1)
		for id := range changed {
			parent := id / namespaceProjectionWidth
			if _, done := parents[parent]; done {
				continue
			}
			start := parent * namespaceProjectionWidth
			children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])
			for i := range children {
				if s, ok := changed[start+i]; ok {
					children[i] = s
				}
			}
			parents[parent] = projectionBranch(lvl-1, &children)
		}
		changed = parents
		lvl--
	}
}
