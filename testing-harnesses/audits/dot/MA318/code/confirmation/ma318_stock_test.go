package main

func (e *lzrcEncoder) ma318PricesStock() {
	lenPriceTable(&e.lenPrices, &e.p.mlen)
	lenPriceTable(&e.repLenPrices, &e.p.rlen)
	for ls := range lzrcLenStates {
		for slot := uint32(0); slot < 64; slot++ {
			s := rcTreePrice(e.p.slot[ls][:], 6, slot)
			if slot >= lzrcEndPosModel {
				s += (slot>>1 - 1 - lzrcAlignBits) << 4
			}
			e.slotPrices[ls][slot] = s
		}
		for d := uint32(0); d < lzrcFullDist; d++ {
			slot := lzrcSlot(d)
			s := e.slotPrices[ls][slot]
			if slot >= 4 {
				fb := slot>>1 - 1
				base := (2 | slot&1) << fb
				s += rcReversePrice(e.p.special[base-slot:], fb, d-base)
			}
			e.distPrices[ls][d] = s
		}
	}
	for a := range uint32(1 << lzrcAlignBits) {
		e.alignPrices[a] = rcReversePrice(e.p.align[:], lzrcAlignBits, a)
	}
}

func (e *lzrcEncoder) ma318EncodeStock(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			e.ma318PricesStock()
			stale = 0
		}
		n := e.parse(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}

func (e *lzrcEncoder) ma318PricesNarrow() {
	lenPriceTable(&e.lenPrices, &e.p.mlen)
	lenPriceTable(&e.repLenPrices, &e.p.rlen)
	var nodes [128]uint32
	for ls := range lzrcLenStates {
		for i, s := range rcTreePrices(nodes[:], e.p.slot[ls][:], 6) {
			slot := uint32(i)
			if slot >= lzrcEndPosModel {
				s += (slot>>1 - 1 - lzrcAlignBits) << 4
			}
			e.slotPrices[ls][slot] = s
		}
		for d := uint32(0); d < lzrcFullDist; d++ {
			slot := lzrcSlot(d)
			s := e.slotPrices[ls][slot]
			if slot >= 4 {
				fb := slot>>1 - 1
				base := (2 | slot&1) << fb
				s += rcReversePrice(e.p.special[base-slot:], fb, d-base)
			}
			e.distPrices[ls][d] = s
		}
	}
	for a := range uint32(1 << lzrcAlignBits) {
		e.alignPrices[a] = rcReversePrice(e.p.align[:], lzrcAlignBits, a)
	}
}

func (e *lzrcEncoder) ma318EncodeNarrow(dst, src []byte, limit int) ([]byte, bool) {
	e.restore(len(src))
	e.win = append(e.win[:e.dict], src...)
	e.win = append(e.win, 0, 0, 0, 0, 0, 0, 0, 0) // find reads up to 8 bytes past a short tail
	if cap(e.chain) < len(e.win) {
		c := make([]int32, len(e.win), 2*len(e.win))
		copy(c, e.chain[:e.dict])
		e.chain = c
	}
	e.chain = e.chain[:len(e.win)]
	e.reset()
	e.rc.reset(dst[len(dst):])
	start := len(dst)
	end := e.dict + len(src)
	if need := lzrcSegment + lzrcMaxMatch + 1; len(e.opts) < need {
		e.opts = make([]lzrcOpt, need)
	}
	stale := lzrcPriceEvery
	for pos := e.dict; pos < end; {
		if stale >= lzrcPriceEvery {
			e.ma318PricesNarrow()
			stale = 0
		}
		n := e.parse(pos, end)
		stale += n
		pos = e.emit(pos, n)
		if len(e.rc.out)+int(e.rc.cacheSize) > limit+1 {
			return dst, false
		}
	}
	out := e.rc.finish()
	if len(out) > limit {
		return dst, false
	}
	return append(dst[:start], out...), true
}
