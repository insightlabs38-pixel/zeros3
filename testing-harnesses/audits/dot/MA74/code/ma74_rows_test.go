package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func BenchmarkMA74NativeQuant(b *testing.B) {
	r := rand.New(rand.NewPCG(74, 9189))
	const npr = 1024
	x := make([]float32, 16*npr)
	qw := make([]float32, npr)
	for i := range x {
		x[i] = float32(.05 * r.NormFloat64())
	}
	for i := range qw {
		qw[i] = float32(math.Exp(r.NormFloat64()))
	}
	for _, typ := range []ncQcoreType{ncQcoreIQ4_NL, ncQcoreIQ4_XS, ncQcoreIQ3_S, ncQcoreQ4_K, ncQcoreQ8_0} {
		for _, ar := range []ncQcoreArith{ncQcoreStrict, ncQcoreGCCFMA} {
			if ar == ncQcoreGCCFMA && !ncQcore_fusedPath(typ, true) {
				continue
			}
			b.Run(fmt.Sprintf("%s/%d", typ, ar), func(b *testing.B) {
				n, e := ncQcoreOutLen(typ, len(x), npr)
				if e != nil {
					b.Fatal(e)
				}
				data := make([]byte, n)
				if e := ncQcoreQuantize(data, typ, x, npr, qw, ar); e != nil {
					b.Fatal(e)
				}
				b.SetBytes(4 * int64(len(x)))
				b.ReportAllocs()
				for b.Loop() {
					if e := ncQcoreQuantize(data, typ, x, npr, qw, ar); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}

func BenchmarkMA74KWeightedAffected(b *testing.B) {
	const cols = 512
	rng := rand.New(rand.NewPCG(41, 74))
	x := make([]float32, 32*cols)
	q := make([]float32, cols)
	for i := range x {
		x[i] = float32(rng.NormFloat64())
	}
	for i := range q {
		q[i] = float32(math.Exp(rng.NormFloat64()))
	}
	for _, t := range []ncQcoreType{ncQcoreQ3_K, ncQcoreQ6_K, ncQcoreQ4_0, ncQcoreQ5_0} {
		for i, w := range [][]float32{nil, q} {
			b.Run(fmt.Sprintf("%s/%d", t, i), func(b *testing.B) {
				n, e := ncQcoreOutLen(t, len(x), cols)
				if e != nil {
					b.Fatal(e)
				}
				y := make([]byte, n)
				b.ReportAllocs()
				b.SetBytes(4 * int64(len(x)))
				for b.Loop() {
					if e := ncQcoreQuantize(y, t, x, cols, w, ncQcoreStrict); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
