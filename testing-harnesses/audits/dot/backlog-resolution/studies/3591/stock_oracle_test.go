package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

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
				if int(reps[0]) > pos || int(reps[0]) > dict {
					return errLZRC
				}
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

func backlogLZMA2Default3522(b []byte, want, dict int) ([]byte, error) {
	out := make([]byte, want)
	pos, base := 0, 0
	var m lzrcModel
	needDict, needProps, needState := true, true, true
	for len(b) > 0 {
		ctl := b[0]
		b = b[1:]
		if ctl == 0 {
			if len(b) != 0 || pos != want {
				return nil, fmt.Errorf("LZMA2 logical extent")
			}
			return out, nil
		}
		if ctl == 1 || ctl == 2 {
			if len(b) < 2 {
				return nil, fmt.Errorf("short raw chunk")
			}
			if ctl == 1 {
				base = pos
				needDict = false
				needProps = true
			} else if needDict {
				return nil, fmt.Errorf("missing dictionary reset")
			}
			n := int(binary.BigEndian.Uint16(b)) + 1
			b = b[2:]
			if n > len(b) || n > want-pos {
				return nil, fmt.Errorf("raw chunk extent")
			}
			copy(out[pos:pos+n], b[:n])
			pos += n
			b = b[n:]
			needState = true
			continue
		}
		if ctl < 128 || len(b) < 4 {
			return nil, fmt.Errorf("compressed control")
		}
		if ctl >= 224 {
			base = pos
			needDict = false
			needProps = true
			needState = true
		}
		if needDict {
			return nil, fmt.Errorf("missing dictionary reset")
		}
		n := (int(ctl&31)<<16 | int(binary.BigEndian.Uint16(b))) + 1
		cl := int(binary.BigEndian.Uint16(b[2:])) + 1
		b = b[4:]
		if ctl >= 192 {
			if len(b) == 0 || b[0] != 0x5d {
				return nil, fmt.Errorf("unsupported LZMA2 properties")
			}
			b = b[1:]
			needProps = false
			needState = true
		}
		if ctl >= 160 {
			m.reset()
			needState = false
		}
		if needProps || needState || cl < 5 || cl > len(b) || n > want-pos || b[0] != 0 {
			return nil, fmt.Errorf("compressed state or extent")
		}
		if e := backlogLZRCWindow3522(out[base:pos+n], pos-base, b[1:cl], &m, dict); e != nil {
			return nil, e
		}
		pos += n
		b = b[cl:]
	}
	return nil, fmt.Errorf("missing end control")
}

type LZMA2StreamReceipt3560 struct {
	Decoded           int64
	Chunks, WindowCap int
}

func backlogLZMA2Stream3560(r io.Reader, w io.Writer, want int64, dict int) (res LZMA2StreamReceipt3560, err error) {
	if want < 0 || dict < 4096 || dict > patchMaxDict {
		return res, fmt.Errorf("LZMA2 expected size or dictionary")
	}
	var win, coded []byte
	var m lzrcModel
	needDict, needProps, needState := true, true, true
	reserve := func(n int) {
		if len(win)+n <= cap(win) {
			return
		}
		drop := max(0, len(win)-dict) &^ 3
		if drop > 0 {
			copy(win, win[drop:])
			win = win[:len(win)-drop]
		}
		if len(win)+n <= cap(win) {
			return
		}
		need := len(win) + n
		capLimit := dict + 3 + (4 << 20)
		size := max(need, min(capLimit, 2*cap(win)))
		next := make([]byte, len(win), size)
		copy(next, win)
		win = next
	}
	read := func(p []byte) error { _, e := io.ReadFull(r, p); return e }
	for {
		var ctl [1]byte
		if e := read(ctl[:]); e != nil {
			return res, e
		}
		c := ctl[0]
		if c == 0 {
			if res.Decoded != want {
				return res, fmt.Errorf("LZMA2 decoded extent")
			}
			if n, e := io.ReadFull(r, ctl[:]); n != 0 || e != io.EOF {
				return res, fmt.Errorf("LZMA2 trailing payload")
			}
			return res, nil
		}
		var h [4]byte
		var n int
		if c == 1 || c == 2 {
			if c == 1 {
				win = win[:0]
				needDict = false
				needProps = true
			} else if needDict {
				return res, fmt.Errorf("LZMA2 missing dictionary reset")
			}
			if e := read(h[:2]); e != nil {
				return res, e
			}
			n = int(binary.BigEndian.Uint16(h[:2])) + 1
			if int64(n) > want-res.Decoded {
				return res, fmt.Errorf("LZMA2 raw extent")
			}
			reserve(n)
			start := len(win)
			win = win[:start+n]
			if e := read(win[start:]); e != nil {
				return res, e
			}
			needState = true
		} else {
			if c < 128 {
				return res, fmt.Errorf("LZMA2 compressed control")
			}
			if c >= 224 {
				win = win[:0]
				needDict = false
				needProps = true
				needState = true
			}
			if needDict {
				return res, fmt.Errorf("LZMA2 missing dictionary reset")
			}
			if e := read(h[:]); e != nil {
				return res, e
			}
			n = (int(c&31)<<16 | int(binary.BigEndian.Uint16(h[:2]))) + 1
			k := int(binary.BigEndian.Uint16(h[2:])) + 1
			if c >= 192 {
				if e := read(ctl[:]); e != nil {
					return res, e
				}
				if ctl[0] != 0x5d {
					return res, fmt.Errorf("LZMA2 unsupported properties")
				}
				needProps = false
				needState = true
			}
			if c >= 160 {
				m.reset()
				needState = false
			}
			if needProps || needState || k < 5 || int64(n) > want-res.Decoded {
				return res, fmt.Errorf("LZMA2 state or extent")
			}
			if cap(coded) < k {
				coded = make([]byte, k)
			} else {
				coded = coded[:k]
			}
			if e := read(coded); e != nil {
				return res, e
			}
			if coded[0] != 0 {
				return res, fmt.Errorf("LZMA2 range coder prefix")
			}
			reserve(n)
			start := len(win)
			win = win[:start+n]
			if e := backlogLZRCWindow3522(win, start, coded[1:], &m, dict); e != nil {
				return res, e
			}
		}
		if k, e := w.Write(win[len(win)-n:]); e != nil {
			return res, e
		} else if k != n {
			return res, io.ErrShortWrite
		}
		res.Decoded += int64(n)
		res.Chunks++
		res.WindowCap = max(res.WindowCap, cap(win))
	}
}

type backlogLZMA2Workspace3591 struct{ win, coded []byte }

func (scratch *backlogLZMA2Workspace3591) decode(r io.Reader, w io.Writer, want int64, dict int) (res LZMA2StreamReceipt3560, err error) {
	if want < 0 || dict < 4096 || dict > patchMaxDict {
		return res, fmt.Errorf("LZMA2 expected size or dictionary")
	}
	win, coded := scratch.win[:0], scratch.coded[:0]
	if cap(win) > dict+3+(4<<20) {
		win = nil
	}
	defer func() { scratch.win, scratch.coded = win[:0], coded[:0] }()
	var m lzrcModel
	needDict, needProps, needState := true, true, true
	reserve := func(n int) {
		if len(win)+n <= cap(win) {
			return
		}
		drop := max(0, len(win)-dict) &^ 3
		if drop > 0 {
			copy(win, win[drop:])
			win = win[:len(win)-drop]
		}
		if len(win)+n <= cap(win) {
			return
		}
		need := len(win) + n
		capLimit := dict + 3 + (4 << 20)
		size := max(need, min(capLimit, 2*cap(win)))
		next := make([]byte, len(win), size)
		copy(next, win)
		win = next
	}
	read := func(p []byte) error { _, e := io.ReadFull(r, p); return e }
	for {
		var ctl [1]byte
		if e := read(ctl[:]); e != nil {
			return res, e
		}
		c := ctl[0]
		if c == 0 {
			if res.Decoded != want {
				return res, fmt.Errorf("LZMA2 decoded extent")
			}
			if n, e := io.ReadFull(r, ctl[:]); n != 0 || e != io.EOF {
				return res, fmt.Errorf("LZMA2 trailing payload")
			}
			return res, nil
		}
		var h [4]byte
		var n int
		if c == 1 || c == 2 {
			if c == 1 {
				win = win[:0]
				needDict = false
				needProps = true
			} else if needDict {
				return res, fmt.Errorf("LZMA2 missing dictionary reset")
			}
			if e := read(h[:2]); e != nil {
				return res, e
			}
			n = int(binary.BigEndian.Uint16(h[:2])) + 1
			if int64(n) > want-res.Decoded {
				return res, fmt.Errorf("LZMA2 raw extent")
			}
			reserve(n)
			start := len(win)
			win = win[:start+n]
			if e := read(win[start:]); e != nil {
				return res, e
			}
			needState = true
		} else {
			if c < 128 {
				return res, fmt.Errorf("LZMA2 compressed control")
			}
			if c >= 224 {
				win = win[:0]
				needDict = false
				needProps = true
				needState = true
			}
			if needDict {
				return res, fmt.Errorf("LZMA2 missing dictionary reset")
			}
			if e := read(h[:]); e != nil {
				return res, e
			}
			n = (int(c&31)<<16 | int(binary.BigEndian.Uint16(h[:2]))) + 1
			k := int(binary.BigEndian.Uint16(h[2:])) + 1
			if c >= 192 {
				if e := read(ctl[:]); e != nil {
					return res, e
				}
				if ctl[0] != 0x5d {
					return res, fmt.Errorf("LZMA2 unsupported properties")
				}
				needProps = false
				needState = true
			}
			if c >= 160 {
				m.reset()
				needState = false
			}
			if needProps || needState || k < 5 || int64(n) > want-res.Decoded {
				return res, fmt.Errorf("LZMA2 state or extent")
			}
			if cap(coded) < k {
				coded = make([]byte, k)
			} else {
				coded = coded[:k]
			}
			if e := read(coded); e != nil {
				return res, e
			}
			if coded[0] != 0 {
				return res, fmt.Errorf("LZMA2 range coder prefix")
			}
			reserve(n)
			start := len(win)
			win = win[:start+n]
			if e := backlogLZRCWindow3522(win, start, coded[1:], &m, dict); e != nil {
				return res, e
			}
		}
		if k, e := w.Write(win[len(win)-n:]); e != nil {
			return res, e
		} else if k != n {
			return res, io.ErrShortWrite
		}
		res.Decoded += int64(n)
		res.Chunks++
		res.WindowCap = max(res.WindowCap, cap(win))
	}
}
func (scratch *backlogLZMA2Workspace3591) decodeAdaptive3596(r io.Reader, w io.Writer, want int64, dict int) (res LZMA2StreamReceipt3560, err error) {
	if want < 0 || dict < 4096 || dict > patchMaxDict {
		return res, fmt.Errorf("LZMA2 expected size or dictionary")
	}
	win, coded := scratch.win[:0], scratch.coded[:0]
	if cap(win) > dict+3+(4<<20) {
		win = nil
	}
	defer func() { scratch.win, scratch.coded = win[:0], coded[:0] }()
	var m lzrcModel
	needDict, needProps, needState := true, true, true
	reserve := func(n int) {
		if len(win)+n <= cap(win) {
			return
		}
		drop := max(0, len(win)-dict) &^ 3
		if drop > 0 {
			copy(win, win[drop:])
			win = win[:len(win)-drop]
		}
		if len(win)+n <= cap(win) {
			return
		}
		need := len(win) + n
		capLimit := dict + 3 + (4 << 20)
		size := max(need, min(capLimit, 2*cap(win)))
		// A bounded, explicitly declared extent can avoid repeated growth, but
		// don't reserve a whole dictionary for an isolated small input chunk.
		goal := int(min(want, int64(capLimit)))
		if need >= 1<<20 && goal > size && goal <= 4*need {
			size = goal
		}

		next := make([]byte, len(win), size)
		copy(next, win)
		win = next
	}
	read := func(p []byte) error { _, e := io.ReadFull(r, p); return e }
	for {
		var ctl [1]byte
		if e := read(ctl[:]); e != nil {
			return res, e
		}
		c := ctl[0]
		if c == 0 {
			if res.Decoded != want {
				return res, fmt.Errorf("LZMA2 decoded extent")
			}
			if n, e := io.ReadFull(r, ctl[:]); n != 0 || e != io.EOF {
				return res, fmt.Errorf("LZMA2 trailing payload")
			}
			return res, nil
		}
		var h [4]byte
		var n int
		if c == 1 || c == 2 {
			if c == 1 {
				win = win[:0]
				needDict = false
				needProps = true
			} else if needDict {
				return res, fmt.Errorf("LZMA2 missing dictionary reset")
			}
			if e := read(h[:2]); e != nil {
				return res, e
			}
			n = int(binary.BigEndian.Uint16(h[:2])) + 1
			if int64(n) > want-res.Decoded {
				return res, fmt.Errorf("LZMA2 raw extent")
			}
			reserve(n)
			start := len(win)
			win = win[:start+n]
			if e := read(win[start:]); e != nil {
				return res, e
			}
			needState = true
		} else {
			if c < 128 {
				return res, fmt.Errorf("LZMA2 compressed control")
			}
			if c >= 224 {
				win = win[:0]
				needDict = false
				needProps = true
				needState = true
			}
			if needDict {
				return res, fmt.Errorf("LZMA2 missing dictionary reset")
			}
			if e := read(h[:]); e != nil {
				return res, e
			}
			n = (int(c&31)<<16 | int(binary.BigEndian.Uint16(h[:2]))) + 1
			k := int(binary.BigEndian.Uint16(h[2:])) + 1
			if c >= 192 {
				if e := read(ctl[:]); e != nil {
					return res, e
				}
				if ctl[0] != 0x5d {
					return res, fmt.Errorf("LZMA2 unsupported properties")
				}
				needProps = false
				needState = true
			}
			if c >= 160 {
				m.reset()
				needState = false
			}
			if needProps || needState || k < 5 || int64(n) > want-res.Decoded {
				return res, fmt.Errorf("LZMA2 state or extent")
			}
			if cap(coded) < k {
				coded = make([]byte, k)
			} else {
				coded = coded[:k]
			}
			if e := read(coded); e != nil {
				return res, e
			}
			if coded[0] != 0 {
				return res, fmt.Errorf("LZMA2 range coder prefix")
			}
			reserve(n)
			start := len(win)
			win = win[:start+n]
			if e := backlogLZRCWindow3522(win, start, coded[1:], &m, dict); e != nil {
				return res, e
			}
		}
		if k, e := w.Write(win[len(win)-n:]); e != nil {
			return res, e
		} else if k != n {
			return res, io.ErrShortWrite
		}
		res.Decoded += int64(n)
		res.Chunks++
		res.WindowCap = max(res.WindowCap, cap(win))
	}
}
