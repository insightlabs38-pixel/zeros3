package main

import (
	"fmt"
	"sort"
)

func groupedCached764(r *protReader, qs []range756) ([][]byte, error) {
	out := make([][]byte, len(qs))
	var pieces []piece756
	for j, q := range qs {
		if q.off < 0 || q.n < 0 || q.off > r.g.size || int64(q.n) > r.g.size-q.off {
			return nil, fmt.Errorf("range geometry")
		}
		out[j] = make([]byte, q.n)
		for n := 0; n < q.n; {
			pos := q.off + int64(n)
			col, in := int(pos/r.g.colLen()), pos%r.g.colLen()
			row := int(in / r.g.slice)
			_, hi := r.g.span(col, row)
			take := min(q.n-n, int(hi-in))
			if take <= 0 {
				return nil, fmt.Errorf("record piece")
			}
			off := in % r.g.slice
			if b, ok := r.cache[[2]int{col, row}]; ok {
				// Same requested-slice lifetime as ordinary ReadAt; this is NOT
				// promoted to a helper source without native row verification.
				if off+int64(take) > int64(len(b)) {
					return nil, fmt.Errorf("cached bounds")
				}
				copy(out[j][n:n+take], b[off:off+int64(take)])
			} else {
				pieces = append(pieces, piece756{row, col, j, n, take, off})
			}
			n += take
		}
	}
	sort.Slice(pieces, func(i, j int) bool {
		if pieces[i].row != pieces[j].row {
			return pieces[i].row < pieces[j].row
		}
		return pieces[i].col < pieces[j].col
	})
	for a := 0; a < len(pieces); {
		b := a + 1
		for b < len(pieces) && pieces[b].row == pieces[a].row {
			b++
		}
		var need [protMaxData]int
		nn := 0
		for _, p := range pieces[a:b] {
			if nn == 0 || need[nn-1] != p.col {
				need[nn] = p.col
				nn++
			}
		}
		row := pieces[a].row
		got, e := r.row(row, need[:nn])
		if e != nil {
			return nil, e
		}
		for _, p := range pieces[a:b] {
			src := got[p.col]
			if p.in+int64(p.n) > int64(len(src)) {
				return nil, fmt.Errorf("native range coverage")
			}
			copy(out[p.req][p.dst:p.dst+p.n], src[p.in:p.in+int64(p.n)])
		}
		// Admit only requested outputs, identical native logical capacity. Group
		// order may differ from scalar admission but immutable decoded bytes do not.
		for _, col := range need[:nn] {
			if len(r.cache) >= protReadCache {
				clear(r.cache)
			}
			r.cache[[2]int{col, row}] = got[col]
		}
		a = b
	}
	return out, nil
}
func recordCached764(src *healSource, ids [][32]byte) ([][]byte, error) {
	src.mu.Lock()
	defer src.mu.Unlock()
	qs := make([]range756, len(ids))
	es := make([]packEntry, len(ids))
	for j, h := range ids {
		e, ok := src.entries[h]
		if !ok {
			return nil, fmt.Errorf("record unavailable")
		}
		es[j] = e
		rh := e.recHdr()
		qs[j] = range756{int64(e.off) - rh, int(rh) + int(e.stored)}
	}
	raw, e := groupedCached764(src.r, qs)
	if e != nil {
		return nil, e
	}
	out := make([][]byte, len(ids))
	for j, ent := range es {
		rh := ent.recHdr()
		b := raw[j]
		if !packRecordHeaderOK(b, ent) {
			return nil, errChunkCorrupt
		}
		out[j], e = decodePackPayloadD(ent.codec, b[rh:], ent.logical, ids[j], nil, src.dict.at(ent.codec, ent.off), false)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
