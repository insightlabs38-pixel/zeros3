package main

import (
	"math/big"
	"math/bits"
)

// Exact nonnegative integer times a power of two. Keep the common rapid
// 128-bit accumulator and promote only when alignment/addition requires it.
type exactDyad3327 struct {
	hi, lo uint64
	exp    int
	init   bool
	large  *big.Int
}

func u128Big3327(h, l uint64) *big.Int {
	z := new(big.Int).SetUint64(h)
	z.Lsh(z, 64)
	return z.Or(z, new(big.Int).SetUint64(l))
}
func shift1283327(h, l uint64, n int) (uint64, uint64, bool) {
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
func (a *exactDyad3327) add128(h, l uint64, e int) {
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
		b := u128Big3327(h, l)
		b.Lsh(b, uint(e-target))
		a.large.Add(a.large, b)
		a.exp = target
		return
	}
	ah, al, ov1 := shift1283327(a.hi, a.lo, a.exp-target)
	bh, bl, ov2 := shift1283327(h, l, e-target)
	if !ov1 && !ov2 {
		lo, c := bits.Add64(al, bl, 0)
		hi, carry := bits.Add64(ah, bh, c)
		if carry == 0 {
			a.hi, a.lo, a.exp = hi, lo, target
			return
		}
	}
	A := u128Big3327(a.hi, a.lo)
	A.Lsh(A, uint(a.exp-target))
	B := u128Big3327(h, l)
	B.Lsh(B, uint(e-target))
	a.large = A.Add(A, B)
	a.exp = target
}
func (a *exactDyad3327) addBig(z *big.Int, e int) {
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
		a.large = u128Big3327(a.hi, a.lo)
	}
	a.large.Lsh(a.large, uint(a.exp-target))
	v := new(big.Int).Lsh(new(big.Int).Set(z), uint(e-target))
	a.large.Add(a.large, v)
	a.exp = target
}
func (a *exactDyad3327) mantissa() *big.Int {
	if a.large != nil {
		return new(big.Int).Set(a.large)
	}
	return u128Big3327(a.hi, a.lo)
}
func (a *exactDyad3327) bitlen() int {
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
func cmpU1283327(ah, al, bh, bl uint64) int {
	if ah < bh || ah == bh && al < bl {
		return -1
	}
	if ah > bh || ah == bh && al > bl {
		return 1
	}
	return 0
}
func (a *exactDyad3327) cmp(b *exactDyad3327) int {
	al, bl := a.bitlen(), b.bitlen()
	if al == 0 || bl == 0 {
		return cmpU1283327(0, uint64(al), 0, uint64(bl))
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
		ah, al, ao := shift1283327(a.hi, a.lo, a.exp-e)
		bh, bl, bo := shift1283327(b.hi, b.lo, b.exp-e)
		if !ao && !bo {
			return cmpU1283327(ah, al, bh, bl)
		}
	}
	x, y := a.mantissa(), b.mantissa()
	x.Lsh(x, uint(a.exp-e))
	y.Lsh(y, uint(b.exp-e))
	return x.Cmp(y)
}

// Exact signed-magnitude dyadic value decoded from source physical bits.
type sourceDyad3327 struct {
	neg bool
	sig uint64
	exp int
}

func decodeDyad3327(v uint64, frac, exponent, bias uint) (sourceDyad3327, bool) {
	em := uint64(1)<<exponent - 1
	f := v & ((uint64(1) << frac) - 1)
	e := (v >> frac) & em
	x := sourceDyad3327{neg: v>>(frac+exponent) != 0}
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
func (a *exactDyad3327) addDiff(x, y sourceDyad3327) {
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
func (a *exactDyad3327) addUnsigned(u, v uint64) {
	if u < v {
		u, v = v, u
	}
	d := u - v
	h, l := bits.Mul64(d, d)
	a.add128(h, l, 0)
}
func (a *exactDyad3327) addSigned(u, v int64) {
	a.addUnsigned(uint64(u)^uint64(1)<<63, uint64(v)^uint64(1)<<63)
}
