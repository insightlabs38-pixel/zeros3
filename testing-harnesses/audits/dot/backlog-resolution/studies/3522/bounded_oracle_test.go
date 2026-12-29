package main
import("encoding/binary")
func backlogLZRCWindow3522(win []byte, start int, src []byte, m *lzrcModel, dict int) error {
	if len(src) < 4 {
		return errLZRC
	}
	in, ip := src, 4
	rng, code := uint32(0xFFFFFFFF), binary.BigEndian.Uint32(src)
	if code == 0xFFFFFFFF {
		return errLZRC
	}
	var bit bool
	p := &m.p
	state, reps := m.state, m.reps
	pos, end := start, len(win)
	for pos < end {
		ps := uint32(pos) & (lzrcPosStates - 1)
		if rng < rcTop {
			rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
		}
		if rng, code, bit = rcBit(rng, code, &p.isMatch[state<<lzrcPosBits+ps]); !bit {
			var prev uint32
			if pos > 0 {
				prev = uint32(win[pos-1])
			}
			probs := (*[0x300]uint16)(p.lit[0x300*(prev>>(8-lzrcLitBits)):])
			var sym uint32
			if state >= 7 {
 if int(reps[0])>pos||int(reps[0])>dict{return errLZRC}
				rng, code, ip, sym = rcMatchedLit(probs, uint32(win[pos-int(reps[0])]), rng, code, in, ip)
			} else {
				rng, code, ip, sym = rcLit(probs, 1, uint32(probs[1]), rng, code, in, ip)
			}
			win[pos] = byte(sym)
			pos++
			state = lzrcLitState(state)
			continue
		}
		if rng < rcTop {
			rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
		}
		var lp *lzrcLenProbs
		rep := 0 // repeat distance used, -1 for a new match
		if rng, code, bit = rcBit(rng, code, &p.isRep[state]); !bit {
			lp, rep = &p.mlen, -1
		} else {
			lp = &p.rlen
			if rng < rcTop {
				rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
			}
			if rng, code, bit = rcBit(rng, code, &p.isRepG0[state]); !bit {
				if rng < rcTop {
					rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
				}
				if rng, code, bit = rcBit(rng, code, &p.isRep0Long[state<<lzrcPosBits+ps]); !bit {
					if int(reps[0]) > pos || int(reps[0]) > dict {
						return errLZRC
					}
					win[pos] = win[pos-int(reps[0])]
					pos++
					state = lzrcShortState(state)
					continue
				}
			} else {
				if rng < rcTop {
					rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
				}
				if rng, code, bit = rcBit(rng, code, &p.isRepG1[state]); !bit {
					rep = 1
				} else {
					if rng < rcTop {
						rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
					}
					rep = 2
					if rng, code, bit = rcBit(rng, code, &p.isRepG2[state]); bit {
						rep = 3
					}
				}
			}
		}
		// length: choice bits, then a 3-bit low or mid tree or the 8-bit high tree
		var t []uint16
		var nb, n uint32
		if rng < rcTop {
			rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
		}
		if rng, code, bit = rcBit(rng, code, &lp.choice); !bit {
			t, nb = lp.low[ps][:], 3
		} else {
			if rng < rcTop {
				rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
			}
			if rng, code, bit = rcBit(rng, code, &lp.choice2); !bit {
				t, nb, n = lp.mid[ps][:], 3, 8
			} else {
				t, nb, n = lp.high[:], 8, 16
			}
		}
		var v uint32
		rng, code, ip, v = rcTreeDec(t, nb, rng, code, in, ip)
		n += v + lzrcMinMatch
		if rep < 0 {
			ls := min(n-lzrcMinMatch, lzrcLenStates-1)
			var slot uint32
			rng, code, ip, slot = rcTreeDec(p.slot[ls][:], 6, rng, code, in, ip)
			dist := slot
			if slot >= 4 {
				fb := slot>>1 - 1
				dist = (2 | slot&1) << fb
				var r []uint16
				if slot < lzrcEndPosModel {
					r = p.special[dist-slot:]
				} else {
					// direct bits, then the 4-bit aligned tail
					var x uint32
					for range fb - lzrcAlignBits {
						if rng < rcTop {
							rng, code, ip = rng<<8, code<<8|rcIn(in, ip), ip+1
						}
						rng >>= 1
						code -= rng
						mask := uint32(int32(code) >> 31) // all ones when the bit is 0
						code += rng & mask
						x = x<<1 + 1 + mask
					}
					dist += x << lzrcAlignBits
					r, fb = p.align[:], lzrcAlignBits
				}
				var x uint32
				rng, code, ip, x = rcReverseDec(r, fb, rng, code, in, ip)
				dist += x
			}
			if dist >= 1<<31 {
				return errLZRC
			}
			reps = [4]uint32{dist + 1, reps[0], reps[1], reps[2]}
			state = lzrcMatchState(state)
		} else {
			if rep > 0 {
				r := reps[rep]
				if rep == 3 {
					reps[3] = reps[2]
				}
				if rep >= 2 {
					reps[2] = reps[1]
				}
				reps[1], reps[0] = reps[0], r
			}
			state = lzrcRepState(state)
		}
		dist := int(reps[0])
		if dist > pos || dist > dict || int(n) > end-pos {
			return errLZRC
		}
		switch {
		case dist >= 8 && n <= 16 && end-pos >= 16:
			// Two word copies (DF76): bytes past the match are rewritten by
			// the symbols that follow, and dist >= 8 keeps each word's source
			// ahead of what it writes.
			binary.LittleEndian.PutUint64(win[pos:], binary.LittleEndian.Uint64(win[pos-dist:]))
			binary.LittleEndian.PutUint64(win[pos+8:], binary.LittleEndian.Uint64(win[pos-dist+8:]))
		case dist >= int(n):
			copy(win[pos:pos+int(n)], win[pos-dist:])
		default:
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}
		pos += int(n)
	}
	if rng < rcTop {
		ip++
	}
	if ip != len(in) {
		return errLZRC
	}
	m.state, m.reps = state, reps
	return nil
}

