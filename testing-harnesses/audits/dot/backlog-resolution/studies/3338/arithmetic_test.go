package main

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

func rational3338(t vectorPlaneType, x uint64) *big.Rat {
	if t.kind != 'f' {
		z := new(big.Int).SetUint64(x)
		if t.kind == 'i' && x&(uint64(1)<<uint(t.width*8-1)) != 0 {
			z.Sub(z, new(big.Int).Lsh(big.NewInt(1), uint(t.width*8)))
		}
		return new(big.Rat).SetInt(z)
	}
	if t.width == 8 {
		return new(big.Rat).SetFloat64(math.Float64frombits(x))
	}
	if t.width == 4 {
		return new(big.Rat).SetFloat64(float64(math.Float32frombits(uint32(x))))
	}
	sign := x >> 15
	ex := (x >> 10) & 31
	f := x & 1023
	power := -24
	if ex != 0 {
		f += 1024
		power = int(ex) - 25
	}
	r := new(big.Rat).SetInt64(int64(f))
	if sign != 0 {
		r.Neg(r)
	}
	if power < 0 {
		return r.Quo(r, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(-power))))
	}
	return r.Mul(r, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(power))))
}
func dyadRat3338(a *exactDyadPQVector) *big.Rat {
	r := new(big.Rat).SetInt(a.mantissa())
	if a.exp < 0 {
		return r.Quo(r, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(-a.exp))))
	}
	return r.Mul(r, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(a.exp))))
}
func TestExactPlaneBound3338(t *testing.T) {
	r := rand.New(rand.NewSource(3338))
	cases := 0
	for _, kind := range vectorPlaneTypes {
		bits := kind.width * 8
		mask := uint64(1)<<uint(bits) - 1
		highs := []int{2, 4, 8, 12, 16, 24, 32}
		for _, high := range highs {
			if high >= bits {
				continue
			}
			n := 1600
			if bits == 8 {
				n = 65536
			}
			for i := 0; i < n; i++ {
				var x, q uint64
				if bits == 8 {
					x, q = uint64(i>>8), uint64(i&255)
				} else {
					x, q = r.Uint64()&mask, r.Uint64()&mask
				}
				if !kind.finite(x) || !kind.finite(q) {
					continue
				}
				code := kind.order(x) >> uint(bits-high)
				var lo, hi, exact exactDyadPQVector
				if e := vectorPlaneLower(&lo, kind, code, high, q); e != nil {
					t.Fatal(e)
				}
				if e := vectorPlaneUpper(&hi, kind, code, high, q); e != nil {
					t.Fatal(e)
				}
				vectorPlaneAddDiff(&exact, kind, x, q)
				if lo.cmp(&exact) > 0 || hi.cmp(&exact) < 0 {
					t.Fatal("bound not conservative", kind, high, x, q)
				}
				// Independent rational check for every float/wide pair and a deterministic
				// subsample of exhaustive byte pairs.
				if bits > 8 || i%257 == 0 {
					a, b := rational3338(kind, x), rational3338(kind, q)
					a.Sub(a, b)
					a.Mul(a, a)
					if a.Cmp(dyadRat3338(&exact)) != 0 || dyadRat3338(&lo).Cmp(a) > 0 || dyadRat3338(&hi).Cmp(a) < 0 {
						t.Fatal("rational exact bound", kind, high, x, q)
					}
				}
				cases++
			}
		}
	}
	// Every legal prefix containing finite max/min or signed zero must survive
	// even when adjacent to an IEEE infinity/NaN representation.
	for _, kind := range vectorPlaneTypes {
		if kind.kind != 'f' {
			continue
		}
		low, high := kind.domain()
		for _, v := range []uint64{kind.invert(low), kind.invert(high), 0, uint64(1) << uint(kind.width*8-1), 1} {
			for _, q := range []uint64{kind.invert(low), kind.invert(high), 0, 1} {
				code := kind.order(v) >> uint(kind.width*8-4)
				var l, u, x exactDyadPQVector
				if e := vectorPlaneLower(&l, kind, code, 4, q); e != nil {
					t.Fatal(e)
				}
				if e := vectorPlaneUpper(&u, kind, code, 4, q); e != nil {
					t.Fatal(e)
				}
				vectorPlaneAddDiff(&x, kind, v, q)
				if l.cmp(&x) > 0 || u.cmp(&x) < 0 {
					t.Fatal("extreme float bound", kind, v, q)
				}
			}
		}
	}
	t.Logf("%d exact conservative prefix interval pairs across all canonical types", cases)
}
