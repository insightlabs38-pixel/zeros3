package main

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"math/bits"
)

// Exact nonnegative integer times a power of two. Keep the common rapid
// 128-bit accumulator and promote only when alignment/addition requires it.
type exactDyadPQVector struct {
	hi, lo uint64
	exp    int
	init   bool
	large  *big.Int
}

func u128BigPQVector(h, l uint64) *big.Int {
	z := new(big.Int).SetUint64(h)
	z.Lsh(z, 64)
	return z.Or(z, new(big.Int).SetUint64(l))
}
func shift128PQVector(h, l uint64, n int) (uint64, uint64, bool) {
	if n == 0 {
		return h, l, false
	}
	if n >= 128 {
		return 0, 0, h|l != 0
	}
	if n >= 64 {
		if h != 0 || n > 64 && l>>(128-n) != 0 {
			return 0, 0, true
		}
		return l << (n - 64), 0, false
	}
	if h>>(64-n) != 0 {
		return 0, 0, true
	}
	return h<<n | l>>(64-n), l << n, false
}
func (a *exactDyadPQVector) add128(h, l uint64, e int) {
	if h|l == 0 {
		return
	}
	if !a.init {
		a.hi, a.lo, a.exp, a.init = h, l, e, true
		return
	}
	target := min(a.exp, e)
	if a.large != nil {
		if a.exp > target {
			a.large.Lsh(a.large, uint(a.exp-target))
		}
		b := u128BigPQVector(h, l)
		b.Lsh(b, uint(e-target))
		a.large.Add(a.large, b)
		a.exp = target
		return
	}
	ah, al, ov1 := shift128PQVector(a.hi, a.lo, a.exp-target)
	bh, bl, ov2 := shift128PQVector(h, l, e-target)
	if !ov1 && !ov2 {
		lo, c := bits.Add64(al, bl, 0)
		hi, carry := bits.Add64(ah, bh, c)
		if carry == 0 {
			a.hi, a.lo, a.exp = hi, lo, target
			return
		}
	}
	A := u128BigPQVector(a.hi, a.lo)
	A.Lsh(A, uint(a.exp-target))
	B := u128BigPQVector(h, l)
	B.Lsh(B, uint(e-target))
	a.large = A.Add(A, B)
	a.exp = target
}
func (a *exactDyadPQVector) addBig(z *big.Int, e int) {
	if z.Sign() == 0 {
		return
	}
	if z.BitLen() <= 128 {
		lo := z.Uint64()
		hi := new(big.Int).Rsh(new(big.Int).Set(z), 64).Uint64()
		a.add128(hi, lo, e)
		return
	}
	if !a.init {
		a.large = new(big.Int).Set(z)
		a.exp = e
		a.init = true
		return
	}
	target := min(a.exp, e)
	if a.large == nil {
		a.large = u128BigPQVector(a.hi, a.lo)
	}
	a.large.Lsh(a.large, uint(a.exp-target))
	v := new(big.Int).Lsh(new(big.Int).Set(z), uint(e-target))
	a.large.Add(a.large, v)
	a.exp = target
}
func (a *exactDyadPQVector) mantissa() *big.Int {
	if a.large != nil {
		return new(big.Int).Set(a.large)
	}
	return u128BigPQVector(a.hi, a.lo)
}
func (a *exactDyadPQVector) bitlen() int {
	if !a.init {
		return 0
	}
	if a.large != nil {
		return a.large.BitLen()
	}
	if a.hi != 0 {
		return 64 + bits.Len64(a.hi)
	}
	return bits.Len64(a.lo)
}
func cmpU128PQVector(ah, al, bh, bl uint64) int {
	if ah < bh || ah == bh && al < bl {
		return -1
	}
	if ah > bh || ah == bh && al > bl {
		return 1
	}
	return 0
}
func (a *exactDyadPQVector) cmp(b *exactDyadPQVector) int {
	al, bl := a.bitlen(), b.bitlen()
	if al == 0 || bl == 0 {
		return cmpU128PQVector(0, uint64(al), 0, uint64(bl))
	}
	at, bt := al+a.exp, bl+b.exp
	if at < bt {
		return -1
	}
	if at > bt {
		return 1
	}
	e := min(a.exp, b.exp)
	if a.large == nil && b.large == nil {
		ah, al, ao := shift128PQVector(a.hi, a.lo, a.exp-e)
		bh, bl, bo := shift128PQVector(b.hi, b.lo, b.exp-e)
		if !ao && !bo {
			return cmpU128PQVector(ah, al, bh, bl)
		}
	}
	x, y := a.mantissa(), b.mantissa()
	x.Lsh(x, uint(a.exp-e))
	y.Lsh(y, uint(b.exp-e))
	return x.Cmp(y)
}

// Exact signed-magnitude dyadic value decoded from source physical bits.
type sourceDyadPQVector struct {
	neg bool
	sig uint64
	exp int
}

func decodeDyadPQVector(v uint64, frac, exponent, bias uint) (sourceDyadPQVector, bool) {
	em := uint64(1)<<exponent - 1
	f := v & ((uint64(1) << frac) - 1)
	e := (v >> frac) & em
	x := sourceDyadPQVector{neg: v>>(frac+exponent) != 0}
	if e == em {
		return x, false
	}
	if e == 0 {
		x.sig = f
		x.exp = 1 - int(bias) - int(frac)
	} else {
		x.sig = (uint64(1) << frac) | f
		x.exp = int(e) - int(bias) - int(frac)
	}
	if x.sig == 0 {
		x.neg = false
		x.exp = 0
		return x, true
	}
	t := bits.TrailingZeros64(x.sig)
	x.sig >>= t
	x.exp += t
	return x, true
}
func (a *exactDyadPQVector) addDiff(x, y sourceDyadPQVector) {
	if x.sig == 0 && y.sig == 0 {
		return
	}
	if x.sig == 0 {
		x.exp = y.exp
	}
	if y.sig == 0 {
		y.exp = x.exp
	}
	e := min(x.exp, y.exp)
	sx, sy := x.exp-e, y.exp-e
	if sx < 64 && sy < 64 && x.sig <= ^uint64(0)>>sx && y.sig <= ^uint64(0)>>sy {
		u, v := x.sig<<sx, y.sig<<sy
		var d uint64
		var carry uint64
		if x.neg == y.neg {
			if u < v {
				d = v - u
			} else {
				d = u - v
			}
		} else {
			d, carry = bits.Add64(u, v, 0)
		}
		if carry == 0 {
			if d == 0 {
				return
			}
			t := bits.TrailingZeros64(d)
			d >>= t
			h, l := bits.Mul64(d, d)
			a.add128(h, l, 2*(e+t))
			return
		}
	}
	A := new(big.Int).SetUint64(x.sig)
	A.Lsh(A, uint(sx))
	if x.neg {
		A.Neg(A)
	}
	B := new(big.Int).SetUint64(y.sig)
	B.Lsh(B, uint(sy))
	if y.neg {
		B.Neg(B)
	}
	A.Sub(A, B)
	A.Mul(A, A)
	a.addBig(A, 2*e)
}
func (a *exactDyadPQVector) addUnsigned(u, v uint64) {
	if u < v {
		u, v = v, u
	}
	d := u - v
	h, l := bits.Mul64(d, d)
	a.add128(h, l, 0)
}
func (a *exactDyadPQVector) addSigned(u, v int64) {
	a.addUnsigned(uint64(u)^uint64(1)<<63, uint64(v)^uint64(1)<<63)
}

type vectorPlaneType struct {
	name  string
	width int
	kind  byte
}

var vectorPlaneTypes = []vectorPlaneType{{"uint8", 1, 'u'}, {"uint16", 2, 'u'}, {"uint32", 4, 'u'}, {"uint64", 8, 'u'}, {"int8", 1, 'i'}, {"int16", 2, 'i'}, {"int32", 4, 'i'}, {"int64", 8, 'i'}, {"float16", 2, 'f'}, {"float32", 4, 'f'}, {"float64", 8, 'f'}, {"boolean", 1, 'b'}}

type vectorPlaneBits struct {
	out     []byte
	pending byte
	used    uint
}

func (p *vectorPlaneBits) put(v uint64, n uint) {
	for n > 0 {
		k := min(n, 8-p.used)
		p.pending |= byte(v&((uint64(1)<<k)-1)) << p.used
		p.used += k
		v >>= k
		n -= k
		if p.used == 8 {
			p.out = append(p.out, p.pending)
			p.pending, p.used = 0, 0
		}
	}
}
func (p *vectorPlaneBits) finish() []byte {
	if p.used != 0 {
		p.out = append(p.out, p.pending)
		p.pending, p.used = 0, 0
	}
	return p.out
}

type vectorPlaneBitRead struct {
	buf  []byte
	at   int
	used uint
}

func (p *vectorPlaneBitRead) get(n uint) uint64 {
	var v uint64
	var pos uint
	for n > 0 {
		k := min(n, 8-p.used)
		v |= (uint64(p.buf[p.at]>>p.used) & ((uint64(1) << k) - 1)) << pos
		p.used += k
		pos += k
		n -= k
		if p.used == 8 {
			p.at++
			p.used = 0
		}
	}
	return v
}
func (p *vectorPlaneBitRead) canonical() bool {
	if p.used == 0 {
		return p.at == len(p.buf)
	}
	return p.at+1 == len(p.buf) && p.buf[p.at]>>p.used == 0
}
func vectorPlaneRaw(b []byte) uint64 {
	switch len(b) {
	case 1:
		return uint64(b[0])
	case 2:
		return uint64(binary.LittleEndian.Uint16(b))
	case 4:
		return uint64(binary.LittleEndian.Uint32(b))
	case 8:
		return binary.LittleEndian.Uint64(b)
	}
	panic("invalid vector plane width")
}
func vectorPlanePut(b []byte, x uint64) {
	switch len(b) {
	case 1:
		b[0] = byte(x)
	case 2:
		binary.LittleEndian.PutUint16(b, uint16(x))
	case 4:
		binary.LittleEndian.PutUint32(b, uint32(x))
	case 8:
		binary.LittleEndian.PutUint64(b, x)
	default:
		panic("invalid vector plane width")
	}
}
func (t vectorPlaneType) finite(v uint64) bool {
	if t.kind == 'b' {
		return v <= 1
	}
	if t.kind != 'f' {
		return true
	}
	switch t.width {
	case 2:
		return v&0x7c00 != 0x7c00
	case 4:
		return v&0x7f800000 != 0x7f800000
	case 8:
		return v&0x7ff0000000000000 != 0x7ff0000000000000
	}
	return false
}
func (t vectorPlaneType) order(x uint64) uint64 {
	if t.kind != 'f' && t.kind != 'i' {
		return x
	}
	sign := uint64(1) << uint(t.width*8-1)
	if t.kind == 'f' && x&sign != 0 {
		return (^x) & (sign<<1 - 1)
	}
	return x ^ sign
}
func (t vectorPlaneType) invert(x uint64) uint64 {
	if t.kind != 'f' && t.kind != 'i' {
		return x
	}
	sign := uint64(1) << uint(t.width*8-1)
	if t.kind == 'f' && x&sign == 0 {
		return (^x) & (sign<<1 - 1)
	}
	return x ^ sign
}

func (t vectorPlaneType) domain() (uint64, uint64) {
	if t.kind == 'b' {
		return 0, 1
	}
	if t.kind != 'f' {
		if t.width == 8 {
			return 0, ^uint64(0)
		}
		return 0, (uint64(1) << uint(t.width*8)) - 1
	}
	var hi uint64
	switch t.width {
	case 2:
		hi = 0x7bff
	case 4:
		hi = 0x7f7fffff
	case 8:
		hi = 0x7fefffffffffffff
	}
	sign := uint64(1) << uint(t.width*8-1)
	return t.order(hi | sign), t.order(hi)
}
func vectorPlaneAddDiff(a *exactDyadPQVector, t vectorPlaneType, x, y uint64) {
	if t.kind != 'f' {
		a.addUnsigned(t.order(x), t.order(y))
		return
	}
	var f, e, b uint
	switch t.width {
	case 2:
		f, e, b = 10, 5, 15
	case 4:
		f, e, b = 23, 8, 127
	case 8:
		f, e, b = 52, 11, 1023
	}
	u, _ := decodeDyadPQVector(x, f, e, b)
	v, _ := decodeDyadPQVector(y, f, e, b)
	a.addDiff(u, v)
}
func vectorPlaneInterval(t vectorPlaneType, code uint64, high int) (lo, hi uint64, e error) {
	if high <= 0 || high >= t.width*8 || code >= uint64(1)<<uint(high) {
		return 0, 0, fmt.Errorf("invalid vector plane prefix")
	}
	shift := uint(t.width*8 - high)
	lo = code << shift
	hi = lo | (uint64(1)<<shift - 1)
	minv, maxv := t.domain()
	lo = max(lo, minv)
	hi = min(hi, maxv)
	if lo > hi {
		return 0, 0, fmt.Errorf("nonfinite vector plane interval")
	}
	return
}
func vectorPlaneLower(a *exactDyadPQVector, t vectorPlaneType, code uint64, high int, q uint64) error {
	lo, hi, e := vectorPlaneInterval(t, code, high)
	if e != nil {
		return e
	}
	if !t.finite(q) {
		return fmt.Errorf("nonfinite query")
	}
	qv := t.order(q)
	if qv < lo {
		vectorPlaneAddDiff(a, t, q, t.invert(lo))
	} else if qv > hi {
		vectorPlaneAddDiff(a, t, q, t.invert(hi))
	}
	return nil
}
func vectorPlaneUpper(a *exactDyadPQVector, t vectorPlaneType, code uint64, high int, q uint64) error {
	lo, hi, e := vectorPlaneInterval(t, code, high)
	if e != nil {
		return e
	}
	if !t.finite(q) {
		return fmt.Errorf("nonfinite query")
	}
	var x, y exactDyadPQVector
	vectorPlaneAddDiff(&x, t, q, t.invert(lo))
	vectorPlaneAddDiff(&y, t, q, t.invert(hi))
	if x.cmp(&y) < 0 {
		x = y
	}
	a.addBig(x.mantissa(), x.exp)
	return nil
}
