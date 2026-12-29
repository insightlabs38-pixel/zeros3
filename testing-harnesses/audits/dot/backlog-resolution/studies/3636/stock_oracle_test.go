package main

import "encoding/binary"

func stockFPEEncode3636(d ncNumcoreDType, words []byte) ([]byte, bool) {
	sh, eb, ok := ncNumcore_fpeSplit(d)
	if !ok {
		return nil, false
	}
	w := d.Width()
	n := len(words) / w
	cnt := make([]uint32, 1<<eb)
	syms := make([]uint8, n)
	rawN := uint(8*w) - eb
	raw := make([]byte, 0, n*int(rawN)/8+8)
	var acc uint64
	var nacc uint
	lowMask := uint32(1)<<sh - 1
	for i := 0; i < n; i++ {
		v := ncNumcoreLE(words, w, i)
		e := (v >> sh) & (1<<eb - 1)
		syms[i] = uint8(e)
		cnt[e]++
		r := v&lowMask | (v>>(sh+eb))<<sh
		acc |= uint64(r) << nacc
		nacc += rawN
		for nacc >= 8 {
			raw = append(raw, byte(acc))
			acc >>= 8
			nacc -= 8
		}
	}
	if nacc > 0 {
		raw = append(raw, byte(acc))
	}
	f := ncNumcore_normFreqs(cnt)
	tab, err := ncNumcore_newTab(f)
	if err != nil {
		return nil, false
	}
	out := ncNumcore_appendFreqs(nil, f)
	out = binary.AppendUvarint(out, uint64(len(raw)))
	enc := ncNumcore_newRansEnc()
	for i := n - 1; i >= 0; i-- {
		s := int(syms[i])
		enc.put(i&1, uint32(tab.freq[s]), uint32(tab.start[s]))
	}
	out = append(out, enc.finish()...)
	return append(out, raw...), true
}

func stockFPEDecode3636(d ncNumcoreDType, payload []byte, n int) ([]byte, error) {
	sh, eb, ok := ncNumcore_fpeSplit(d)
	if !ok {
		return nil, ncNumcoreErrCorrupt
	}
	w := d.Width()
	f, k, err := ncNumcore_readFreqs(payload, 1<<eb)
	if err != nil {
		return nil, err
	}
	tab, err := ncNumcore_newTab(f)
	if err != nil {
		return nil, err
	}
	pos := k
	rl, k2 := binary.Uvarint(payload[pos:])
	rawN := uint(8*w) - eb
	if k2 <= 0 || rl != (uint64(n)*uint64(rawN)+7)/8 {
		return nil, ncNumcoreErrCorrupt
	}
	pos += k2
	dec, k3, err := ncNumcore_newRansDec(payload[pos:])
	if err != nil {
		return nil, err
	}
	pos += k3
	if uint64(len(payload)-pos) != rl {
		return nil, ncNumcoreErrCorrupt
	}
	raw := payload[pos:]
	out := make([]byte, n*w)
	lowMask := uint32(1)<<sh - 1
	var bp uint64
	for i := 0; i < n; i++ {
		e, err := dec.get(i&1, tab)
		if err != nil {
			return nil, err
		}
		byteIdx := int(bp >> 3)
		var v uint64
		if byteIdx+8 <= len(raw) {
			v = binary.LittleEndian.Uint64(raw[byteIdx:])
		} else {
			for j := 0; byteIdx+j < len(raw) && j < 8; j++ {
				v |= uint64(raw[byteIdx+j]) << (8 * uint(j))
			}
		}
		r := uint32(v>>uint(bp&7)) & (1<<rawN - 1)
		bp += uint64(rawN)
		word := r&lowMask | uint32(e)<<sh | (r>>sh)<<(sh+eb)
		ncNumcorePutLE(out, w, i, word)
	}
	return out, nil
}
