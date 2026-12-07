package main

type lr178Geometry struct {
	directCalls, directBits, treeCalls, treeBits, reverseCalls, reverseBits, literals, short, matches, copyBytes int
}

var lr178Global lr178Geometry

func (d *rcDec) lr178Direct(n uint32) uint32 {
	lr178Global.directCalls++
	lr178Global.directBits += int(n)
	var v uint32
	for ; n > 0; n-- {
		d.rng >>= 1
		var b uint32
		if d.code >= d.rng {
			d.code -= d.rng
			b = 1
		}
		v = v<<1 | b
		if d.rng < rcTop {
			d.rng <<= 8
			d.code = d.code<<8 | d.next()
		}
	}
	return v
}

func (d *rcDec) lr178Tree(p []uint16, n uint32) uint32 {
	lr178Global.treeCalls++
	lr178Global.treeBits += int(n)
	m := uint32(1)
	for range n {
		m = m<<1 | d.bit(&p[m])
	}
	return m - 1<<n
}

func (d *rcDec) lr178Reverse(p []uint16, n uint32) uint32 {
	lr178Global.reverseCalls++
	lr178Global.reverseBits += int(n)
	m, v := uint32(1), uint32(0)
	for i := range n {
		b := d.bit(&p[m])
		m = m<<1 | b
		v |= b << i
	}
	return v
}

func (d *rcDec) lr178Length(l *lzrcLenProbs, ps uint32) uint32 {
	if d.bit(&l.choice) == 0 {
		return d.lr178Tree(l.low[ps][:], 3)
	}
	if d.bit(&l.choice2) == 0 {
		return 8 + d.lr178Tree(l.mid[ps][:], 3)
	}
	return 16 + d.lr178Tree(l.high[:], 8)
}

func lr178Decode(win []byte, start int, src []byte, m *lzrcModel) error {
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
			lr178Global.literals++
			win[pos] = byte(sym)
			pos++
			state = lzrcLitState(state)
			continue
		}
		var n uint32
		if d.bit(&p.isRep[state]) == 0 {
			n = d.lr178Length(&p.mlen, ps) + lzrcMinMatch
			ls := min(n-lzrcMinMatch, lzrcLenStates-1)
			slot := d.lr178Tree(p.slot[ls][:], 6)
			dist := slot
			if slot >= 4 {
				fb := slot>>1 - 1
				dist = (2 | slot&1) << fb
				if slot < lzrcEndPosModel {
					dist += d.lr178Reverse(p.special[dist-slot:], fb)
				} else {
					dist += d.lr178Direct(fb-lzrcAlignBits) << lzrcAlignBits
					dist += d.lr178Reverse(p.align[:], lzrcAlignBits)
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
					lr178Global.short++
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
			n = d.lr178Length(&p.rlen, ps) + lzrcMinMatch
			state = lzrcRepState(state)
		}
		dist := int(reps[0])
		if dist > pos || int(n) > end-pos {
			return errLZRC
		}
		lr178Global.matches++
		lr178Global.copyBytes += int(n)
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
