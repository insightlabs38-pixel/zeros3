package main

import "encoding/binary"

func ma2680OldQuery(e *projectionCacheEntry, op byte, data []byte) ([]byte, error) {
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
		ids := projectionIDs(&r, t.levels[level].size)
		out = make([]byte, 0, len(ids)*namespaceProjectionWidth*width)
		for _, id := range ids {
			children := t.levels[level+1].bank(id)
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

func ma2680SizedQuery(e *projectionCacheEntry, op byte, data []byte) ([]byte, error) {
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
		ids := projectionIDs(&r, t.levels[level].size)
		stride := namespaceProjectionWidth * width
		out = make([]byte, len(ids)*stride)
		for i, id := range ids {
			children := t.levels[level+1].bank(id)
			if children == &projectionZeroBank {
				continue // the pre-zeroed reply already represents this bank
			}
			dst := out[i*stride : (i+1)*stride]
			for j := range children {
				copy(dst[j*width:(j+1)*width], children[j][:width])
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
