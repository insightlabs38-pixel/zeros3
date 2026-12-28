package main

import (
	"math"
)

func (e *rgFeatEntry) legacy2803() []byte {
	var w rgPW
	w.u(uint64(len(e.sk)))
	for _, x := range e.sk {
		w.u(x)
	}
	w.bool(e.region)
	w.u(uint64(e.lvl))
	w.u(uint64(len(e.feats)))
	var prev uint32
	for _, f := range e.feats {
		w.u(f.h)
		w.i(int64(f.pos) - int64(prev))
		prev = f.pos
		w.u(uint64(f.lvl))
	}
	w.bool(e.hasSp)
	w.u(uint64(len(e.sparse)))
	for _, x := range e.sparse {
		w.u(x)
	}
	w.u(uint64(len(e.prices)))
	for _, p := range e.prices {
		w.i(p)
	}
	return w.b
}

func decodeRGFeatLegacy2803(b []byte) (*rgFeatEntry, bool) {
	r := rgPR{b: b}
	e := &rgFeatEntry{}
	e.sk = make([]uint64, r.n(1))
	for k := range e.sk {
		e.sk[k] = r.u()
	}
	e.region = r.bool()
	lvl := r.u()
	e.lvl = uint8(lvl)
	e.feats = make([]rsFeat, r.n(3))
	var pos int64
	for k := range e.feats {
		h := r.u()
		pos += r.i()
		l := r.u()
		if pos < 0 || pos > math.MaxUint32 || l > 255 {
			return nil, false
		}
		e.feats[k] = rsFeat{h: h, pos: uint32(pos), lvl: uint8(l)}
	}
	e.hasSp = r.bool()
	if n := r.n(1); n > 0 || e.hasSp {
		e.sparse = make([]uint64, n)
		for k := range e.sparse {
			e.sparse[k] = r.u()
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
