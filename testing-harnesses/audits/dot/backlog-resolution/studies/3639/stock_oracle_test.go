package main

// Test-only lower bound, not an alternate semantic parser. It reads only
// the already authenticated serialized recipe head and column-node counts.
// A valid floor greater than max/4 guarantees the actual full derived
// parse cannot be admitted; all existing parser/verification still runs.
func parquetRetainedFloor3639(b []byte, members int) (int64, bool) {
	lim := repStructuredParquetLimits().norm()
	r := &repPQrrd{b: b}
	ver := r.byte()
	base, nest := repPQrecipeBase(ver), ver&repPQrecipeNest != 0
	if r.err != nil || base != repPQrecipeVersion && base != repPQrecipeVersionHard && base != repPQrecipeVersionStream {
		return 0, false
	}
	r.uv(1 << 62)
	ndig := r.uv(1 << 24)
	cols := r.uv(uint64(lim.MaxColumns))
	if r.err != nil || ndig != uint64(members) {
		return 0, false
	}
	var nodes uint64
	for i := uint64(0); i < cols && r.err == nil; i++ {
		r.byte()
		r.uv(1 << 20)
		fl := r.byte()
		if nest {
			r.byte()
		}
		for _, has := range []bool{fl&0x40 != 0, fl&0x80 != 0} {
			if !has {
				continue
			}
			n := r.uv(1 << 22)
			if n > uint64(len(b)-r.pos) {
				return 0, false
			}
			nodes += n
			for j := uint64(0); j < n && r.err == nil; j++ {
				m := r.uv(ndig)
				if m >= ndig {
					return 0, false
				}
				r.uv(1 << 60)
			}
		}
	}
	segs := r.uv(1 << 24)
	if r.err != nil || segs > uint64(len(b)) {
		return 0, false
	}
	return int64(len(b)) + 32*int64(ndig) + 128 + repPQcolRetained*int64(cols) + repPQsegRetained*int64(segs) + 2*repPQnodeRetained*int64(nodes), true
}
