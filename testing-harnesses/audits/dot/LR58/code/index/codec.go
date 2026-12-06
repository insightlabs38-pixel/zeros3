package main

import (
	"encoding/binary"
	"errors"
	"math/bits"
)

var errIndex = errors.New("invalid authenticated index")

type pair struct{ span, records uint64 }

var methods = []string{"fixed", "uvar", "for", "ef", "affine", "best"}

func uv(b []byte, x uint64) []byte { return binary.AppendUvarint(b, x) }

type rdr struct {
	p   []byte
	bad bool
}

func (r *rdr) u() uint64 {
	v, n := binary.Uvarint(r.p)
	if n <= 0 || n != max(1, (bits.Len64(v)+6)/7) {
		r.bad = true
		return 0
	}
	r.p = r.p[n:]
	return v
}
func (r *rdr) take(n uint64) []byte {
	if n > uint64(len(r.p)) {
		r.bad = true
		return nil
	}
	v := r.p[:n]
	r.p = r.p[n:]
	return v
}
func bitsPack(out []byte, u []uint64, w int) []byte {
	if w == 0 {
		return out
	}
	n := (len(u)*w + 7) / 8
	i := len(out)
	out = append(out, make([]byte, n)...)
	for j, v := range u {
		k := j * w
		left := w
		for left > 0 {
			t := min(left, 8-k%8)
			out[i+k/8] |= byte(v&uint64((1<<t)-1)) << uint(k%8)
			v >>= uint(t)
			k += t
			left -= t
		}
	}
	return out
}
func bitsUnpack(p []byte, n, w int) ([]uint64, error) {
	if n < 0 || n > 1<<22 || w < 0 || w > 32 || len(p) != (n*w+7)/8 {
		return nil, errIndex
	}
	out := make([]uint64, n)
	if w == 0 {
		return out, nil
	}
	for j := range out {
		k := j * w
		left := w
		shift := 0
		for left > 0 {
			i := min(left, 8-k%8)
			out[j] |= uint64((p[k/8]>>uint(k%8))&byte((1<<i)-1)) << uint(shift)
			left -= i
			k += i
			shift += i
		}
	}
	return out, nil
}

func prefix(s []uint64) ([]uint64, uint64) {
	p := make([]uint64, len(s))
	var x uint64
	for i, n := range s {
		x += n
		p[i] = x
	}
	return p, x
}
func putEF(x []uint64) []byte {
	if len(x) == 0 {
		return []byte{0, 0, 0}
	}
	p, last := prefix(x)
	rat := last / uint64(len(p))
	l := max(0, bits.Len64(rat)-1)
	high := make([]byte, ((int(last>>uint(l))+len(p))+7)/8)
	low := make([]uint64, len(p))
	mask := uint64(1<<uint(l)) - 1
	for i, v := range p {
		u := int(v>>uint(l)) + i
		high[u/8] |= 1 << uint(u%8)
		low[i] = v & mask
	}
	out := uv([]byte{byte(l)}, last)
	out = uv(out, uint64(len(high)))
	out = append(out, high...)
	return bitsPack(out, low, l)
}
func getEF(r *rdr, n int) ([]uint64, error) {
	b := r.take(1)
	if len(b) != 1 || b[0] > 31 {
		return nil, errIndex
	}
	l := int(b[0])
	last := r.u()
	h := r.u()
	if last > 1<<32-1 || h != ((last>>uint(l))+uint64(n)+7)/8 {
		return nil, errIndex
	}
	high := r.take(h)
	low, err := bitsUnpack(r.take(uint64((n*l+7)/8)), n, l)
	if r.bad || err != nil {
		return nil, errIndex
	}
	vals := make([]uint64, n)
	i := 0
	var before uint64
	for j, h := range high {
		for h != 0 {
			z := 8*j + bits.TrailingZeros8(h)
			h &= h - 1
			if i >= n || z < i {
				return nil, errIndex
			}
			v := uint64(z-i)<<uint(l) | low[i]
			if v < before || v > last {
				return nil, errIndex
			}
			vals[i] = v - before
			before = v
			i++
		}
	}
	if i != n || before != last {
		return nil, errIndex
	}
	return vals, nil
}

func putFOR(a []uint64) []byte {
	if len(a) == 0 {
		return []byte{0, 0}
	}
	low, high := a[0], a[0]
	for _, v := range a {
		low = min(v, low)
		high = max(v, high)
	}
	l := bits.Len64(high - low)
	x := make([]uint64, len(a))
	for i, v := range a {
		x[i] = v - low
	}
	return bitsPack(uv([]byte{byte(l)}, low), x, l)
}
func getFOR(r *rdr, n int) ([]uint64, error) {
	h := r.take(1)
	if len(h) != 1 || h[0] > 32 {
		return nil, errIndex
	}
	l := int(h[0])
	minimum := r.u()
	x, e := bitsUnpack(r.take(uint64((n*l+7)/8)), n, l)
	if r.bad || e != nil || minimum > 1<<32-1 {
		return nil, errIndex
	}
	for i, v := range x {
		x[i] = v + minimum
		if x[i] > 1<<32-1 {
			return nil, errIndex
		}
	}
	return x, nil
}
func putAffine(a []uint64) []byte {
	if len(a) == 0 {
		return []byte{0}
	}
	p, last := prefix(a)
	slope := int64(last / uint64(len(a)))
	o := uv(nil, uint64(slope))
	for i, v := range p {
		delta := int64(v) - slope*int64(i+1)
		o = uv(o, uint64(delta<<1)^uint64(delta>>63))
	}
	return o
}
func getAffine(r *rdr, n int) ([]uint64, error) {
	slope := r.u()
	if slope > 1<<32-1 {
		return nil, errIndex
	}
	x := make([]uint64, n)
	var last int64
	for i := range x {
		u := r.u()
		if u > 1<<34 {
			return nil, errIndex
		}
		v := int64(slope)*int64(i+1) + (int64(u>>1) ^ -int64(u&1))
		if v < last || v > 1<<32-1 {
			return nil, errIndex
		}
		x[i] = uint64(v - last)
		last = v
	}
	if r.bad {
		return nil, errIndex
	}
	return x, nil
}

func encode(p []pair, mode int) []byte {
	var o []byte
	switch mode {
	case 0:
		o = make([]byte, 0, 8*len(p))
		for _, v := range p {
			o = binary.LittleEndian.AppendUint32(o, uint32(v.span))
			o = binary.LittleEndian.AppendUint32(o, uint32(v.records))
		}
	case 1:
		for _, v := range p {
			o = uv(o, v.span)
			o = uv(o, v.records)
		}
	case 2, 3, 4:
		x := make([]uint64, len(p))
		y := make([]uint64, len(p))
		for i, v := range p {
			x[i] = v.span
			y[i] = v.records
		}
		put := []func([]uint64) []byte{putFOR, putEF, putAffine}[mode-2]
		return append(put(x), put(y)...)
	default:
		panic("mode")
	}
	return o
}
func decode(p []byte, n, mode int) ([]pair, error) {
	if n < 0 || n > 1<<19 {
		return nil, errIndex
	}
	r := rdr{p: p}
	x := make([]pair, n)
	switch mode {
	case 0:
		if len(p) != 8*n {
			return nil, errIndex
		}
		for i := range x {
			x[i] = pair{uint64(binary.LittleEndian.Uint32(p[8*i:])), uint64(binary.LittleEndian.Uint32(p[8*i+4:]))}
		}
		return x, nil
	case 1:
		for i := range x {
			x[i] = pair{r.u(), r.u()}
		}
	case 2, 3, 4:
		get := []func(*rdr, int) ([]uint64, error){getFOR, getEF, getAffine}[mode-2]
		a, e := get(&r, n)
		if e != nil {
			return nil, e
		}
		b, e := get(&r, n)
		if e != nil {
			return nil, e
		}
		for i := range x {
			x[i] = pair{a[i], b[i]}
		}
	default:
		return nil, errIndex
	}
	if r.bad || len(r.p) != 0 {
		return nil, errIndex
	}
	return x, nil
}
