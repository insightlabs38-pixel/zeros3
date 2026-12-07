package main

func (d *rcDec) ma317DirectStock(n uint32) uint32 {
	// Hold the range and refill state in locals across the distance bits.
	rng, code, in, pos := d.rng, d.code, d.in, d.pos
	var v uint32
	for ; n > 0; n-- {
		rng >>= 1
		var one uint32
		if code >= rng {
			code -= rng
			one = 1
		}
		v = v<<1 | one
		if rng < rcTop {
			rng <<= 8
			var next uint32
			if pos < len(in) {
				next = uint32(in[pos])
			}
			pos++
			code = code<<8 | next
		}
	}
	d.rng, d.code, d.pos = rng, code, pos
	return v
}

func (d *rcDec) ma317DirectLocal(n uint32) uint32 {
	rng, code, in, pos := d.rng, d.code, d.in, d.pos
	var v uint32
	for ; n > 0; n-- {
		rng >>= 1
		var one uint32
		if code >= rng {
			code -= rng
			one = 1
		}
		v = v<<1 | one
		if rng < rcTop {
			rng <<= 8
			var next uint32
			if pos < len(in) {
				next = uint32(in[pos])
			}
			pos++
			code = code<<8 | next
		}
	}
	d.rng, d.code, d.pos = rng, code, pos
	return v
}

var ma317Calls, ma317Bits int

func (d *rcDec) ma317DirectCount(n uint32) uint32 {
	ma317Calls++
	ma317Bits += int(n)
	return d.ma317DirectStock(n)
}

func ma317DecodeStock(win []byte, start int, src []byte, m *lzrcModel) error {
	var d rcDec
	if !d.init(src) {
		return errLZRC
	}
	p := &m.p
	state, reps := m.state, m.reps
	pos, end := start, len(win)
	for pos < end {
		ps := uint32(pos) & (lzrcPosStates - 1)
		if d.bit(&p.isMatch[state<<lzrcPosBits+ps]) == 0 {
			var prev uint32
			if pos > 0 {
				prev = uint32(win[pos-1])
			}
			probs := p.lit[0x300*(prev>>(8-lzrcLitBits)):][:0x300]
			sym := uint32(1)
			// The literal's eight bits are the hot loop: the range coder runs in locals.
			rng, code, in, ip := d.rng, d.code, d.in, d.pos
			if state >= 7 {
				mb := uint32(win[pos-int(reps[0])])
				offs := uint32(0x100)
				for sym < 0x100 {
					mb <<= 1
					bit := offs
					offs &= mb
					pr := &probs[offs+bit+sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63)
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					offs ^= bit & zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			} else {
				for sym < 0x100 {
					// Branch-free: a literal's bits are close to unpredictable.
					pr := &probs[sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63) // all ones when the bit is 0
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			}
			d.rng, d.code, d.pos = rng, code, ip
			win[pos] = byte(sym)
			pos++
			state = lzrcLitState(state)
			continue
		}
		var n uint32
		if d.bit(&p.isRep[state]) == 0 {
			n = d.length(&p.mlen, ps) + lzrcMinMatch
			ls := min(n-lzrcMinMatch, lzrcLenStates-1)
			slot := d.tree(p.slot[ls][:], 6)
			dist := slot
			if slot >= 4 {
				fb := slot>>1 - 1
				dist = (2 | slot&1) << fb
				if slot < lzrcEndPosModel {
					dist += d.reverse(p.special[dist-slot:], fb)
				} else {
					dist += d.ma317DirectStock(fb-lzrcAlignBits) << lzrcAlignBits
					dist += d.reverse(p.align[:], lzrcAlignBits)
				}
			}
			if dist >= 1<<31 {
				return errLZRC
			}
			reps = [4]uint32{dist + 1, reps[0], reps[1], reps[2]}
			state = lzrcMatchState(state)
		} else {
			if d.bit(&p.isRepG0[state]) == 0 {
				if d.bit(&p.isRep0Long[state<<lzrcPosBits+ps]) == 0 {
					if int(reps[0]) > pos {
						return errLZRC
					}
					win[pos] = win[pos-int(reps[0])]
					pos++
					state = lzrcShortState(state)
					continue
				}
			} else {
				var r uint32
				if d.bit(&p.isRepG1[state]) == 0 {
					r = reps[1]
				} else {
					if d.bit(&p.isRepG2[state]) == 0 {
						r = reps[2]
					} else {
						r, reps[3] = reps[3], reps[2]
					}
					reps[2] = reps[1]
				}
				reps[1], reps[0] = reps[0], r
			}
			n = d.length(&p.rlen, ps) + lzrcMinMatch
			state = lzrcRepState(state)
		}
		dist := int(reps[0])
		if dist > pos || int(n) > end-pos {
			return errLZRC
		}
		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)
	}
	if d.pos != len(d.in) {
		return errLZRC
	}
	m.state, m.reps = state, reps
	return nil
}

func ma317DecodeCount(win []byte, start int, src []byte, m *lzrcModel) error {
	var d rcDec
	if !d.init(src) {
		return errLZRC
	}
	p := &m.p
	state, reps := m.state, m.reps
	pos, end := start, len(win)
	for pos < end {
		ps := uint32(pos) & (lzrcPosStates - 1)
		if d.bit(&p.isMatch[state<<lzrcPosBits+ps]) == 0 {
			var prev uint32
			if pos > 0 {
				prev = uint32(win[pos-1])
			}
			probs := p.lit[0x300*(prev>>(8-lzrcLitBits)):][:0x300]
			sym := uint32(1)
			// The literal's eight bits are the hot loop: the range coder runs in locals.
			rng, code, in, ip := d.rng, d.code, d.in, d.pos
			if state >= 7 {
				mb := uint32(win[pos-int(reps[0])])
				offs := uint32(0x100)
				for sym < 0x100 {
					mb <<= 1
					bit := offs
					offs &= mb
					pr := &probs[offs+bit+sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63)
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					offs ^= bit & zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			} else {
				for sym < 0x100 {
					// Branch-free: a literal's bits are close to unpredictable.
					pr := &probs[sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63) // all ones when the bit is 0
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			}
			d.rng, d.code, d.pos = rng, code, ip
			win[pos] = byte(sym)
			pos++
			state = lzrcLitState(state)
			continue
		}
		var n uint32
		if d.bit(&p.isRep[state]) == 0 {
			n = d.length(&p.mlen, ps) + lzrcMinMatch
			ls := min(n-lzrcMinMatch, lzrcLenStates-1)
			slot := d.tree(p.slot[ls][:], 6)
			dist := slot
			if slot >= 4 {
				fb := slot>>1 - 1
				dist = (2 | slot&1) << fb
				if slot < lzrcEndPosModel {
					dist += d.reverse(p.special[dist-slot:], fb)
				} else {
					dist += d.ma317DirectCount(fb-lzrcAlignBits) << lzrcAlignBits
					dist += d.reverse(p.align[:], lzrcAlignBits)
				}
			}
			if dist >= 1<<31 {
				return errLZRC
			}
			reps = [4]uint32{dist + 1, reps[0], reps[1], reps[2]}
			state = lzrcMatchState(state)
		} else {
			if d.bit(&p.isRepG0[state]) == 0 {
				if d.bit(&p.isRep0Long[state<<lzrcPosBits+ps]) == 0 {
					if int(reps[0]) > pos {
						return errLZRC
					}
					win[pos] = win[pos-int(reps[0])]
					pos++
					state = lzrcShortState(state)
					continue
				}
			} else {
				var r uint32
				if d.bit(&p.isRepG1[state]) == 0 {
					r = reps[1]
				} else {
					if d.bit(&p.isRepG2[state]) == 0 {
						r = reps[2]
					} else {
						r, reps[3] = reps[3], reps[2]
					}
					reps[2] = reps[1]
				}
				reps[1], reps[0] = reps[0], r
			}
			n = d.length(&p.rlen, ps) + lzrcMinMatch
			state = lzrcRepState(state)
		}
		dist := int(reps[0])
		if dist > pos || int(n) > end-pos {
			return errLZRC
		}
		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)
	}
	if d.pos != len(d.in) {
		return errLZRC
	}
	m.state, m.reps = state, reps
	return nil
}

func ma317DecodeLocal(win []byte, start int, src []byte, m *lzrcModel) error {
	var d rcDec
	if !d.init(src) {
		return errLZRC
	}
	p := &m.p
	state, reps := m.state, m.reps
	pos, end := start, len(win)
	for pos < end {
		ps := uint32(pos) & (lzrcPosStates - 1)
		if d.bit(&p.isMatch[state<<lzrcPosBits+ps]) == 0 {
			var prev uint32
			if pos > 0 {
				prev = uint32(win[pos-1])
			}
			probs := p.lit[0x300*(prev>>(8-lzrcLitBits)):][:0x300]
			sym := uint32(1)
			// The literal's eight bits are the hot loop: the range coder runs in locals.
			rng, code, in, ip := d.rng, d.code, d.in, d.pos
			if state >= 7 {
				mb := uint32(win[pos-int(reps[0])])
				offs := uint32(0x100)
				for sym < 0x100 {
					mb <<= 1
					bit := offs
					offs &= mb
					pr := &probs[offs+bit+sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63)
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					offs ^= bit & zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			} else {
				for sym < 0x100 {
					// Branch-free: a literal's bits are close to unpredictable.
					pr := &probs[sym]
					pv := uint32(*pr)
					bound := (rng >> rcProbBits) * pv
					zero := uint32((int64(code) - int64(bound)) >> 63) // all ones when the bit is 0
					rng = bound&zero | (rng-bound)&^zero
					code -= bound &^ zero
					*pr = uint16(pv + ((1<<rcProbBits-pv)>>rcMoveBits)&zero - (pv>>rcMoveBits)&^zero)
					sym = sym<<1 | 1&^zero
					if rng < rcTop {
						var c uint32
						if ip < len(in) {
							c = uint32(in[ip])
						}
						ip++
						rng, code = rng<<8, code<<8|c
					}
				}
			}
			d.rng, d.code, d.pos = rng, code, ip
			win[pos] = byte(sym)
			pos++
			state = lzrcLitState(state)
			continue
		}
		var n uint32
		if d.bit(&p.isRep[state]) == 0 {
			n = d.length(&p.mlen, ps) + lzrcMinMatch
			ls := min(n-lzrcMinMatch, lzrcLenStates-1)
			slot := d.tree(p.slot[ls][:], 6)
			dist := slot
			if slot >= 4 {
				fb := slot>>1 - 1
				dist = (2 | slot&1) << fb
				if slot < lzrcEndPosModel {
					dist += d.reverse(p.special[dist-slot:], fb)
				} else {
					dist += d.ma317DirectLocal(fb-lzrcAlignBits) << lzrcAlignBits
					dist += d.reverse(p.align[:], lzrcAlignBits)
				}
			}
			if dist >= 1<<31 {
				return errLZRC
			}
			reps = [4]uint32{dist + 1, reps[0], reps[1], reps[2]}
			state = lzrcMatchState(state)
		} else {
			if d.bit(&p.isRepG0[state]) == 0 {
				if d.bit(&p.isRep0Long[state<<lzrcPosBits+ps]) == 0 {
					if int(reps[0]) > pos {
						return errLZRC
					}
					win[pos] = win[pos-int(reps[0])]
					pos++
					state = lzrcShortState(state)
					continue
				}
			} else {
				var r uint32
				if d.bit(&p.isRepG1[state]) == 0 {
					r = reps[1]
				} else {
					if d.bit(&p.isRepG2[state]) == 0 {
						r = reps[2]
					} else {
						r, reps[3] = reps[3], reps[2]
					}
					reps[2] = reps[1]
				}
				reps[1], reps[0] = reps[0], r
			}
			n = d.length(&p.rlen, ps) + lzrcMinMatch
			state = lzrcRepState(state)
		}
		dist := int(reps[0])
		if dist > pos || int(n) > end-pos {
			return errLZRC
		}
		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)
	}
	if d.pos != len(d.in) {
		return errLZRC
	}
	m.state, m.reps = state, reps
	return nil
}
