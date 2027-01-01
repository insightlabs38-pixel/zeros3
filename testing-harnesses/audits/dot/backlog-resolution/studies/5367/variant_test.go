package main

import (
	"encoding/binary"
	"math"
)

func vecEncode5367(t TypedType, keys []string, vals [][]byte) []byte {
	code, size := byte(vecU8), 12
	for i, v := range vals {
		_, elems, _ := t.vecParts(v)
		code = max(code, t.vecLeast(elems, code))
		size += len(keys[i]) + 8 + len(v)
	}
	if t.Kind == TypedVector && vecWidth(code) < t.elemSize() {
		size -= len(vals) * int(t.Dim) * (t.elemSize() - vecWidth(code))
	}
	b := append(make([]byte, 0, size), vecMagic...)
	b = binary.LittleEndian.AppendUint32(append(b, code, 0, 0, 0), uint32(len(keys)))
	prev := ""
	for _, k := range keys {
		s := 0
		for s < min(len(k), len(prev)) && k[s] == prev[s] {
			s++
		}
		b = append(binary.AppendUvarint(binary.AppendUvarint(b, uint64(s)), uint64(len(k)-s)), k[s:]...)
		prev = k
	}
	if t.Kind == TypedSparse {
		for _, v := range vals {
			_, _, n := t.vecParts(v)
			b = binary.AppendUvarint(b, uint64(n))
		}
		for _, v := range vals {
			idx, _, n := t.vecParts(v)
			next := uint32(0)
			for j := range n {
				x := binary.LittleEndian.Uint32(idx[4*j:])
				b, next = binary.AppendUvarint(b, uint64(x-next)), x+1
			}
		}
	}
	for _, v := range vals {
		_, elems, n := t.vecParts(v)
		switch {
		case code == vecF64 || code == vecF32 && t.Elem == TypedFloat32:
			b = append(b, elems...)
		case code == vecF32:
			for j := range n {
				b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(t.vecElem(elems, j))))
			}
		case t.Elem == TypedFloat32:
			for ; len(elems) >= 4; elems = elems[4:] {
				b = append(b, byte(int32(math.Float32frombits(binary.LittleEndian.Uint32(elems)))))
			}
		default:
			for j := range n {
				b = append(b, byte(t.vecElem(elems, j)))
			}
		}
	}
	return b
}
