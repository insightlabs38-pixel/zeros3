package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"io"
	"math/bits"
	"sort"
)

type cmd struct {
	k    uint8
	l, o uint32
} // wire class, exact length, exact offset
var bad = errors.New("invalid command metadata")

func minForm(l uint32) uint8 {
	switch {
	case l <= 60:
		return 0
	case l <= 256:
		return 1
	case l <= 65536:
		return 2
	case l <= 1<<24:
		return 3
	}
	return 4
}
func form(c cmd) uint8 {
	if c.k == 0 {
		return minForm(c.l)
	}
	return c.k - 3
}
func isCopy(k uint8) bool { return k >= 1 && k <= 3 }
func dims(c cmd) (int, int) {
	if !isCopy(c.k) {
		return int(c.l), 1 + int(form(c)) + int(c.l)
	}
	return int(c.l), int([]uint8{0, 2, 3, 5}[c.k])
}
func uv(out []byte, x uint64) []byte { return binary.AppendUvarint(out, x) }

type reader struct {
	b   []byte
	bad bool
}

func (r *reader) u() uint64 {
	v, n := binary.Uvarint(r.b)
	if n <= 0 || n != max(1, (bits.Len64(v)+6)/7) {
		r.bad = true
		return 0
	}
	r.b = r.b[n:]
	return v
}
func (r *reader) take(n uint64) []byte {
	if n > uint64(len(r.b)) {
		r.bad = true
		return nil
	}
	a := r.b[:n]
	r.b = r.b[n:]
	return a
}
func canon(dst []byte, c cmd) []byte {
	dst = uv(dst, uint64(c.l)<<3|uint64(c.k))
	if isCopy(c.k) {
		dst = uv(dst, uint64(c.o))
	}
	return dst
}
func getCanon(p []byte, n int) ([]cmd, error) {
	if n < 0 || n > 1<<23 {
		return nil, bad
	}
	r := reader{b: p}
	o := make([]cmd, 0, min(len(p), n))
	for len(r.b) > 0 && !r.bad && len(o) < n {
		q := r.u()
		k := uint8(q & 7)
		l := q >> 3
		var off uint64
		if isCopy(k) {
			off = r.u()
		}
		if !valid(k, l, off) {
			return nil, bad
		}
		o = append(o, cmd{k, uint32(l), uint32(off)})
	}
	if r.bad || len(r.b) != 0 || len(o) != n {
		return nil, bad
	}
	return o, nil
}
func valid(k uint8, l, o uint64) bool {
	if l == 0 || l > 1<<32-1 || k > 7 {
		return false
	}
	switch k {
	case 0:
		return o == 0
	case 1:
		return o > 0 && o < 2048 && l >= 4 && l <= 11
	case 2:
		return o > 0 && o <= 65535 && l <= 64
	case 3:
		return o > 0 && o <= 1<<32-1 && l <= 64
	default:
		return o == 0 && k-3 > minForm(uint32(l))
	}
}
func set3(p []byte, i int, k uint8) {
	j := i * 3
	p[j/8] |= k << uint(j%8)
	if j%8 > 5 {
		p[j/8+1] |= k >> uint(8-j%8)
	}
}
func get3(p []byte, i int) uint8 {
	j := i * 3
	v := p[j/8] >> uint(j%8)
	if j%8 > 5 {
		v |= p[j/8+1] << uint(8-j%8)
	}
	return v & 7
}
func zz(d int64) uint64   { return uint64(d<<1) ^ uint64(d>>63) }
func unzz(v uint64) int64 { return int64(v>>1) ^ -int64(v&1) }
func toc(dst []byte, p ...[]byte) []byte {
	for _, a := range p {
		dst = uv(dst, uint64(len(a)))
	}
	for _, a := range p {
		dst = append(dst, a...)
	}
	return dst
}
func untoc(p []byte, n int) ([][]byte, error) {
	r := reader{b: p}
	l := make([]uint64, n)
	o := make([][]byte, n)
	for i := range l {
		l[i] = r.u()
	}
	for i, v := range l {
		o[i] = r.take(v)
	}
	if r.bad || len(r.b) != 0 {
		return nil, bad
	}
	return o, nil
}
func top16(cs []cmd) []uint32 {
	m := map[uint32]int{}
	for _, v := range cs {
		if isCopy(v.k) {
			m[v.o]++
		}
	}
	a := make([]uint32, 0, len(m))
	for v, n := range m {
		if n >= 3 {
			a = append(a, v)
		}
	}
	sort.Slice(a, func(i, j int) bool { return m[a[i]] > m[a[j]] || (m[a[i]] == m[a[j]] && a[i] < a[j]) })
	return a[:min(16, len(a))]
}
func enc(cs []cmd, m string) []byte {
	if m == "row" {
		o := make([]byte, 0, 2*len(cs))
		for _, v := range cs {
			o = canon(o, v)
		}
		return o
	}
	t := make([]byte, (len(cs)*3+7)/8)
	var l, o, extra []byte
	var conditional [5][]byte
	var prev [5]uint32
	var recent [4]uint32
	var rank []uint32
	if m == "rank" {
		rank = top16(cs)
		extra = append(extra, byte(len(rank)))
		for _, a := range rank {
			extra = uv(extra, uint64(a))
		}
	}
	for i, c := range cs {
		set3(t, i, c.k)
		if m == "len63" || m == "ctxdelta" {
			l = append(l, byte(min(c.l-1, 63)))
			if c.l >= 64 {
				extra = uv(extra, uint64(c.l-64))
			}
		} else {
			l = uv(l, uint64(c.l-1))
		}
		if !isCopy(c.k) {
			continue
		}
		switch m {
		case "cond", "cond-dist":
			j := lengthClass(c.l)
			u := uint64(c.o)
			if m == "cond-dist" {
				u = zz(int64(c.o) - int64(prev[j]))
				prev[j] = c.o
			}
			conditional[j] = uv(conditional[j], u)
		case "delta":
			o = uv(o, zz(int64(c.o)-int64(prev[0])))
			prev[0] = c.o
		case "ctxdelta":
			o = uv(o, zz(int64(c.o)-int64(prev[c.k])))
			prev[c.k] = c.o
		case "rep4":
			v := uint64(c.o) + 3
			for j, a := range recent {
				if a == c.o {
					v = uint64(j)
					copy(recent[1:j+1], recent[:j])
					recent[0] = c.o
					break
				}
			}
			if v >= 4 {
				copy(recent[1:], recent[:3])
				recent[0] = c.o
			}
			o = uv(o, v)
		case "rank":
			v := uint64(c.o) + uint64(len(rank)) - 1
			for i, a := range rank {
				if a == c.o {
					v = uint64(i)
					break
				}
			}
			o = uv(o, v)
		default:
			o = uv(o, uint64(c.o))
		}
	}
	if m == "cond" || m == "cond-dist" {
		o = toc(nil, conditional[0], conditional[1], conditional[2], conditional[3], conditional[4])
	}
	return toc(nil, t, l, o, extra)
}
func lengthClass(n uint32) int {
	switch {
	case n < 8:
		return 0
	case n < 16:
		return 1
	case n < 32:
		return 2
	case n < 64:
		return 3
	default:
		return 4
	}
}
func dec(p []byte, m string, n int) ([]cmd, error) {
	if m == "row" {
		return getCanon(p, n)
	}
	if n < 0 || n > 1<<23 {
		return nil, bad
	}
	v, e := untoc(p, 4)
	if e != nil || len(v[0]) != (n*3+7)/8 {
		return nil, bad
	}
	t := v[0]
	l, o, x := reader{b: v[1]}, reader{b: v[2]}, reader{b: v[3]}
	var prev [5]uint32
	var recent [4]uint32
	var rank []uint32
	var cond [5]reader
	if m == "cond" || m == "cond-dist" {
		x, e := untoc(o.b, 5)
		if e != nil {
			return nil, e
		}
		for i, b := range x {
			cond[i] = reader{b: b}
		}
		o.b = nil
	}
	if m == "rank" {
		q := x.take(1)
		if len(q) != 1 || q[0] > 16 {
			return nil, bad
		}
		for i := 0; i < int(q[0]); i++ {
			z := x.u()
			if z == 0 || z > 1<<32-1 {
				return nil, bad
			}
			rank = append(rank, uint32(z))
		}
	}
	cs := make([]cmd, 0, n)
	for i := 0; i < n; i++ {
		k := get3(t, i)
		var ln, off uint64
		if m == "len63" || m == "ctxdelta" {
			a := l.take(1)
			if len(a) != 1 || a[0] > 63 {
				return nil, bad
			}
			ln = uint64(a[0]) + 1
			if a[0] == 63 {
				v := x.u()
				if v > 1<<32-1-64 {
					return nil, bad
				}
				ln += v
			}
		} else {
			a := l.u()
			if a >= 1<<32-1 {
				return nil, bad
			}
			ln = a + 1
		}
		if isCopy(k) {
			var u uint64
			if m == "cond" || m == "cond-dist" {
				j := lengthClass(uint32(ln))
				u = cond[j].u()
				if cond[j].bad {
					return nil, bad
				}
			} else {
				u = o.u()
			}
			switch m {
			case "cond":
				off = u
			case "cond-dist":
				j := lengthClass(uint32(ln))
				if u > 2*(1<<32-1) {
					return nil, bad
				}
				off = uint64(int64(prev[j]) + unzz(u))
				prev[j] = uint32(off)
			case "delta", "ctxdelta":
				i := uint8(0)
				if m == "ctxdelta" {
					i = k
				}
				if u > 2*(1<<32-1) {
					return nil, bad
				}
				off = uint64(int64(prev[i]) + unzz(u))
				prev[i] = uint32(off)
			case "rep4":
				if u < 4 {
					off = uint64(recent[u])
					copy(recent[1:u+1], recent[:u])
					recent[0] = uint32(off)
				} else {
					off = u - 3
					copy(recent[1:], recent[:3])
					recent[0] = uint32(off)
				}
			case "rank":
				if u < uint64(len(rank)) {
					off = uint64(rank[u])
				} else {
					if u > 1<<33 {
						return nil, bad
					}
					off = u - uint64(len(rank)) + 1
				}
			default:
				off = u
			}
		}
		if l.bad || o.bad || x.bad || !valid(k, ln, off) {
			return nil, bad
		}
		cs = append(cs, cmd{k, uint32(ln), uint32(off)})
	}
	if x.bad || len(l.b)+len(o.b)+len(x.b) != 0 {
		return nil, bad
	}
	for _, r := range cond {
		if r.bad || len(r.b) != 0 {
			return nil, bad
		}
	}
	return cs, nil
}
func pack(p []byte, c string) []byte {
	switch c {
	case "raw":
		return bytes.Clone(p)
	case "z3":
		return zenc(p, 3)
	case "z9":
		return zenc(p, 9)
	}
	var b bytes.Buffer
	lv := 1
	if c == "d9" {
		lv = 9
	}
	w, e := flate.NewWriter(&b, lv)
	if e != nil {
		panic(e)
	}
	_, e = w.Write(p)
	if e != nil {
		panic(e)
	}
	if e = w.Close(); e != nil {
		panic(e)
	}
	return b.Bytes()
}
func unpack(p []byte, c string, n int) ([]byte, error) {
	if n < 0 || n > 1<<24 {
		return nil, bad
	}
	switch c {
	case "raw":
		if len(p) != n {
			return nil, bad
		}
		return p, nil
	case "z3", "z9":
		return zdec(p, n)
	}
	r := flate.NewReader(bytes.NewReader(p))
	defer r.Close()
	out, e := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if e != nil || len(out) != n {
		return nil, bad
	}
	return out, nil
}
