import pathlib,sys
base,dst=map(pathlib.Path,sys.argv[1:3]); mode=set(sys.argv[3:])
s=base.read_text()
def edit(fn,a,b):
 global s
 off=s.index('func '+fn+'(')
 end=s.find('\n// Port source:',off)
 assert end>off
 part=s[off:end]
 assert part.count(a)==1,fn
 s=s[:off]+part.replace(a,b)+s[end:]
if 'transpose' in mode:
 edit('repPQencodeValues','''		out := make([]byte, len(pc.vals.buf))
		n := pc.vals.n
		for i := 0; i < n; i++ {
			for j := 0; j < w; j++ {
				out[j*n+i] = pc.vals.buf[i*w+j]
			}
		}
		return out, true''','''		out := make([]byte, len(pc.vals.buf))
		repPQbyteSplit(out, pc.vals.buf, pc.vals.n, w, true)
		return out, true''')
 edit('repPQdecodePage','''		for i := 0; i < pc.present; i++ {
			for j := 0; j < w; j++ {
				pc.vals.buf[i*w+j] = values[j*pc.present+i]
			}
		}''','''		repPQbyteSplit(pc.vals.buf, values, pc.present, w, false)''')
 loc=s.rfind('\n// Port source:',0,s.index('func repPQdecodePage('))
 h='''

// repPQbyteSplit transposes canonical fixed-width bytes, never float values.
func repPQbyteSplit(dst, src []byte, n, w int, pack bool) {
	switch w {
	case 4:
		if pack {
			a, b, c, d := dst[:n], dst[n:2*n], dst[2*n:3*n], dst[3*n:4*n]
			for i := range a {
				u := binary.LittleEndian.Uint32(src[i*4:])
				a[i], b[i], c[i], d[i] = byte(u), byte(u>>8), byte(u>>16), byte(u>>24)
			}
		} else {
			a, b, c, d := src[:n], src[n:2*n], src[2*n:3*n], src[3*n:4*n]
			for i := range a {
				u := uint32(a[i]) | uint32(b[i])<<8 | uint32(c[i])<<16 | uint32(d[i])<<24
				binary.LittleEndian.PutUint32(dst[i*4:], u)
			}
		}
	case 8:
		if pack {
			a, b, c, d := dst[:n], dst[n:2*n], dst[2*n:3*n], dst[3*n:4*n]
			e, f, g, h := dst[4*n:5*n], dst[5*n:6*n], dst[6*n:7*n], dst[7*n:8*n]
			for i := range a {
				u := binary.LittleEndian.Uint64(src[i*8:])
				a[i], b[i], c[i], d[i] = byte(u), byte(u>>8), byte(u>>16), byte(u>>24)
				e[i], f[i], g[i], h[i] = byte(u>>32), byte(u>>40), byte(u>>48), byte(u>>56)
			}
		} else {
			a, b, c, d := src[:n], src[n:2*n], src[2*n:3*n], src[3*n:4*n]
			e, f, g, h := src[4*n:5*n], src[5*n:6*n], src[6*n:7*n], src[7*n:8*n]
			for i := range a {
				u := uint64(a[i]) | uint64(b[i])<<8 | uint64(c[i])<<16 | uint64(d[i])<<24 |
					uint64(e[i])<<32 | uint64(f[i])<<40 | uint64(g[i])<<48 | uint64(h[i])<<56
				binary.LittleEndian.PutUint64(dst[i*8:], u)
			}
		}
	default:
		if pack {
			for i := 0; i < n; i++ {
				for j := 0; j < w; j++ {
					dst[j*n+i] = src[i*w+j]
				}
			}
		} else {
			for i := 0; i < n; i++ {
				for j := 0; j < w; j++ {
					dst[i*w+j] = src[j*n+i]
				}
			}
		}
	}
}
'''
 s=s[:loc]+h+s[loc:]
if 'boolean' in mode:
 edit('repPQdecodePlain','''		for i := 0; i < n; i++ {
			r.buf[i] = b[i>>3] >> uint(i&7) & 1
		}''','''		whole := n / 8
		for j, x := range b[:whole] {
			v := uint64(x)
			v = (v | v<<28) & 0x0000000f0000000f
			v = (v | v<<14) & 0x0003000300030003
			v = (v | v<<7) & 0x0101010101010101
			binary.LittleEndian.PutUint64(r.buf[j*8:], v)
		}
		for i := whole*8; i < n; i++ {
			r.buf[i] = b[i>>3] >> uint(i&7) & 1
		}''')
 edit('repPQencodePlain','''	for i := 0; i < r.n; i++ {''','''	whole := r.n / 8
	for j := range out[:whole] {
		v := binary.LittleEndian.Uint64(r.buf[j*8:])
		v |= v >> 4
		v |= v >> 2
		v |= v >> 1
		out[j] = byte(((v & 0x0101010101010101) * 0x0102040810204080) >> 56)
	}
	for i := whole*8; i < r.n; i++ {''')
if 'dictionary' in mode:
 edit('repPQdecodePage','''		pc.vals = repPQnewRecs(c)
		for _, ix := range idx {''','''		pc.vals = repPQnewRecs(c)
		if w := pc.vals.fixed; w != 0 && int64(len(idx)) <= lim.MaxPage/int64(w) {
			pc.vals.buf = make([]byte, 0, len(idx)*w)
		} else if w == 0 && len(idx) >= 32 && lim.MaxPage >= 4 {
			pc.vals.ends = make([]int, 0, min(len(idx), 1<<16, int(lim.MaxPage/4)))
		}
		for _, ix := range idx {''')
 edit('repPQdecodePage','''			pc.vals.add(d.vals.at(int(ix)))''','''			pc.vals.add(value)''')
 edit('repPQdecodePlain','''		pos += 4 + l
		r.ends = append(r.ends, pos)''','''		pos += 4 + l
		if i == 31 && n >= 64 {
			capacity := min(n, 1<<16, len(b)/4)
			reserve := make([]int, len(r.ends), capacity)
			copy(reserve, r.ends)
			r.ends = reserve
		}
		r.ends = append(r.ends, pos)''')
if 'levels' in mode:
 edit('repPQencodeLevels','''	h, ok := repPQhybridPart(repPQdefsToU32(defs), c.levelBW(), lay.LvlExpl, lay.LvlHdrs, lay.LvlPad)
	if !ok {
		return nil, false
	}''','''	var h []byte
	if lay.LvlExpl {
		var ok bool
		h, ok = repPQhybridEncodeRuns(repPQdefsToU32(defs), c.levelBW(), lay.LvlHdrs, lay.LvlPad)
		if !ok {
			return nil, false
		}
	} else {
		e := repPQnewRLEEnc(c.levelBW())
		for _, v := range defs {
			e.put(uint32(v))
		}
		h = e.finish()
	}''')
 edit('repPQencodeValues','''		idx := make([]uint32, pc.vals.n)
		for i := range idx {
			idx[i] = uint32(pc.vals.buf[i] & 1)
		}
		h, ok := repPQhybridPart(idx, 1, lay.ValExpl, lay.ValHdrs, lay.ValPad)
		return append(binary.LittleEndian.AppendUint32(nil, uint32(len(h))), h...), ok''','''		var h []byte
		ok := true
		if lay.ValExpl {
			idx := make([]uint32, pc.vals.n)
			for i := range idx {
				idx[i] = uint32(pc.vals.buf[i] & 1)
			}
			h, ok = repPQhybridEncodeRuns(idx, 1, lay.ValHdrs, lay.ValPad)
		} else {
			e := repPQnewRLEEnc(1)
			for _, v := range pc.vals.buf[:pc.vals.n] {
				e.put(uint32(v & 1))
			}
			h = e.finish()
		}
		return append(binary.LittleEndian.AppendUint32(make([]byte, 0, 4+len(h)), uint32(len(h))), h...), ok''')
dst.parent.mkdir(parents=True,exist_ok=True);dst.write_text(s)
if 'narrow' in mode:
 s=dst.read_text()
 a=s.index('func repPQhybridDecode(');e=s.index('\n// Port source:',a)
 part=s[a:e]
 part=part.replace('func repPQhybridDecode(b []byte, bw, n int) (vals []uint32,','func repPQhybridDecodeAs[T ~uint8 | ~uint32](b []byte, bw, n int) (vals []T,')
 part=part.replace('make([]uint32, 0, min(n, 1<<16))','make([]T, 0, min(n, 1<<16))').replace('vals = append(vals, v)','vals = append(vals,T(v))')
 wrapper='''func repPQhybridDecode(b []byte, bw, n int) ([]uint32, []uint64, []uint32, int, error) {
	return repPQhybridDecodeAs[uint32](b,bw,n)
}

// repPQhybridDecodeAs callers must choose an output type that can contain bw bits.
// Its explicit padding remains uint32 because the layout shares it with dictionary streams.
'''
 s=s[:a]+wrapper+part+s[e:]
 edit('repPQdecodePage','''		dv, hdrs, pad, used, err := repPQhybridDecode(hb, c.levelBW(), n)''','''		bw := c.levelBW()
		if bw > 8 {
			return pc, lay, repPQcorrupt("definition level width %d", bw)
		}
		dv, hdrs, pad, used, err := repPQhybridDecodeAs[uint8](hb, bw, n)''')
 edit('repPQdecodePage','''		pc.defs = make([]uint8, n)''','''		pc.defs = dv''')
 edit('repPQdecodePage','''		for i, v := range dv {''','''		for _, v := range dv {''')
 edit('repPQdecodePage','''			pc.defs[i] = uint8(v)
''','')
 edit('repPQdecodePage','''		idx, hdrs, pad, used, err := repPQhybridDecode(values[4:], 1, pc.present)''','''		idx, hdrs, pad, used, err := repPQhybridDecodeAs[uint8](values[4:], 1, pc.present)''')
 edit('repPQdecodePage','''		pc.vals.buf = make([]byte, len(idx))
		for i, v := range idx {
			pc.vals.buf[i] = byte(v)
		}''','''		pc.vals.buf = idx''')
 a=s.index('func repPQhybridEncodeRuns(');e=s.index('\n// Port source:',a)
 part=s[a:e].replace('func repPQhybridEncodeRuns(vals []uint32,','func repPQhybridEncodeRuns[T ~uint8 | ~uint32](vals []T,').replace('v = vals[pos]','v = uint32(vals[pos])')
 s=s[:a]+part+s[e:]
 edit('repPQencodeLevels','''repPQhybridEncodeRuns(repPQdefsToU32(defs),''','''repPQhybridEncodeRuns(defs,''')
 edit('repPQencodeValues','''			idx := make([]uint32, pc.vals.n)
			for i := range idx {
				idx[i] = uint32(pc.vals.buf[i] & 1)
			}
			h, ok = repPQhybridEncodeRuns(idx, 1, lay.ValHdrs, lay.ValPad)''','''			// Decoded RLE booleans are canonical; arbitrary trusted callers of the
			// helper have historically passed low bits only. Keep that behavior.
			idx := make([]byte, pc.vals.n)
			for i := range idx { idx[i] = pc.vals.buf[i] & 1 }
			h, ok = repPQhybridEncodeRuns(idx, 1, lay.ValHdrs, lay.ValPad)''')
 dst.write_text(s)
if 'alp-name' in mode:
 s=dst.read_text()
 edit('repPQEncodingName','9: "BYTE_STREAM_SPLIT"','9: "BYTE_STREAM_SPLIT", 10: "ALP"')
 dst.write_text(s)
