package main

import (
	"cmp"
	"encoding/binary"
	"slices"
)

type ma2671DenseTree struct {
	boundary [32]byte
	levels   [namespaceProjectionDepth + 1][][32]byte
	leaves   map[int][]projectionRow
	rows     int
}

func ma2671DenseNew(boundary [32]byte, rows []projectionRow) (*ma2671DenseTree, error) {
	if len(rows) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	t := &ma2671DenseTree{boundary: boundary, leaves: make(map[int][]projectionRow)}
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

func (t *ma2671DenseTree) root() [32]byte { return t.levels[0][0] }

func (t *ma2671DenseTree) affected(edits []projectionEdit) (map[int][]projectionRow, []byte, int, error) {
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
func (t *ma2671DenseTree) fold(leaves map[int][]projectionRow, commit bool) [32]byte {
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

type ma2671DenseEntry struct {
	tree                 *ma2671DenseTree
	token                [16]byte
	mirror, bucketExists bool
}

func ma2671DenseQuery(e *ma2671DenseEntry, op byte, data []byte) ([]byte, error) {
	t := e.tree
	r := binaryManifestReader{rest: data}
	var out []byte
	switch op {
	case projectionRootRequest:
		root := t.root()
		out = append(out, e.token[:]...)
		out = append(out, root[:]...)
		out = append(out, byte(btoi(e.mirror)), byte(btoi(e.bucketExists)))
	case projectionBranchesRequest:
		level := r.count(namespaceProjectionDepth - 1)
		width := r.count(32)
		if width != 4 && width != 32 {
			return nil, errProjectionProof
		}
		ids := projectionIDs(&r, len(t.levels[level]))
		out = make([]byte, 0, len(ids)*namespaceProjectionWidth*width)
		for _, id := range ids {
			children := t.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]
			for _, child := range children {
				out = append(out, child[:width]...)
			}
		}
	case projectionHintsRequest:
		width := r.count(32)
		if width != 4 && width != 32 {
			return nil, errProjectionProof
		}
		ids := projectionIDs(&r, namespaceProjectionBatch)
		for _, id := range ids {
			entries := t.leaves[id]
			out = binary.AppendUvarint(out, uint64(len(entries)))
			for _, row := range entries {
				if width == 4 {
					out = binary.BigEndian.AppendUint32(out, row.hint)
				} else {
					full := projectionEntryDigest(t.boundary, row.key, row.sum)
					out = append(out, full[:]...)
				}
			}
			if len(out) > namespaceProjectionLimit {
				return nil, errProjectionUnavailable
			}
		}
	case projectionRowsRequest:
		mode := r.count(2)
		n := r.count(min(namespaceProjectionRows, len(r.rest)/2))
		last := projectionPosition{-1, -1}
		for range n {
			pos := projectionPosition{r.count(namespaceProjectionBatch - 1), r.count(namespaceProjectionRows - 1)}
			rows := t.leaves[pos.leaf]
			if r.err != nil || pos.row >= len(rows) || pos.leaf < last.leaf || pos.leaf == last.leaf && pos.row <= last.row {
				return nil, errProjectionProof
			}
			row := rows[pos.row]
			out = appendManifestString(out, row.key)
			if mode == 1 {
				out = append(out, row.sum[:]...)
			} else if mode == 2 {
				out = append(out, row.guard[:]...)
			}
			if len(out) > namespaceProjectionLimit {
				return nil, errProjectionUnavailable
			}
			last = pos
		}
	case projectionVerifyRequest:
		var want [32]byte
		copy(want[:], r.take(32))
		edits := projectionReadEdits(&r)
		if err := projectionDone(&r); err != nil {
			return nil, err
		}
		leaves, status, _, err := t.affected(edits)
		if err != nil {
			return nil, err
		}
		if t.fold(leaves, false) != want {
			return nil, errProjectionProof
		}
		out = status
	default:
		return nil, errProjectionProof
	}
	if err := projectionDone(&r); err != nil {
		return nil, err
	}
	return out, nil
}

func ma2671TinyNew(boundary [32]byte, rows []projectionRow) (*projectionTree, error) {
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
		if depth < 3 || len(t.leaves) >= min(513, level.size/namespaceProjectionWidth) {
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
