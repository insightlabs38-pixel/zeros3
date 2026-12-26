package main

func referenceBrotliDecode1869(src []byte, maxOut int, tr *hcBrotliz3Trace, reserve int) ([]byte, error) {
	d := hcBrotliz3_theDict.Load()
	if d == nil {
		return nil, hcBrotliz3ErrDictionary
	}
	r := &hcBrotliz3_bitReader{b: src}
	var wbits uint
	if r.bits(1) == 0 {
		wbits = 16
	} else if n := r.bits(3); n != 0 {
		wbits = 17 + uint(n)
	} else if m := r.bits(3); m == 0 {
		wbits = 17
	} else if m == 1 {
		return nil, hcBrotliz3ErrCorrupt // large-window streams are not accepted
	} else {
		wbits = 8 + uint(m)
	}
	maxDist := 1<<wbits - 16
	tr.LgWin = int(wbits)
	var out []byte
	ring := [4]int{16, 15, 11, 4}
	ri := 0 // ring[(ri-1)&3] is the last distance
	for !r.bad {
		last := r.bits(1) == 1
		if last && r.bits(1) == 1 {
			tr.EmptyLast = true
			break
		}
		nib := r.bits(2)
		if nib == 3 { // metadata block
			if r.bits(1) != 0 {
				return nil, hcBrotliz3ErrCorrupt
			}
			sb := uint(r.bits(2))
			n := 0
			if sb > 0 {
				n = int(r.bits(8 * sb))
				if sb > 1 && n>>(8*(sb-1)) == 0 {
					return nil, hcBrotliz3ErrCorrupt
				}
				n++
			}
			r.alignByte()
			for ; n > 0 && !r.bad; n-- {
				r.bits(8)
			}
			tr.Markers = append(tr.Markers, len(out))
			if last {
				break
			}
			continue
		}
		nn := 4 + uint(nib)
		mlen := int(r.bits(4 * nn))
		if nn > 4 && mlen>>(4*(nn-1)) == 0 {
			return nil, hcBrotliz3ErrCorrupt
		}
		mlen++
		if r.bad {
			break
		}
		if mlen > maxOut-len(out) {
			return nil, hcBrotliz3ErrLimit
		}
		bstart := len(out)
		if !last && r.bits(1) == 1 { // uncompressed
			r.alignByte()
			if bstart == 0 && mlen <= reserve && !r.bad {
				out = make([]byte, 0, mlen)
			}
			for i := 0; i < mlen && !r.bad; i++ {
				out = append(out, byte(r.bits(8)))
			}
			tr.Blocks = append(tr.Blocks, hcBrotliz3TraceBlock{bstart, len(out), true, false})
			continue
		}
		var bl, bi, bd hcBrotliz3_blockState
		if !bl.init(r) || !bi.init(r) || !bd.init(r) {
			return nil, hcBrotliz3ErrCorrupt
		}
		npostfix := uint(r.bits(2))
		ndirect := int(r.bits(4)) << npostfix
		modes := make([]uint8, bl.n)
		for i := range modes {
			modes[i] = uint8(r.bits(2))
		}
		ntl := hcBrotliz3_readVarLen8(r) + 1
		cml := hcBrotliz3_readContextMap(r, 64*bl.n, ntl)
		ntd := hcBrotliz3_readVarLen8(r) + 1
		cmd := hcBrotliz3_readContextMap(r, 4*bd.n, ntd)
		if r.bad {
			return nil, hcBrotliz3ErrCorrupt
		}
		for _, v := range cml {
			if int(v) >= ntl {
				return nil, hcBrotliz3ErrCorrupt
			}
		}
		for _, v := range cmd {
			if int(v) >= ntd {
				return nil, hcBrotliz3ErrCorrupt
			}
		}
		lt := make([]hcBrotliz3_huff, ntl)
		it := make([]hcBrotliz3_huff, bi.n)
		dt := make([]hcBrotliz3_huff, ntd)
		for i := range lt {
			if !hcBrotliz3_readHuff(r, 256, &lt[i]) {
				return nil, hcBrotliz3ErrCorrupt
			}
		}
		for i := range it {
			if !hcBrotliz3_readHuff(r, 704, &it[i]) {
				return nil, hcBrotliz3ErrCorrupt
			}
		}
		for i := range dt {
			if !hcBrotliz3_readHuff(r, 16+ndirect+48<<npostfix, &dt[i]) {
				return nil, hcBrotliz3ErrCorrupt
			}
		}
		if bstart == 0 && mlen <= reserve && !r.bad {
			out = make([]byte, 0, mlen)
		}
		end := len(out) + mlen
		for len(out) < end && !r.bad {
			if bi.count == 0 {
				bi.next(r)
			}
			bi.count--
			c := it[bi.typ].decode(r)
			cell := c >> 6
			ic, cc := int(hcBrotliz3_cellInsBase[cell])+(c>>3)&7, int(hcBrotliz3_cellCopyBase[cell])+c&7
			ins := int(hcBrotliz3_insBase[ic]) + int(r.bits(hcBrotliz3_insExtra[ic]))
			cp := int(hcBrotliz3_copyBase[cc]) + int(r.bits(hcBrotliz3_copyExtra[cc]))
			if tr != nil && len(tr.Cmds) < hcBrotliz3_maxTraceCmds {
				tr.Cmds = append(tr.Cmds, hcBrotliz3TraceCmd{int32(ins), int32(cp)})
			}
			if ins > end-len(out) {
				return nil, hcBrotliz3ErrCorrupt
			}
			for ; ins > 0 && !r.bad; ins-- {
				if bl.count == 0 {
					bl.next(r)
				}
				bl.count--
				var p1, p2 byte
				if n := len(out); n > 0 {
					p1 = out[n-1]
					if n > 1 {
						p2 = out[n-2]
					}
				}
				m := int(modes[bl.typ]) << 9
				ctx := hcBrotliz3_contextLUT[m+int(p1)] | hcBrotliz3_contextLUT[m+256+int(p2)]
				out = append(out, byte(lt[cml[64*bl.typ+int(ctx)]].decode(r)))
			}
			if len(out) >= end {
				break
			}
			dist := 0
			if c < 128 {
				dist = ring[(ri-1)&3]
			} else {
				if bd.count == 0 {
					bd.next(r)
				}
				bd.count--
				dctx := 3
				if cp <= 4 {
					dctx = cp - 2
				}
				s := dt[cmd[4*bd.typ+dctx]].decode(r)
				switch {
				case s < 16:
					base := ring[(ri-1)&3]
					switch {
					case s < 4:
						base = ring[(ri-1-s)&3]
					case s >= 10:
						base = ring[(ri-2)&3]
					}
					off := [16]int{0, 0, 0, 0, -1, 1, -2, 2, -3, 3, -1, 1, -2, 2, -3, 3}[s]
					dist = base + off
					if dist <= 0 {
						return nil, hcBrotliz3ErrCorrupt
					}
				case s < 16+ndirect:
					dist = s - 15
				default:
					v := s - ndirect - 16
					nb := 1 + uint(v>>(npostfix+1))
					h, l := v>>npostfix, v&(1<<npostfix-1)
					off := (2+(h&1))<<nb - 4
					dist = (off+int(r.bits(nb)))<<npostfix + l + ndirect + 1
				}
				md := min(maxDist, len(out))
				if s != 0 && dist <= md {
					ring[ri&3] = dist
					ri++
				}
			}
			md := min(maxDist, len(out))
			if dist <= md {
				if cp > end-len(out) {
					return nil, hcBrotliz3ErrCorrupt
				}
				for i := 0; i < cp; i++ {
					out = append(out, out[len(out)-dist])
				}
				continue
			}
			// static dictionary reference
			if cp < 4 || cp > 24 || d.sizeBits[cp] == 0 {
				return nil, hcBrotliz3ErrCorrupt
			}
			id := dist - md - 1
			idx, tr := id&(1<<d.sizeBits[cp]-1), id>>d.sizeBits[cp]
			if tr >= 121 {
				return nil, hcBrotliz3ErrCorrupt
			}
			off := int(d.offsets[cp]) + idx*cp
			out = hcBrotliz3_transformWord(out, d.data[off:off+cp], tr)
			if len(out) > end {
				return nil, hcBrotliz3ErrCorrupt
			}
		}
		tr.Blocks = append(tr.Blocks, hcBrotliz3TraceBlock{bstart, len(out), false, last})
		if last {
			break
		}
	}
	if r.bad {
		return nil, hcBrotliz3ErrCorrupt
	}
	return out, nil
}
