package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strings"
)

// Independent reference for callers needing fully decoded references but not the packed rows.
func expandManifest256Refs(data []byte, text bool, get listGetter) (manifestV1, error) {
	if !isPagedManifest(data) {
		m, _, e := expandManifest(data, true, text, nil, get, nil)
		return m, e
	}
	m, tail, e := decodePagedManifest(data, false, text, nil)
	if e != nil {
		return m, e
	}
	l := &m.pages.list
	if l.rows+int64(len(tail)/manifestBinChunk) > 1<<16 {
		m, _, e = expandManifest(data, true, text, nil, get, nil)
		return m, e
	}
	n := int(l.rows) + len(tail)/manifestBinChunk
	refs := make([]chunkRef, 0, n)
	var digest strings.Builder
	digest.Grow(2 * sha256.Size * n)
	add := func(rows []byte) {
		for ; len(rows) > 0; rows = rows[manifestBinChunk:] {
			var h [2 * sha256.Size]byte
			hex.Encode(h[:], rows[:sha256.Size])
			digest.Write(h[:])
			refs = append(refs, chunkRef{Length: int64(binary.LittleEndian.Uint32(rows[sha256.Size:]))})
		}
	}
	e = listWalk(l, 0, 0, l.bytes, get, func(r *listRef, _, rows []byte, _ int64, e error) {
		if e == nil && r.level == 0 {
			add(rows)
		}
	})
	if e != nil {
		return m, e
	}
	add(tail)
	all := digest.String()
	for i := range refs {
		refs[i].SHA256 = all[i*2*sha256.Size : (i+1)*2*sha256.Size]
	}
	m.pages = nil
	m.Chunks = refs
	return m, nil
}
