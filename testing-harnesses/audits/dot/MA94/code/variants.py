import pathlib,sys
base,dst=map(pathlib.Path,sys.argv[1:3]);mode=set(sys.argv[3:]);s=base.read_text()
def edit(fn,a,b):
 global s
 off=s.index('func '+fn+'(')
 end=s.find('\n// Port source:',off)
 assert end>off
 p=s[off:end]
 assert p.count(a)==1,fn
 s=s[:off]+p.replace(a,b)+s[end:]
def decoder_edit(a,b):
 if '[T ~uint8 | ~uint32]' in s:
  original=s.index('func repPQhybridDecodeAs[')
  end=s.find('\n// Port source:',original)
  global_segment=s[original:end]
  if global_segment.count(a)!=1:
   a=a.replace('append(vals, v)','append(vals, T(v))')
  assert global_segment.count(a)==1
  return (original,end,global_segment.replace(a,b.replace('copy(vals[a:],scratch)','copy(vals[a:],scratch)')))
 edit('repPQhybridDecode',a,b)
 return None
def de(a,b):
 global s
 if 'func repPQhybridDecodeAs[' in s:
  start=s.index('func repPQhybridDecodeAs[');end=s.index('\n// Port source:',start)
  p=s[start:end]
  assert p.count(a)==1,a
  s=s[:start]+p.replace(a,b)+s[end:]
 else:edit('repPQhybridDecode',a,b)
if 'word' in mode:
 edit('repPQreadUv','''	v, k := binary.Uvarint(b)''','''	if len(b) != 0 && b[0] < 128 {
		return uint64(b[0]), 1
	}
	v, k := binary.Uvarint(b)''')
 a=s.index('func repPQunpack(');e=s.index('\n// Port source:',a)
 s=s[:a]+'''func repPQunpack(p []byte, i, bw int) uint32 {
	if bw == 0 {
		return 0
	}
	bit := i * bw
	at, shift := bit>>3, uint(bit&7)
	tail := p[at:]
	var v uint64
	if len(tail) >= 4 && int(shift)+bw <= 32 {
		v = uint64(binary.LittleEndian.Uint32(tail))
	} else if len(tail) >= 5 {
		v = uint64(binary.LittleEndian.Uint32(tail)) | uint64(tail[4])<<32
	} else {
		for j, b := range tail {
			v |= uint64(b) << uint(8*j)
		}
	}
	return uint32(v>>shift & ((uint64(1)<<uint(bw))-1))
}
'''+s[e:]
if 'batch' in mode:
 typed='func repPQhybridDecodeAs[' in s
 name='repPQhybridDecodeAs[' if typed else 'repPQhybridDecode('
 conv='T(v)' if typed else 'v'
 zero='T' if typed else 'uint32'
 de('''				for len(vals) < n && total > 0 {
					vals = append(vals, 0)
					total--
				}''',f'''				take := min(n-len(vals), total)
				vals = append(vals, make([]{zero}, take)...)
'''.rstrip('\n'))
 de(f'''			for i := 0; i < total; i++ {{
				v := repPQunpack(p, i, bw)
				if len(vals) < n {{
					vals = append(vals, {conv})
				}} else {{
					pad = append(pad, v)
				}}
			}}''',f'''			at := len(vals)
			take := min(total, n-at)
			vals = slices.Grow(vals, take)[:at+take]
			p0 := len(pad)
			pad = slices.Grow(pad, total-take)[:p0+total-take]
			// At most 31 bits remain before a 32-bit refill. Pads follow the same
			// physical stream, including stale producer values past the logical tail.
			var acc uint64
			var avail, off int
			mask := uint32((uint64(1) << uint(bw)) - 1)
			for i := 0; i < total; i++ {{
				if avail < bw {{
					if len(p)-off >= 4 {{
						acc |= uint64(binary.LittleEndian.Uint32(p[off:])) << uint(avail)
						avail += 32
						off += 4
					}} else {{
						for avail < bw {{
							acc |= uint64(p[off]) << uint(avail)
							avail += 8
							off++
						}}
					}}
				}}
				v := uint32(acc) & mask
				acc >>= uint(bw)
				avail -= bw
				if i < take {{
					vals[at+i] = {conv}
				}} else {{
					pad[p0+i-take] = v
				}}
			}}''')
 de(f'''		for i := 0; i < take; i++ {{
			vals = append(vals, {conv})
		}}''',f'''		at := len(vals)
		vals = slices.Grow(vals, take)[:at+take]
		dst := vals[at:]
		if len(dst) < 48 {{
			for i := range dst {{
				dst[i] = {conv}
			}}
		}} else {{
			dst[0] = {conv}
			for filled := 1; filled < len(dst); {{
				filled += copy(dst[filled:], dst[:filled])
			}}
		}}''')
if 'writer' in mode:
 edit('(w *repPQbitWriter) put','''	for w.nacc >= 8 {
		w.out = append(w.out, byte(w.acc))
		w.acc >>= 8
		w.nacc -= 8
	}''','''	n := w.nacc >> 3
	a := w.acc
	switch n {
	case 0:
		return
	case 1:
		w.out = append(w.out, byte(a))
	case 2:
		w.out = append(w.out, byte(a), byte(a>>8))
	case 3:
		w.out = append(w.out, byte(a), byte(a>>8), byte(a>>16))
	case 4:
		w.out = binary.LittleEndian.AppendUint32(w.out, uint32(a))
	default:
		for w.nacc >= 8 {
			w.out = append(w.out, byte(w.acc))
			w.acc >>= 8
			w.nacc -= 8
		}
		return
	}
	w.acc >>= uint(n*8)
	w.nacc &= 7''')
if "writer" in mode or "constant" in mode:
 edit('repPQhybridEncodeStd','''	e := repPQnewRLEEnc(bw)''','''	if n := len(vals); n >= 128 && vals[0] == vals[n/2] && vals[0] == vals[n-1] {
		first := vals[0]
		same := true
		for _, v := range vals[1:] {
			if v != first {
				same = false
				break
			}
		}
		if same {
			out := binary.AppendUvarint(nil, uint64(n)<<1)
			for i := 0; i < (bw+7)/8; i++ {
				out = append(out, byte(first>>(8*uint(i))))
			}
			return out
		}
	}
	e := repPQnewRLEEnc(bw)''')
dst.write_text(s)
if 'prefix' in mode:
 s=dst.read_text()
 edit('repPQhybridEncodeStd','''	e := repPQnewRLEEnc(bw)
	for _, v := range vals {''','''	e := repPQnewRLEEnc(bw)
	if len(vals) >= 8 {
		v := vals[0]
		if vals[1] == v && vals[2] == v && vals[3] == v &&
			vals[4] == v && vals[5] == v && vals[6] == v && vals[7] == v {
			n := 8
			for n < len(vals) && vals[n] == v {
				n++
			}
			// At the first full identical group, put has emptied its staging
			// buffer without emitting anything; subsequent repeats only increment.
			e.cur, e.repeat = v, n
			vals = vals[n:]
		}
	}
	for _, v := range vals {''')
 dst.write_text(s)
