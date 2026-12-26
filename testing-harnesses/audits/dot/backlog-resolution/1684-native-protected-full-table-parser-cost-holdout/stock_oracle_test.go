package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"path/filepath"
)

func decodeProtTableStock1677(b []byte, ents []protMetaEnt) ([]protMetaEnt, error) {
	if len(b) < len(protTableMagic) || string(b[:4]) != protTableMagic {
		return nil, errProtTable
	}
	b = b[4:]
	bad := false
	num := func(limit uint64) uint64 {
		v, n := binary.Uvarint(b)
		if n <= 0 || v > limit {
			bad = true
			return 0
		}
		b = b[n:]
		return v
	}
	signed := func() int64 {
		v, n := binary.Varint(b)
		if n <= 0 {
			bad = true
			return 0
		}
		b = b[n:]
		return v
	}
	prev := ""
	for len(b) > 0 {
		e := protMetaEnt{kind: b[0]}
		b = b[1:]
		shared := num(uint64(len(prev)))
		tail := num(uint64(len(b)))
		if bad || tail > uint64(len(b)) || e.kind > protEntPack {
			return nil, errProtTable
		}
		e.path = prev[:shared] + string(b[:tail])
		b = b[tail:]
		at := int64(num(math.MaxInt64))
		e.mode, e.size, e.mtime, e.ctime, e.ino = uint32(num(0o777)), int64(num(math.MaxInt64)), signed(), signed(), num(math.MaxUint64)
		rows := num(protTableRows)
		if bad || !backupPathOK(e.path) || !filepath.IsLocal(e.path) || rows > 0 && e.kind != protEntFile ||
			e.kind == protEntPack && handoffPackID(e.path) == "" {
			return nil, errProtTable
		}
		end := at
		for range rows {
			r := protMetaRow{n: int64(num(math.MaxInt64)), pack: num(math.MaxUint64)}
			if bad || r.n < 1 || r.n > e.size-end || r.pack != 0 && (r.n > protMetaPiece || len(b) < sha256.Size) {
				return nil, errProtTable
			}
			if r.pack != 0 {
				r.sum, b = [32]byte(b[:32]), b[32:]
			}
			end += r.n
			e.rows = append(e.rows, r)
		}
		prev = e.path
		if at > 0 { // goes on from the entry before
			if len(ents) == 0 {
				return nil, errProtTable
			}
			p := &ents[len(ents)-1]
			if p.path != e.path || p.kind != protEntFile || p.size != e.size || p.covered() != at || rows == 0 {
				return nil, errProtTable
			}
			p.rows = append(p.rows, e.rows...)
			continue
		}
		if len(ents) > 0 && ents[len(ents)-1].path >= e.path {
			return nil, errProtTable
		}
		ents = append(ents, e)
	}
	return ents, nil
}
