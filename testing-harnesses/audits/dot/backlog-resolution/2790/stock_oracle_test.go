package main

import (
	"encoding/binary"
	"os"
)

func agReadSealSized2790(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {
	if size < agHeaderLen+agFrameOver+agTrailerLen {
		return nil, 0, false
	}
	var tr [agTrailerLen]byte
	if _, err := f.ReadAt(tr[:], size-agTrailerLen); err != nil || string(tr[8:]) != agTrailMagic {
		return nil, 0, false
	}
	so := int64(binary.LittleEndian.Uint64(tr[:]))
	if so < agHeaderLen || so > size-agTrailerLen-agFrameOver {
		return nil, 0, false
	}
	buf := make([]byte, size-agTrailerLen-so)
	if _, err := f.ReadAt(buf, so); err != nil {
		return nil, 0, false
	}
	kind, p, n, fok := agParse(buf)
	if !fok || kind != agSealFrame || n != int64(len(buf)) {
		return nil, 0, false
	}
	cnt, k := binary.Uvarint(p)
	if k <= 0 || cnt > uint64(len(p))/34 {
		return nil, 0, false
	}
	p = p[k:]
	// This is a bounded capacity hint, not a new format limit. The existing
	// checked count bounds it by the actual verified seal payload length.
	if cnt > 0 {
		ents = make([]agEnt, 0, int(cnt))
	}
	prev := int64(agHeaderLen)
	for i := uint64(0); i < cnt; i++ {
		if len(p) < 33 {
			return nil, 0, false
		}
		e := agEnt{loc: agLoc{seq: seq, kind: p[0]}}
		copy(e.sha[:], p[1:33])
		p = p[33:]
		off, k1 := binary.Uvarint(p)
		if k1 <= 0 {
			return nil, 0, false
		}
		ln, k2 := binary.Uvarint(p[k1:])
		if k2 <= 0 || (e.loc.kind != agRecordFrame && e.loc.kind != agTombFrame) {
			return nil, 0, false
		}
		p = p[k1+k2:]
		e.loc.off, e.loc.n = int64(off), int64(ln)
		if e.loc.off < prev || e.loc.n < agFrameOver || e.loc.off+e.loc.n > so {
			return nil, 0, false
		}
		prev = e.loc.off + e.loc.n
		ents = append(ents, e)
	}
	return ents, so + n + agTrailerLen, len(p) == 0
}
