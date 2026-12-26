package main

import "encoding/binary"

func stockNRCDecode1859(d ncNumcoreDType, payload, pred []byte, n int) ([]byte, error) {
	w := d.Width()
	if len(payload) < 2 || len(pred) != n*w {
		return nil, ncNumcoreErrCorrupt
	}
	c, ok := ncNumcore_cfgFromByte(payload[0])
	if !ok {
		return nil, ncNumcoreErrCorrupt
	}
	eb := int(payload[1])
	pos := 2
	// flat decode tables: entry = freq<<19 | bias<<7 | sym  (bias = slot - start)
	flat := make([][ncNumcore_ransM]uint32, c.nc)
	for i := 0; i < c.nc; i++ {
		f, k, err := ncNumcore_readFreqs(payload[pos:], ncNumcoreNRCSyms)
		if err != nil {
			return nil, err
		}
		pos += k
		t, err := ncNumcore_newTab(f)
		if err != nil {
			return nil, err
		}
		for slot := 0; slot < ncNumcore_ransM; slot++ {
			sy := uint32(t.dec[slot])
			flat[i][slot] = uint32(t.freq[sy])<<19 | (uint32(slot)-uint32(t.start[sy]))<<7 | sy
		}
	}
	rl, k := binary.Uvarint(payload[pos:])
	if k <= 0 || rl > uint64(n)*uint64(8*w) {
		return nil, ncNumcoreErrCorrupt
	}
	pos += k
	dec, k2, err := ncNumcore_newRansDec(payload[pos:])
	if err != nil {
		return nil, err
	}
	pos += k2
	if uint64(len(payload)-pos) != rl {
		return nil, ncNumcoreErrCorrupt
	}
	raw := payload[pos:]
	nbits := uint64(len(raw)) * 8
	out := make([]byte, n*w)
	sh, mk := ncNumcore_expShiftMask(d)
	x0, x1 := dec.x[0], dec.x[1]
	b0, b1 := dec.buf[0], dec.buf[1]
	p0, p1 := dec.pos[0], dec.pos[1]
	var bp uint64
	for i := 0; i < n; i++ {
		var pv uint32
		switch w {
		case 4:
			pv = binary.LittleEndian.Uint32(pred[4*i:])
		case 2:
			pv = uint32(binary.LittleEndian.Uint16(pred[2*i:]))
		default:
			pv = uint32(pred[i])
		}
		er := int(pv>>sh)&mk - eb
		if er < 0 {
			er = 0
		} else if er > 63 {
			er = 63 // only reachable with a corrupt base-exponent byte
		}
		tab := &flat[0]
		if c.nc == 4 {
			tab = &flat[er>>4]
		}
		var e uint32
		if i&1 == 0 {
			e = tab[x0&(ncNumcore_ransM-1)]
			x0 = (e>>19)*(x0>>ncNumcore_ransBits) + (e>>7)&0xfff
			for x0 < ncNumcore_ransL {
				if p0 >= len(b0) {
					return nil, ncNumcoreErrCorrupt
				}
				x0 = x0<<8 | uint32(b0[p0])
				p0++
			}
		} else {
			e = tab[x1&(ncNumcore_ransM-1)]
			x1 = (e>>19)*(x1>>ncNumcore_ransBits) + (e>>7)&0xfff
			for x1 < ncNumcore_ransL {
				if p1 >= len(b1) {
					return nil, ncNumcoreErrCorrupt
				}
				x1 = x1<<8 | uint32(b1[p1])
				p1++
			}
		}
		s := int(e & 127)
		if c.shift {
			s -= er
		}
		if s < 0 || s > 8*w {
			return nil, ncNumcoreErrCorrupt
		}
		var r uint32
		if s == 1 {
			r = 1
		} else if s > 1 {
			nb := uint(s - 1)
			if bp+uint64(nb) > nbits {
				return nil, ncNumcoreErrCorrupt
			}
			var v uint64
			byteIdx := int(bp >> 3)
			if byteIdx+8 <= len(raw) {
				v = binary.LittleEndian.Uint64(raw[byteIdx:])
			} else {
				for j := 0; byteIdx+j < len(raw) && j < 8; j++ {
					v |= uint64(raw[byteIdx+j]) << (8 * uint(j))
				}
			}
			v >>= uint(bp & 7)
			r = 1<<nb | uint32(v&(1<<nb-1))
			bp += uint64(nb)
		}
		switch w {
		case 4:
			binary.LittleEndian.PutUint32(out[4*i:], r)
		case 2:
			binary.LittleEndian.PutUint16(out[2*i:], uint16(r))
		default:
			out[i] = byte(r)
		}
	}
	return out, nil
}
