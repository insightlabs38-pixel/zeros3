package main

func expandManifest256Stock(data []byte, refs, text bool, obj *[]byte, get listGetter, visit func(*listRef, []byte, error)) (manifestV1, []byte, error) {
	if !isPagedManifest(data) {
		return decodeBinaryManifestObj(data, refs, text, obj)
	}
	m, tail, err := decodePagedManifest(data, false, text, obj)
	if err != nil {
		return m, nil, err
	}
	l := &m.pages.list
	rows := make([]byte, 0, min(int(l.rows), 1<<16)*manifestBinChunk+len(tail)) // a longer claim is allocated as its leaves are read
	err = listWalk(l, 0, 0, l.bytes, get, func(r *listRef, data, nodeRows []byte, _ int64, err error) {
		if visit != nil {
			visit(r, data, err)
		}
		if err == nil && r.level == 0 {
			rows = append(rows, nodeRows...)
		}
	})
	if err != nil {
		return m, nil, err
	}
	m.pages = nil
	rows = append(rows, tail...)
	if refs {
		m.Chunks = rowChunkRefs(rows)
	}
	return m, rows, nil
}
