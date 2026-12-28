package main

import (
	"encoding/binary"
	"math"
)

func rgFixedRead2800(r *rgPR) uint64 {
	if len(r.b) < 8 {
		r.bad = true
		r.b = nil
		return 0
	}
	v := binary.LittleEndian.Uint64(r.b)
	r.b = r.b[8:]
	return v
}
func (e *rgFeatEntry) fixed2800() []byte {
	var w rgPW
	w.u(uint64(len(e.sk)))
	for _, x := range e.sk {
		w.b = binary.LittleEndian.AppendUint64(w.b, x)
	}
	w.bool(e.region)
	w.u(uint64(e.lvl))
	w.u(uint64(len(e.feats)))
	var prev uint32
	for _, f := range e.feats {
		w.b = binary.LittleEndian.AppendUint64(w.b, f.h)
		w.i(int64(f.pos) - int64(prev))
		prev = f.pos
		w.u(uint64(f.lvl))
	}
	w.bool(e.hasSp)
	w.u(uint64(len(e.sparse)))
	for _, x := range e.sparse {
		w.b = binary.LittleEndian.AppendUint64(w.b, x)
	}
	w.u(uint64(len(e.prices)))
	for _, p := range e.prices {
		w.i(p)
	}
	return w.b
}

func decodeRGFeatFixed2800(b []byte) (*rgFeatEntry, bool) {
	r := rgPR{b: b}
	e := &rgFeatEntry{}
	e.sk = make([]uint64, r.n(8))
	for k := range e.sk {
		e.sk[k] = rgFixedRead2800(&r)
	}
	e.region = r.bool()
	lvl := r.u()
	e.lvl = uint8(lvl)
	e.feats = make([]rsFeat, r.n(10))
	var pos int64
	for k := range e.feats {
		h := rgFixedRead2800(&r)
		pos += r.i()
		l := r.u()
		if pos < 0 || pos > math.MaxUint32 || l > 255 {
			return nil, false
		}
		e.feats[k] = rsFeat{h: h, pos: uint32(pos), lvl: uint8(l)}
	}
	e.hasSp = r.bool()
	if n := r.n(8); n > 0 || e.hasSp {
		e.sparse = make([]uint64, n)
		for k := range e.sparse {
			e.sparse[k] = rgFixedRead2800(&r)
		}
	}
	e.prices = make([]int64, r.n(1))
	for k := range e.prices {
		e.prices[k] = r.i()
	}
	if !r.done() || lvl > 255 {
		return nil, false
	}
	if len(e.feats) == 0 {
		e.feats = nil
	}
	if len(e.sk) == 0 {
		e.sk = nil
	}
	return e, true
}
