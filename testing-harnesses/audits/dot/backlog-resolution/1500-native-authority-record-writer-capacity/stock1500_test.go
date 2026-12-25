package main

import (
	"encoding/binary"
	"hash/crc32"
)

func (r *authRecord) stockMarshal1500() ([]byte, error) {
	if r.Size < 1 || len(r.Sketch) > 16 || len(r.Bases) > xdMaxBases || len(r.Pieces) > authMaxPieces || r.Depth > authHardDepth {
		return nil, errAuthLimit
	}
	b := append([]byte(authMagic), authRecVersion, r.Form, r.Depth)
	b = append(b, r.SHA[:]...)
	b = binary.AppendUvarint(b, uint64(r.Size))
	b = binary.AppendUvarint(b, r.Gen)
	b = append(b, byte(len(r.Sketch)))
	for _, f := range r.Sketch {
		b = binary.LittleEndian.AppendUint64(b, f)
	}
	b = append(b, byte(len(r.Bases)))
	for _, x := range r.Bases {
		b = append(b, x.SHA[:]...)
		b = binary.AppendUvarint(b, uint64(x.Size))
	}
	b = binary.AppendUvarint(b, uint64(len(r.Pieces)))
	for _, p := range r.Pieces {
		b = append(b, p.SHA[:]...)
		b = binary.AppendUvarint(b, uint64(p.Len))
	}
	if r.Form == authFormRep {
		if r.Root == nil {
			return nil, errAuthCorrupt
		}
		rb, err := r.Root.marshal()
		if err != nil {
			return nil, err
		}
		b = binary.AppendUvarint(b, uint64(len(rb)))
		b = append(b, rb...)
	}
	return binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, castagnoliTable)), nil
}
