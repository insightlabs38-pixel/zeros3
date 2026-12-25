package main

func repPQhybrid294Stock(b []byte, bw, n int) (vals []uint32, hdrs []uint64, pad []uint32, used int, err error) {
	if bw < 0 || bw > 32 {
		return nil, nil, nil, 0, repPQcorrupt("bit width %d", bw)
	}
	vals = make([]uint32, 0, min(n, 1<<16))
	vb := (bw + 7) / 8
	for len(vals) < n {
		h, k := repPQreadUv(b[used:])
		if k <= 0 {
			return nil, nil, nil, 0, repPQcorrupt("run header")
		}
		if h > 1<<32-1 {
			return nil, nil, nil, 0, repPQcorrupt("run header %d", h)
		}
		used += k
		hdrs = append(hdrs, h)
		if h&1 == 1 {
			groups := int(h >> 1)
			if groups == 0 {
				return nil, nil, nil, 0, repPQcorrupt("empty bit-packed run")
			}
			need := groups * bw
			if need > len(b)-used {
				return nil, nil, nil, 0, repPQcorrupt("bit-packed run of %d groups in %d bytes", groups, len(b)-used)
			}
			p := b[used : used+need]
			used += need
			total := groups * 8
			if bw == 0 { // zero-width values carry no bytes: nothing to loop over beyond n
				for len(vals) < n && total > 0 {
					vals = append(vals, 0)
					total--
				}
				continue
			}
			for i := 0; i < total; i++ {
				v := repPQunpack(p, i, bw)
				if len(vals) < n {
					vals = append(vals, v)
				} else {
					pad = append(pad, v)
				}
			}
			continue
		}
		cnt := int(h >> 1)
		if cnt == 0 {
			return nil, nil, nil, 0, repPQcorrupt("empty RLE run")
		}
		if vb > len(b)-used {
			return nil, nil, nil, 0, repPQcorrupt("RLE run value")
		}
		var v uint32
		for i := 0; i < vb; i++ {
			v |= uint32(b[used+i]) << (8 * uint(i))
		}
		if bw < 32 && v>>uint(bw) != 0 {
			return nil, nil, nil, 0, repPQcorrupt("RLE value %d exceeds %d bits", v, bw)
		}
		used += vb
		take := min(cnt, n-len(vals))
		for i := 0; i < take; i++ {
			vals = append(vals, v)
		}
		if cnt > take {
			return nil, nil, nil, 0, repPQcorrupt("RLE run overshoots the value count")
		}
	}
	return vals, hdrs, pad, used, nil
}
