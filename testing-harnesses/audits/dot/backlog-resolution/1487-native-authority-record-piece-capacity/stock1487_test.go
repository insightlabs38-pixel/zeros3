package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

func stockAuthRecord1487(b []byte) (*authRecord, error) {
	if len(b) < 8+32+4 || len(b) > authMaxRecord {
		return nil, errAuthCorrupt
	}
	body, tail := b[:len(b)-4], b[len(b)-4:]
	if crc32.Checksum(body, castagnoliTable) != binary.LittleEndian.Uint32(tail) {
		return nil, fmt.Errorf("%w: checksum", errAuthCorrupt)
	}
	if string(body[:4]) != authMagic || body[4] != authRecVersion {
		return nil, fmt.Errorf("%w: magic or version", errAuthCorrupt)
	}
	r := &authRecord{Form: body[5], Depth: body[6]}
	if r.Form < authFormPin || r.Form > authFormDelta || r.Depth > authHardDepth {
		return nil, fmt.Errorf("%w: form or depth", errAuthCorrupt)
	}
	pos := 7
	if len(body)-pos < 32 {
		return nil, errAuthCorrupt
	}
	copy(r.SHA[:], body[pos:])
	pos += 32
	uv := func() (uint64, bool) {
		v, n := binary.Uvarint(body[pos:])
		if n <= 0 {
			return 0, false
		}
		pos += n
		return v, true
	}
	sz, ok1 := uv()
	gen, ok2 := uv()
	if !ok1 || !ok2 || sz == 0 || int64(sz) < 0 {
		return nil, errAuthCorrupt
	}
	r.Size, r.Gen = int64(sz), gen
	if pos >= len(body) {
		return nil, errAuthCorrupt
	}
	ns := int(body[pos])
	pos++
	if ns > 16 || len(body)-pos < ns*8 {
		return nil, errAuthCorrupt
	}
	for i := 0; i < ns; i++ {
		r.Sketch = append(r.Sketch, binary.LittleEndian.Uint64(body[pos:]))
		pos += 8
	}
	if pos >= len(body) {
		return nil, errAuthCorrupt
	}
	nb := int(body[pos])
	pos++
	if nb > xdMaxBases {
		return nil, errAuthLimit
	}
	for i := 0; i < nb; i++ {
		if len(body)-pos < 32 {
			return nil, errAuthCorrupt
		}
		var x xdBaseRef
		copy(x.SHA[:], body[pos:])
		pos += 32
		s, ok := uv()
		if !ok || int64(s) < 1 || int64(s) > authMaxContent {
			return nil, errAuthCorrupt
		}
		x.Size = int64(s)
		r.Bases = append(r.Bases, x)
	}
	np, ok := uv()
	if !ok || np > authMaxPieces || np > uint64(len(body)-pos)/33 {
		return nil, errAuthCorrupt
	}
	var psum int64
	for i := uint64(0); i < np; i++ {
		var p authPiece
		copy(p.SHA[:], body[pos:])
		pos += 32
		l, ok := uv()
		if !ok || l < 1 || l > maxPackedChunkBytes {
			return nil, errAuthCorrupt
		}
		p.Len = int64(l)
		psum += p.Len
		r.Pieces = append(r.Pieces, p)
	}
	switch r.Form {
	case authFormPin:
		if psum != r.Size || len(r.Bases) != 0 || r.Depth != 0 {
			return nil, fmt.Errorf("%w: pin lengths", errAuthCorrupt)
		}
	case authFormDelta:
		if len(r.Pieces) == 0 || len(r.Bases) == 0 || r.Depth == 0 {
			return nil, fmt.Errorf("%w: delta shape", errAuthCorrupt)
		}
	case authFormRep:
		// B8: a rep may reference bodies (canonical streams); they are its bases and set its depth.
		if len(r.Pieces) != 0 || (len(r.Bases) == 0) != (r.Depth == 0) {
			return nil, fmt.Errorf("%w: rep shape", errAuthCorrupt)
		}
		rl, ok := uv()
		if !ok || rl > uint64(len(body)-pos) {
			return nil, errAuthCorrupt
		}
		root, err := unmarshalRepRoot(body[pos : pos+int(rl)])
		if err != nil {
			return nil, err
		}
		pos += int(rl)
		if root.ObjSHA != r.SHA || root.ObjSize != r.Size {
			return nil, fmt.Errorf("%w: rep root names another object", errAuthCorrupt)
		}
		r.Root = root
	}
	if pos != len(body) {
		return nil, fmt.Errorf("%w: %d trailing bytes", errAuthCorrupt, len(body)-pos)
	}
	return r, nil
}
