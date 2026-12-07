package main

var ma319Refresh, ma319Normal, ma319Repeat, ma319Distance int

func (e *lzrcEncoder) ma319PricesStock() {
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

func (e *lzrcEncoder) ma319EmitStock(pos, n int) int {
	opts := e.opts
	// Reverse the back links into forward order in place (prev becomes next).
	next := int32(-1)
	for k := int32(n); k >= 0; {
		p := opts[k].prev
		if k == 0 {
			p = -1
		}
		opts[k].prev = next
		next, k = k, p
	}
	for k := int32(0); opts[k].prev >= 0; {
		t := opts[k].prev
		o := &opts[t]
		i := pos + int(k)
		ps := uint32(i) & (lzrcPosStates - 1)
		st := e.state
		p := &e.p
		if x := e.stats; x != nil {
			e.account(x, o, i, st, ps)
		}
		switch {
		case o.op == lzrcOpLit:
			e.rc.bit(&p.isMatch[st<<lzrcPosBits+ps], 0)
			var prev, mb byte
			if i > 0 {
				prev = e.win[i-1]
			}
			if int(e.reps[0]) <= i {
				mb = e.win[i-int(e.reps[0])]
			}
			e.encodeLit(st, prev, e.win[i], mb)
			e.state = lzrcLitState(st)
		case o.op == lzrcOpShort:
			e.rc.bit(&p.isMatch[st<<lzrcPosBits+ps], 1)
			e.rc.bit(&p.isRep[st], 1)
			e.rc.bit(&p.isRepG0[st], 0)
			e.rc.bit(&p.isRep0Long[st<<lzrcPosBits+ps], 0)
			e.state = lzrcShortState(st)
		case o.op == lzrcOpMatch:
			e.rc.bit(&p.isMatch[st<<lzrcPosBits+ps], 1)
			e.rc.bit(&p.isRep[st], 0)
			e.rc.length(&p.mlen, o.len-lzrcMinMatch, ps)
			d := o.dist - 1
			slot := lzrcSlot(d)
			e.rc.tree(p.slot[min(o.len-lzrcMinMatch, lzrcLenStates-1)][:], 6, slot)
			if slot >= 4 {
				fb := slot>>1 - 1
				base := (2 | slot&1) << fb
				if slot < lzrcEndPosModel {
					e.rc.reverse(p.special[base-slot:], fb, d-base)
				} else {
					e.rc.direct((d-base)>>lzrcAlignBits, fb-lzrcAlignBits)
					e.rc.reverse(p.align[:], lzrcAlignBits, d&(1<<lzrcAlignBits-1))
				}
			}
			e.reps = [4]uint32{o.dist, e.reps[0], e.reps[1], e.reps[2]}
			e.state = lzrcMatchState(st)
		default:
			r := o.op - lzrcOpRep
			e.rc.bit(&p.isMatch[st<<lzrcPosBits+ps], 1)
			e.rc.bit(&p.isRep[st], 1)
			if r == 0 {
				e.rc.bit(&p.isRepG0[st], 0)
				e.rc.bit(&p.isRep0Long[st<<lzrcPosBits+ps], 1)
			} else {
				e.rc.bit(&p.isRepG0[st], 1)
				if r == 1 {
					e.rc.bit(&p.isRepG1[st], 0)
				} else {
					e.rc.bit(&p.isRepG1[st], 1)
					e.rc.bit(&p.isRepG2[st], r-2)
				}
				v := e.reps[r]
				copy(e.reps[1:r+1], e.reps[:r])
				e.reps[0] = v
			}
			e.rc.length(&p.rlen, o.len-lzrcMinMatch, ps)
			e.state = lzrcRepState(st)
		}
		k = t
	}
	return pos + n
}

func (e *lzrcEncoder) ma319EncodeStock(dst, src []byte, limit int) ([]byte, bool) {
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
			e.ma319PricesStock()
			stale = 0
		}
		n := e.parse(pos, end)
		stale += n
		pos = e.ma319EmitStock(pos, n)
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

func (e *lzrcEncoder) ma319EncodeWitness(dst, src []byte, limit int) ([]byte, bool) {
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
			ma319Refresh++
			d := e.priceDirty319
			if d&lzrcNormalPrice319 != 0 {
				ma319Normal++
			}
			if d&lzrcRepPrice319 != 0 {
				ma319Repeat++
			}
			if d&lzrcDistPrice319 != 0 {
				ma319Distance++
			}
			e.updatePrices()
			m, r, s, k, a := e.lenPrices, e.repLenPrices, e.slotPrices, e.distPrices, e.alignPrices
			e.ma319PricesStock()
			if e.lenPrices != m || e.repLenPrices != r || e.slotPrices != s || e.distPrices != k || e.alignPrices != a {
				panic("dirty-price refresh diverged from a complete refresh")
			}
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
