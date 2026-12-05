// This differential needs the quant-leaders candidate.
package main

import (
	"fmt"
	"os"
	"reflect"
	"testing"
)

func ma76Winners(x []int64) (best int64, winners []int) {
	best = -1
	for i, n := range x {
		if n < 0 {
			continue
		}
		if n > best {
			best = n
			winners = winners[:0]
		}
		if n == best {
			winners = append(winners, i)
		}
	}
	return
}

func TestMA76BoundedLeaderScores(t *testing.T) {
	for _, q := range []ncNumcoreDType{ncNumcoreDQ4_0, ncNumcoreDQ5_0, ncNumcoreDQ4_1, ncNumcoreDQ5_1, ncNumcoreDQ8_0} {
		for _, dt := range []ncNumcoreDType{ncNumcoreDF32, ncNumcoreDBF16, ncNumcoreDF16} {
			for _, miss := range []bool{false, true} {
				e := ma76Quant(t, q, 32, 2, 2, dt, miss)
				tt := &e.lay.T[0]
				_, _, _, n, cols, rows, _ := ncNumcore_qgeom(tt)
				vs := e.quantVariants(0, tt, n, cols)
				for _, s := range []int64{7, 8, 15, rows} {
					x, xb, err := e.quantCounts(tt, vs, s, false)
					if err != nil {
						t.Fatal(err)
					}
					z, zb, err := e.quantCounts(tt, vs, s, true)
					if err != nil {
						t.Fatal(err)
					}
					a, i := ma76Winners(x)
					b, j := ma76Winners(z)
					if xb != zb || a != b || !reflect.DeepEqual(i, j) {
						t.Fatalf("%v/%v rows=%d miss=%v: %v vs %v", q, dt, s, miss, x, z)
					}
					for k, v := range z {
						if v >= 0 && v != x[k] {
							t.Fatalf("retained bound=%d want=%d", v, x[k])
						}
					}
				}
			}
		}
	}
}

func BenchmarkMA76QuantLeaders(b *testing.B) {
	for _, co := range []struct {
		mode                 string
		miss                 bool
		rows, weights, bases int
	}{
		{"near-many", false, 96, 5, 2},
		{"near-one", false, 96, 0, 1},
		{"negative-many", true, 96, 5, 2},
	} {
		e := ma76Quant(b, ncNumcoreDQ4_0, co.rows, co.weights, co.bases, ncNumcoreDF32, co.miss)
		t := &e.lay.T[0]
		_, _, _, n, cols, rows, _ := ncNumcore_qgeom(t)
		v := e.quantVariants(0, t, n, cols)
		con := os.Getenv("MA76_QORDER")
		modes := []bool{false, true}
		if con == "reverse" {
			modes[0], modes[1] = true, false
		}
		for _, cut := range modes {
			b.Run(fmt.Sprintf("%s/%v", co.mode, cut), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, _, err := e.quantCounts(t, v, rows, cut); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
