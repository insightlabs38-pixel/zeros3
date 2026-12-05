// Compile this differential with a candidate containing the proxy option.
package main

import (
	"math"
	"math/rand"
	"testing"
)

func TestMA76KeyProxyScore(t *testing.T) {
	rr := rand.New(rand.NewSource(222019))
	for _, d := range []ncNumcoreDType{ncNumcoreDF32, ncNumcoreDF16, ncNumcoreDBF16} {
		for i := range 3072 {
			n := (i % 251) * d.Width()
			p, q := make([]byte, n), make([]byte, n)
			rr.Read(p)
			rr.Read(q)
			switch i % 4 {
			case 1:
				copy(q, p)
			case 2:
				for j := range q {
					if j&3 == 0 {
						q[j] = p[j] ^ 3
					} else {
						q[j] = p[j]
					}
				}
			case 3:
				clear(p)
			}
			w := ncNumcore_nrcProxy(d, ncNumcoreMakeResidual(ncNumcoreRKey, d.Width(), q, p), p)
			got := ncNumcore_keyProxy(d, q, p)
			if math.Float64bits(got) != math.Float64bits(w) {
				t.Fatalf("dtype %v case %d: %.17g != %.17g", d, i, got, w)
			}
		}
	}
}
