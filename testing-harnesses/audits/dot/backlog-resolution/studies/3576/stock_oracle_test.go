package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"hash/crc32"
	"hash/crc64"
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

type backlogXZReceipt3576 struct {
	Decoded, Blocks int64
	MaxWindow       int
}

func backlogXZVLI3576(r io.ByteReader) (int64, error) {
	var v uint64
	for i := 0; i < 9; i++ {
		b, e := r.ReadByte()
		if e != nil {
			return 0, e
		}
		v |= uint64(b&127) << uint(i*7)
		if b < 128 {
			if i > 0 && b == 0 {
				return 0, fmt.Errorf("nonminimal XZ VLI")
			}
			return int64(v), nil
		}
	}
	return 0, fmt.Errorf("XZ VLI continuation")
}
func backlogXZEnvelope3576(r io.ReaderAt, size, want, maxIndex int64, w io.Writer) (res backlogXZReceipt3576, err error) {
	if size < 32 || size%4 != 0 || want < 0 || maxIndex < 8 {
		return res, fmt.Errorf("XZ stream bounds")
	}
	get := func(off int64, b []byte) error {
		if off < 0 || off > size-int64(len(b)) {
			return io.ErrUnexpectedEOF
		}
		n, e := r.ReadAt(b, off)
		if n != len(b) {
			return io.ErrUnexpectedEOF
		}
		return e
	}
	var h, f [12]byte
	if e := get(0, h[:]); e != nil {
		return res, e
	}
	if e := get(size-12, f[:]); e != nil {
		return res, e
	}
	if !bytes.Equal(h[:6], []byte{0xfd, 0x37, 0x7a, 0x58, 0x5a, 0}) || h[6] != 0 || crc32.ChecksumIEEE(h[6:8]) != binary.LittleEndian.Uint32(h[8:]) || !bytes.Equal(f[10:], []byte{'Y', 'Z'}) || crc32.ChecksumIEEE(f[4:10]) != binary.LittleEndian.Uint32(f[:4]) || !bytes.Equal(h[6:8], f[8:10]) {
		return res, fmt.Errorf("XZ stream header or footer")
	}
	check := h[7]
	checks := map[byte]int64{0: 0, 1: 4, 4: 8, 10: 32}
	checkLen, ok := checks[check]
	if !ok {
		return res, fmt.Errorf("XZ unsupported check")
	}
	idxSize := (int64(binary.LittleEndian.Uint32(f[4:8])) + 1) * 4
	if idxSize > maxIndex || idxSize < 8 || idxSize > size-24 {
		return res, fmt.Errorf("XZ index size")
	}
	idxOff := size - 12 - idxSize
	idxCRC := crc32.NewIEEE()
	if _, e := io.Copy(idxCRC, io.NewSectionReader(r, idxOff, idxSize-4)); e != nil {
		return res, e
	}
	var tail [4]byte
	if e := get(size-16, tail[:]); e != nil {
		return res, e
	}
	if binary.LittleEndian.Uint32(tail[:]) != idxCRC.Sum32() {
		return res, fmt.Errorf("XZ index checksum")
	}
	sec := io.NewSectionReader(r, idxOff, idxSize-4)
	br := bufio.NewReaderSize(sec, 4096)
	if z, e := br.ReadByte(); e != nil || z != 0 {
		return res, fmt.Errorf("XZ index marker")
	}
	n, e := backlogXZVLI3576(br)
	if e != nil || n > (idxSize-5)/2 {
		return res, fmt.Errorf("XZ index count")
	}
	pos := int64(12)
	for i := int64(0); i < n; i++ {
		unp, e := backlogXZVLI3576(br)
		if e != nil || unp < 8 || unp > idxOff-pos {
			return res, fmt.Errorf("XZ block size")
		}
		raw, e := backlogXZVLI3576(br)
		if e != nil || raw > want-res.Decoded {
			return res, fmt.Errorf("XZ block output")
		}
		padded := (unp + 3) &^ 3
		if padded > idxOff-pos {
			return res, fmt.Errorf("XZ block padding bounds")
		}
		var first [1]byte
		if e := get(pos, first[:]); e != nil {
			return res, e
		}
		hs := (int64(first[0]) + 1) * 4
		if hs < 8 || hs > unp-checkLen-1 {
			return res, fmt.Errorf("XZ block header size")
		}
		bh := make([]byte, hs)
		if e := get(pos, bh); e != nil {
			return res, e
		}
		if crc32.ChecksumIEEE(bh[:hs-4]) != binary.LittleEndian.Uint32(bh[hs-4:]) {
			return res, fmt.Errorf("XZ block CRC")
		}
		flags := bh[1]
		if flags&0x3f != 0 {
			return res, fmt.Errorf("XZ unsupported block filter chain")
		}
		body := bytes.NewReader(bh[2 : hs-4])
		coded := unp - hs - checkLen
		if flags&0x40 != 0 {
			v, e := backlogXZVLI3576(body)
			if e != nil || v != coded {
				return res, fmt.Errorf("XZ coded size")
			}
		}
		if flags&0x80 != 0 {
			v, e := backlogXZVLI3576(body)
			if e != nil || v != raw {
				return res, fmt.Errorf("XZ raw size")
			}
		}
		filter, e := backlogXZVLI3576(body)
		if e != nil || filter != 0x21 {
			return res, fmt.Errorf("XZ unsupported filter")
		}
		plen, e := backlogXZVLI3576(body)
		if e != nil || plen != 1 {
			return res, fmt.Errorf("XZ LZMA2 properties")
		}
		prop, e := body.ReadByte()
		if e != nil || prop >= 40 {
			return res, fmt.Errorf("XZ LZMA2 dictionary property")
		}
		d64 := int64(2|prop&1) << uint(prop/2+11)
		if d64 > int64(patchMaxDict) {
			return res, fmt.Errorf("XZ dictionary budget")
		}
		for body.Len() > 0 {
			b, _ := body.ReadByte()
			if b != 0 {
				return res, fmt.Errorf("XZ block header padding")
			}
		}
		pad := padded - unp
		var zero [3]byte
		if e := get(pos+hs+coded, zero[:pad]); e != nil {
			return res, e
		}
		if zero != [3]byte{} {
			return res, fmt.Errorf("XZ block padding")
		}
		var digest hash.Hash
		var check32 hash.Hash32
		var check64 hash.Hash64
		switch check {
		case 1:
			check32 = crc32.NewIEEE()
			digest = check32
		case 4:
			check64 = crc64.New(crc64.MakeTable(crc64.ECMA))
			digest = check64
		case 10:
			digest = sha256.New()
		}
		out := w
		if digest != nil {
			out = io.MultiWriter(w, digest)
		}
		q, e := backlogLZMA2Stream3560(io.NewSectionReader(r, pos+hs, coded), out, raw, int(d64))
		if e != nil || q.Decoded != raw {
			return res, fmt.Errorf("XZ block decode: %w", e)
		}
		var wantCheck [32]byte
		if checkLen > 0 {
			if e := get(pos+hs+coded+pad, wantCheck[:checkLen]); e != nil {
				return res, e
			}
			var actual []byte
			switch check {
			case 1:
				actual = make([]byte, 4)
				binary.LittleEndian.PutUint32(actual, check32.Sum32())
			case 4:
				actual = make([]byte, 8)
				binary.LittleEndian.PutUint64(actual, check64.Sum64())
			case 10:
				actual = digest.Sum(nil)
			}
			if !bytes.Equal(actual, wantCheck[:checkLen]) {
				return res, fmt.Errorf("XZ block checksum")
			}
		}
		pos += padded
		res.Decoded += raw
		res.Blocks++
		res.MaxWindow = max(res.MaxWindow, q.WindowCap)
	}
	// Index padding is exactly 0..3 bytes; no hidden rows or unused nonzero bytes.
	extra := int64(0)
	for {
		z, e := br.ReadByte()
		if e == io.EOF {
			break
		}
		if e != nil || z != 0 || extra >= 3 {
			return res, fmt.Errorf("XZ index padding")
		}
		extra++
	}
	if pos != idxOff || res.Decoded != want {
		return res, fmt.Errorf("XZ stream coverage")
	}
	return res, nil
}
