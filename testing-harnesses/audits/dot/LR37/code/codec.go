package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/bits"
)

const lr37RowCap = 1 << 17
const (
	lr37Fixed byte = iota
	lr37Shuffle
	lr37Xor
	lr37Dict
	lr37Scale
	lr37Varint
	lr37Adaptive
)
const lr37Prefix byte = 0x10

type lr37Row struct {
	key   [16]byte
	a, b  uint64
	whole byte
}
type lr37Reader struct {
	b   []byte
	bad bool
}

func (r *lr37Reader) take(n int) []byte {
	if r.bad || n < 0 || n > len(r.b) {
		r.bad = true
		return nil
	}
	v := r.b[:n]
	r.b = r.b[n:]
	return v
}
func (r *lr37Reader) byte() byte {
	p := r.take(1)
	if p == nil {
		return 0
	}
	return p[0]
}
func (r *lr37Reader) u() uint64 {
	if r.bad {
		return 0
	}
	v, n := binary.Uvarint(r.b)
	if n <= 0 {
		r.bad = true
		return 0
	}
	r.b = r.b[n:]
	return v
}
func (r *lr37Reader) count(maximum int) int {
	n := r.u()
	if n > uint64(maximum) {
		r.bad = true
		return 0
	}
	return int(n)
}
func (r *lr37Reader) word() uint64 {
	p := r.take(8)
	if p == nil {
		return 0
	}
	return binary.LittleEndian.Uint64(p)
}
func lr37OldRead(b []byte) ([]lr37Row, bool) {
	r := lr37Reader{b: b}
	n := r.count(lr37RowCap)
	if r.bad || n > len(r.b)/19 {
		return nil, false
	}
	rows := make([]lr37Row, n)
	for i := range rows {
		v := &rows[i]
		copy(v.key[:], r.take(16))
		v.a = r.u()
		v.b = r.u()
		f := r.u()
		if f > 1 {
			r.bad = true
		}
		v.whole = byte(f)
	}
	return rows, !r.bad && len(r.b) == 0
}
func lr37Old(rows []lr37Row) []byte {
	w := make([]byte, 0, 10+37*len(rows))
	w = binary.AppendUvarint(w, uint64(len(rows)))
	for _, r := range rows {
		w = append(w, r.key[:]...)
		w = binary.AppendUvarint(w, r.a)
		w = binary.AppendUvarint(w, r.b)
		w = append(w, r.whole)
	}
	return w
}
func lr37Pack(b []byte, cells []uint64, width int) []byte {
	if width == 0 {
		return b
	}
	if width == 64 {
		for _, v := range cells {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
		return b
	}
	var x uint64
	k := 0
	for _, v := range cells {
		left := width
		for left > 0 {
			part := min(left, 8-k)
			x |= (v & ((1 << part) - 1)) << k
			v >>= part
			left -= part
			k += part
			if k == 8 {
				b = append(b, byte(x))
				x, k = 0, 0
			}
		}
	}
	if k != 0 {
		b = append(b, byte(x))
	}
	return b
}
func lr37Unpack(r *lr37Reader, cells []uint64, width int) {
	if width == 0 {
		clear(cells)
		return
	}
	if width < 0 || width > 64 {
		r.bad = true
		return
	}
	p := r.take((len(cells)*width + 7) / 8)
	if p == nil {
		return
	}
	if width == 64 {
		for i := range cells {
			cells[i] = binary.LittleEndian.Uint64(p[i*8:])
		}
		return
	}
	at, k := 0, 0
	for i := range cells {
		var x uint64
		for off := 0; off < width; {
			part := min(width-off, 8-k)
			x |= uint64((p[at]>>k)&byte((1<<part)-1)) << off
			k += part
			off += part
			if k == 8 {
				at++
				k = 0
			}
		}
		cells[i] = x
	}
	if k > 0 && p[len(p)-1]>>k != 0 {
		r.bad = true
	}
}

var lr37Scales = [...]float64{1, 10, 100, 1000, 10000, 100000, 1000000}

func lr37Integer(v uint64, p float64) (int64, bool) {
	f := math.Float64frombits(v)
	y := math.Round(f * p)
	if !(y >= -(1<<52) && y <= 1<<52) {
		return 0, false
	}
	x := int64(y)
	return x, math.Float64bits(float64(x)/p) == v
}
func lr37ScaleChoice(c []uint64) int {
	pidx := -1
	score := len(c) * 64
	for index, p := range lr37Scales {
		var lo, hi int64
		ng, ne := 0, 0
		for _, v := range c {
			x, ok := lr37Integer(v, p)
			if !ok {
				ne++
				continue
			}
			if ng == 0 {
				lo, hi = x, x
			} else {
				lo, hi = min(lo, x), max(hi, x)
			}
			ng++
		}
		if ng == 0 {
			continue
		}
		s := 79 + len(c) + ng*bits.Len64(uint64(hi-lo)) + ne*64
		if s < score {
			pidx, score = index, s
		}
	}
	return pidx
}
func lr37EncodeScale(b []byte, c []uint64) []byte {
	for len(c) > 0 {
		m := min(len(c), 128)
		block := c[:m]
		c = c[m:]
		idx := lr37ScaleChoice(block[:min(m, 24)])
		if idx < 0 {
			b = append(b, 255)
			for _, v := range block {
				b = binary.LittleEndian.AppendUint64(b, v)
			}
			continue
		}
		var integers [128]int64
		var packed [128]uint64
		var exc [128]uint64
		var flag [16]byte
		var lo, hi int64
		g, e := 0, 0
		for i, v := range block {
			x, ok := lr37Integer(v, lr37Scales[idx])
			if !ok {
				flag[i/8] |= 1 << uint(i%8)
				exc[e] = v
				e++
				continue
			}
			if g == 0 {
				lo, hi = x, x
			} else {
				lo, hi = min(lo, x), max(hi, x)
			}
			integers[g] = x
			g++
		}
		w := bits.Len64(uint64(hi - lo))
		nf := (m + 7) / 8
		if g == 0 || 11+nf+(w*g+7)/8+8*e >= 8*m {
			b = append(b, 255)
			for _, v := range block {
				b = binary.LittleEndian.AppendUint64(b, v)
			}
			continue
		}
		b = append(b, byte(idx), byte(w))
		b = binary.AppendVarint(b, lo)
		b = append(b, flag[:nf]...)
		for i, x := range integers[:g] {
			packed[i] = uint64(x - lo)
		}
		b = lr37Pack(b, packed[:g], w)
		for _, v := range exc[:e] {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
	}
	return b
}
func lr37DecodeScale(r *lr37Reader, d []uint64) {
	for len(d) > 0 && !r.bad {
		m := min(len(d), 128)
		block := d[:m]
		d = d[m:]
		idx := r.byte()
		if idx == 255 {
			for i := range block {
				block[i] = r.word()
			}
			continue
		}
		w := int(r.byte())
		lo, n := binary.Varint(r.b)
		if int(idx) >= len(lr37Scales) || w > 54 || n <= 0 || lo < -(1<<52) || lo > 1<<52 {
			r.bad = true
			return
		}
		r.take(n)
		flag := r.take((m + 7) / 8)
		if flag == nil {
			return
		}
		if m%8 != 0 && flag[len(flag)-1]>>uint(m%8) != 0 {
			r.bad = true
			return
		}
		ne := 0
		for _, f := range flag {
			ne += bits.OnesCount8(f)
		}
		var p [128]uint64
		lr37Unpack(r, p[:m-ne], w)
		g := 0
		for i := range block {
			if flag[i/8]&(1<<uint(i%8)) != 0 {
				block[i] = r.word()
				continue
			}
			if p[g] > 1<<53 || lo+int64(p[g]) > 1<<52 {
				r.bad = true
				return
			}
			block[i] = math.Float64bits(float64(lo+int64(p[g])) / lr37Scales[idx])
			g++
		}
	}
}
func lr37EncodeColumn(b []byte, c []uint64, mode byte) []byte {
	switch mode {
	case lr37Fixed:
		for _, v := range c {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
	case lr37Varint:
		for _, v := range c {
			b = binary.AppendUvarint(b, v)
		}
	case lr37Shuffle:
		for k := 0; k < 64; k += 8 {
			for _, v := range c {
				b = append(b, byte(v>>k))
			}
		}
	case lr37Xor:
		var prev uint64
		for _, v := range c {
			b = binary.AppendUvarint(b, v^prev)
			prev = v
		}
	case lr37Dict:
		if len(c) == 0 {
			return append(b, 0)
		}
		index := make(map[uint64]uint64)
		var values [256]uint64
		for _, v := range c {
			if _, ok := index[v]; !ok {
				j := len(index)
				if j == len(values) {
					return lr37EncodeColumn(append(b, 0), c, lr37Shuffle)
				}
				index[v] = uint64(j)
				values[j] = v
			}
		}
		w := bits.Len(uint(len(index) - 1))
		if 3+8*len(index)+(w*len(c)+7)/8 >= 8*len(c) {
			return lr37EncodeColumn(append(b, 0), c, lr37Shuffle)
		}
		b = binary.AppendUvarint(b, uint64(len(index)))
		for _, v := range values[:len(index)] {
			b = binary.LittleEndian.AppendUint64(b, v)
		}
		idx := make([]uint64, len(c))
		for i, v := range c {
			idx[i] = index[v]
		}
		b = lr37Pack(b, idx, w)
	case lr37Scale:
		b = lr37EncodeScale(b, c)
	case lr37Adaptive:
		sample := c[:min(len(c), 64)]
		var probe [1024]byte
		best, lowest := byte(lr37Shuffle), len(sample)*8
		for _, cand := range []byte{lr37Dict, lr37Scale, lr37Xor, lr37Varint} {
			n := len(lr37EncodeColumn(probe[:0], sample, cand))
			if n+1 < lowest {
				best, lowest = cand, n
			}
		}
		b = lr37EncodeColumn(append(b, best), c, best)

	}
	return b
}
func lr37DecodeColumn(r *lr37Reader, c []uint64, mode byte) {
	switch mode {
	case lr37Fixed:
		for i := range c {
			c[i] = r.word()
		}
	case lr37Varint:
		for i := range c {
			c[i] = r.u()
		}
	case lr37Shuffle:
		for k := 0; k < 64; k += 8 {
			p := r.take(len(c))
			if p == nil {
				return
			}
			for i, v := range p {
				c[i] |= uint64(v) << k
			}
		}
	case lr37Xor:
		var p uint64
		for i := range c {
			p ^= r.u()
			c[i] = p
		}
	case lr37Dict:
		n := r.count(256)
		if n == 0 {
			lr37DecodeColumn(r, c, lr37Shuffle)
			return
		}
		if n > len(c) {
			r.bad = true
			return
		}
		var dict [256]uint64
		for i := range n {
			dict[i] = r.word()
		}
		lr37Unpack(r, c, bits.Len(uint(n-1)))
		for i, x := range c {
			if x >= uint64(n) {
				r.bad = true
				return
			}
			c[i] = dict[x]
		}
	case lr37Scale:
		lr37DecodeScale(r, c)
	case lr37Adaptive:
		next := r.byte()
		if next > lr37Varint {
			r.bad = true
			return
		}
		lr37DecodeColumn(r, c, next)

	default:
		r.bad = true
	}
}

var lr37Magic = []byte{0, 'R', '3'}

func lr37Encode(rows []lr37Row, mode byte) []byte {
	n := len(rows)
	b := make([]byte, 0, 5+33*n)
	b = append(b, lr37Magic...)
	b = append(b, mode)
	b = binary.AppendUvarint(b, uint64(n))
	var prev [16]byte
	for _, v := range rows {
		k := 0
		if mode&lr37Prefix != 0 {
			for k < 16 && prev[k] == v.key[k] {
				k++
			}
			b = append(b, byte(k))
			prev = v.key
		}
		b = append(b, v.key[k:]...)
	}
	flags := len(b)
	b = append(b, make([]byte, (n+7)/8)...)
	a, c := make([]uint64, n), make([]uint64, n)
	for i, v := range rows {
		b[flags+i/8] |= v.whole << uint(i%8)
		a[i], c[i] = v.a, v.b
	}
	b = lr37EncodeColumn(b, a, mode&^lr37Prefix)
	return lr37EncodeColumn(b, c, mode&^lr37Prefix)
}
func lr37Decode(b []byte) ([]lr37Row, bool) {
	if !bytes.HasPrefix(b, lr37Magic) {
		return lr37OldRead(b)
	}
	r := lr37Reader{b: b[len(lr37Magic):]}
	mode := r.byte()
	if mode&^lr37Prefix > lr37Adaptive {
		return nil, false
	}
	n := r.count(lr37RowCap)
	kmin := 16
	if mode&lr37Prefix != 0 {
		kmin = 1
	}
	if r.bad || n > len(r.b)/kmin {
		return nil, false
	}
	rows := make([]lr37Row, n)
	var prev [16]byte
	for i := range rows {
		k := 0
		if mode&lr37Prefix != 0 {
			k = int(r.byte())
			if k > 16 {
				return nil, false
			}
			copy(rows[i].key[:k], prev[:k])
		}
		copy(rows[i].key[k:], r.take(16-k))
		prev = rows[i].key
		if r.bad {
			return nil, false
		}
	}
	f := r.take((n + 7) / 8)
	if r.bad || n%8 != 0 && f[len(f)-1]>>uint(n%8) != 0 {
		return nil, false
	}
	a, c := make([]uint64, n), make([]uint64, n)
	lr37DecodeColumn(&r, a, mode&^lr37Prefix)
	lr37DecodeColumn(&r, c, mode&^lr37Prefix)
	for i := range rows {
		rows[i].whole = f[i/8] >> uint(i%8) & 1
		rows[i].a = a[i]
		rows[i].b = c[i]
	}
	return rows, !r.bad && len(r.b) == 0
}
