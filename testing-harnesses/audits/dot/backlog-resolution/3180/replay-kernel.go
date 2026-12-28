package main

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Exact replay recipe distinct from ALP wire. Normative decode stays in 3161.
// A deterministic approximate inverse is only a predictor; any disagreement
// stores the original unsigned FOR delta, including all exception placeholders.
func alpReplayGuess(raw []byte, w, e, f int, frame int64, bw int) uint64 {
	var v float64
	if w == 4 {
		v = float64(math.Float32frombits(binary.LittleEndian.Uint32(raw)))
	} else {
		v = math.Float64frombits(binary.LittleEndian.Uint64(raw))
	}
	scale := 1.0
	for j := f; j < e; j++ {
		scale *= 10
	}
	q := math.RoundToEven(v * scale)
	var code int64
	maxCode := int64(math.MaxInt64)
	minCode := int64(math.MinInt64)
	if w == 4 {
		maxCode = math.MaxInt32
		minCode = math.MinInt32
	}
	if math.IsNaN(q) {
		code = frame
	} else if q >= float64(maxCode) {
		code = maxCode
	} else if q <= float64(minCode) {
		code = minCode
	} else {
		code = int64(q)
	}
	if code < frame {
		return 0
	}
	d := uint64(code) - uint64(frame)
	if bw < 64 {
		d = min(d, (uint64(1)<<uint(bw))-1)
	}
	return d
}
func alpReplayPutBits(dst []byte, j, bw int, d uint64) {
	bit := j * bw
	left := bw
	shift := 0
	for left > 0 {
		off := bit % 8
		take := min(left, 8-off)
		dst[bit/8] |= byte((d>>uint(shift))&((uint64(1)<<uint(take))-1)) << uint(off)
		bit += take
		shift += take
		left -= take
	}
}
func alpReplayRecipe(wire []byte, width, n, maxValues, maxRecipe int) ([]byte, []byte, error) {
	fail := func(e error) ([]byte, []byte, error) { return nil, nil, e }
	if maxRecipe < 7 || (width != 4 && width != 8) || n < 0 || n > math.MaxInt/width {
		return fail(fmt.Errorf("ALP recipe budget"))
	}
	p, e := openALP(wire, width, n, maxValues)
	if e != nil {
		return fail(e)
	}
	raw, e := p.all(n * width)
	if e != nil {
		return fail(e)
	}
	rec := append([]byte(nil), wire[:7]...)
	appendBudget := func(b []byte) error {
		if len(b) > maxRecipe-len(rec) {
			return fmt.Errorf("ALP recipe budget")
		}
		rec = append(rec, b...)
		return nil
	}
	put := func(v uint64) error { return appendBudget(binary.AppendUvarint(nil, v)) }
	for i, start := range p.offs {
		end := len(wire)
		if i+1 < len(p.offs) {
			end = p.offs[i+1]
		}
		q := wire[start:end]
		nn := min(p.vs, p.n-i*p.vs)
		r := raw[i*p.vs*width : (i*p.vs+nn)*width]
		exponent, factor, ne := int(q[0]), int(q[1]), int(binary.LittleEndian.Uint16(q[2:]))
		header := 5 + width
		bw := int(q[4+width])
		packed := (nn*bw + 7) / 8
		bits := q[header : header+packed]
		positions := q[header+packed : header+packed+ne*2]
		var frame int64
		if width == 4 {
			frame = int64(int32(binary.LittleEndian.Uint32(q[4:])))
		} else {
			frame = int64(binary.LittleEndian.Uint64(q[4:]))
		}

		if e = appendBudget(q[:header]); e != nil {
			return fail(e)
		}
		if e = appendBudget(positions); e != nil {
			return fail(e)
		}
		seen := make([]bool, nn)
		for j := 0; j < ne; j++ {
			ix := int(binary.LittleEndian.Uint16(positions[j*2:]))
			seen[ix] = true
			if e = put(alpPackedAt(bits, ix, bw)); e != nil {
				return fail(e)
			}
		}
		corrections := make([]byte, 0)
		count := 0
		for j := 0; j < nn; j++ {
			if seen[j] {
				continue
			}
			d := alpPackedAt(bits, j, bw)
			g := alpReplayGuess(r[j*width:], width, exponent, factor, frame, bw)
			if d != g {
				corrections = binary.AppendUvarint(corrections, uint64(j))
				corrections = binary.AppendUvarint(corrections, d)
				count++
			}
		}
		if e = put(uint64(count)); e != nil {
			return fail(e)
		}
		if e = appendBudget(corrections); e != nil {
			return fail(e)
		}
	}
	return raw, rec, nil
}
func alpReplayFromRecipe(rec, raw []byte, width, n, maxValues, maxOutput int) ([]byte, error) {
	fail := func(e error) ([]byte, error) { return nil, e }
	if width != 4 && width != 8 || n < 0 || n > maxValues || n > len(raw)/width || len(raw) != n*width || len(rec) < 7 || maxOutput < 7 || rec[0] != 0 || rec[1] != 0 || rec[2] < 3 || rec[2] > 15 || int64(int32(binary.LittleEndian.Uint32(rec[3:]))) != int64(n) {
		return fail(fmt.Errorf("ALP recipe header"))
	}
	vs := 1 << rec[2]
	cnt := 0
	if n > 0 {
		cnt = (n-1)/vs + 1
	}
	if cnt > (maxOutput-7)/4 {
		return fail(fmt.Errorf("ALP replay table budget"))
	}
	out := make([]byte, 7+cnt*4)
	copy(out, rec[:7])
	at := 7
	take := func(k int) ([]byte, error) {
		if k < 0 || k > len(rec)-at {
			return nil, fmt.Errorf("ALP recipe extent")
		}
		v := rec[at : at+k]
		at += k
		return v, nil
	}
	uv := func() (uint64, error) {
		v, k := binary.Uvarint(rec[at:])
		if k <= 0 {
			return 0, fmt.Errorf("ALP recipe varint")
		}
		at += k
		return v, nil
	}
	for i := 0; i < cnt; i++ {
		nn := min(vs, n-i*vs)
		r := raw[i*vs*width : (i*vs+nn)*width]
		h, e := take(5 + width)
		if e != nil {
			return fail(e)
		}
		exponent, factor, ne := int(h[0]), int(h[1]), int(binary.LittleEndian.Uint16(h[2:]))
		bw := int(h[4+width])
		maxe := 18
		if width == 4 {
			maxe = 10
		}
		if factor > exponent || exponent > maxe || ne > nn || bw > width*8 {
			return fail(fmt.Errorf("ALP recipe parameters"))
		}
		var frame int64
		if width == 4 {
			frame = int64(int32(binary.LittleEndian.Uint32(h[4:])))
		} else {
			frame = int64(binary.LittleEndian.Uint64(h[4:]))
		}
		maxDelta := uint64(math.MaxInt64) - uint64(frame)
		if width == 4 {
			maxDelta = uint64(int64(math.MaxInt32) - frame)
		}
		if bw < 64 {
			maxDelta = min(maxDelta, (uint64(1)<<uint(bw))-1)
		}
		pos, e := take(ne * 2)
		if e != nil {
			return fail(e)
		}
		deltas := make([]uint64, nn)
		seen := make([]bool, nn)
		for j := 0; j < ne; j++ {
			ix := int(binary.LittleEndian.Uint16(pos[j*2:]))
			if ix >= nn || seen[ix] {
				return fail(fmt.Errorf("ALP exception position"))
			}
			seen[ix] = true
			d, e := uv()
			if e != nil || d > maxDelta {
				return fail(fmt.Errorf("ALP exception delta"))
			}
			deltas[ix] = d
		}
		for j := range deltas {
			if !seen[j] {
				deltas[j] = min(maxDelta, alpReplayGuess(r[j*width:], width, exponent, factor, frame, bw))
			}
		}
		nc, e := uv()
		if e != nil || nc > uint64(nn-ne) {
			return fail(fmt.Errorf("ALP correction count"))
		}
		prev := -1
		for k := uint64(0); k < nc; k++ {
			ix, e := uv()
			if e != nil || ix >= uint64(nn) || int(ix) <= prev || seen[ix] {
				return fail(fmt.Errorf("ALP correction position"))
			}
			d, e := uv()
			if e != nil || d > maxDelta {
				return fail(fmt.Errorf("ALP correction delta"))
			}
			deltas[ix] = d
			prev = int(ix)
		}
		packed := (nn*bw + 7) / 8
		need := len(h) + packed + len(pos) + ne*width
		if need > maxOutput-len(out) || uint64(len(out)-7) > math.MaxUint32 {
			return fail(fmt.Errorf("ALP replay output budget"))
		}
		binary.LittleEndian.PutUint32(out[7+4*i:], uint32(len(out)-7))
		out = append(out, h...)
		z := len(out)
		out = append(out, make([]byte, packed)...)
		for j, d := range deltas {
			alpReplayPutBits(out[z:], j, bw, d)
		}
		out = append(out, pos...)
		for j := 0; j < ne; j++ {
			ix := int(binary.LittleEndian.Uint16(pos[2*j:]))
			out = append(out, r[ix*width:(ix+1)*width]...)
		}
	}
	if at != len(rec) {
		return fail(fmt.Errorf("ALP recipe trailing bytes"))
	}
	return out, nil
}
