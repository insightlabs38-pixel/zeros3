package main

import (
	"bytes"
	"maps"
	"slices"
)

func lr14OverlapTraverse(dest, source *projectionPeer, mirror, strict bool, state *lr14Waves) (projectionPlan, error) {
	p := projectionPlan{rounds: 1, strict: strict}
	lw, bw := 4, 4
	if strict {
		lw, bw = 32, 32
	}
	ids := []int{0}
	for level := 0; level < namespaceProjectionDepth && len(ids) > 0; level++ {
		request := projectionAppendIDs([]byte{byte(level), byte(bw)}, ids)
		left, right, err := state.branches(dest, source, level, ids, bw, request)
		if err != nil {
			return p, err
		}
		expected := len(ids) * namespaceProjectionWidth * bw
		if len(left) != expected || len(right) != expected {
			return p, errProjectionProof
		}
		var next []int
		at := 0
		for _, id := range ids {
			for child := range namespaceProjectionWidth {
				if !bytes.Equal(left[at:at+bw], right[at:at+bw]) {
					next = append(next, id*namespaceProjectionWidth+child)
				}
				at += bw
			}
		}
		ids = next
		p.rounds++
	}
	var absent, present []projectionPosition
	leafBatch := namespaceProjectionBatch
	if strict {
		leafBatch = 1024
	}
	for start := 0; start < len(ids); start += leafBatch {
		batch := ids[start:min(len(ids), start+leafBatch)]
		request := projectionAppendIDs([]byte{byte(lw)}, batch)
		state.steps++
		left, right, err := projectionPair(dest, source, projectionHintsRequest, request, request)
		if err != nil {
			return p, err
		}
		l := binaryManifestReader{rest: left}
		r := binaryManifestReader{rest: right}
		for _, id := range batch {
			a := l.take(l.count(namespaceProjectionRows) * lw)
			b := r.take(r.count(namespaceProjectionRows) * lw)
			if l.err != nil || r.err != nil {
				return p, errProjectionProof
			}
			absent = append(absent, projectionHintPositions(a, b, lw, id)...)
			present = append(present, projectionHintPositions(b, a, lw, id)...)
		}
		if projectionDone(&l) != nil || projectionDone(&r) != nil {
			return p, errProjectionProof
		}
		p.rounds++
	}
	var leftMode byte
	if mirror {
		leftMode = 2 // local root guard
	}
	state.steps++
	left, right, err := projectionPair(dest, source, projectionRowsRequest,
		projectionAppendPositions(absent, leftMode), projectionAppendPositions(present, 1))
	if err != nil {
		return p, err
	}
	a, err := projectionReadRows(dest.boundary, left, absent, mirror)
	if err != nil {
		return p, err
	}
	b, err := projectionReadRows(source.boundary, right, present, true)
	if err != nil {
		return p, err
	}
	p.rounds++
	edits := make(map[string]projectionEdit, len(a)+len(b))
	old := make(map[string]projectionEdit, len(a))
	for _, row := range a {
		old[row.key] = row
		edits[row.key] = projectionEdit{key: row.key, remove: true}
	}
	for _, row := range b {
		edits[row.key] = row
	}
	selected := make([]projectionEdit, 0, len(edits))
	for _, key := range slices.Sorted(maps.Keys(edits)) {
		selected = append(selected, edits[key])
	}
	state.steps++
	result, err := dest.exchange(projectionVerifyRequest, dest.token, projectionAppendEdits(slices.Clone(source.root[:]), selected))
	p.rounds++
	if err != nil {
		return p, err
	}
	if len(result) != len(selected) {
		return p, errProjectionProof
	}
	for i, code := range result {
		edit := selected[i]
		if code == 0 {
			continue
		}
		if code > 3 || (code == 3) != edit.remove {
			return p, errProjectionProof
		}
		p.edits, p.status = append(p.edits, edit), append(p.status, code)
		if mirror && edit.remove {
			p.guards = append(p.guards, old[edit.key])
		}
	}
	return p, nil
}
