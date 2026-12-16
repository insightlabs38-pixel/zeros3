package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
	"time"
)

func offsetRep4522(count int, mix bool) *repObject {
	r := &repObject{Kind: repKindConcat}
	for i := 0; i < count; i++ {
		n := int64(17 + (i*977)%14077)
		if i%43 == 0 {
			n = 0
		}
		m := repMember{Role: repStored, Size: n, SHA: sha256.Sum256([]byte(fmt.Sprint(i)))}
		if mix && i%29 == 17 {
			m.Role = repDerived
			m.Child = sha256.Sum256([]byte("shape-only fixture"))
		}
		r.Members = append(r.Members, m)
		r.Size += n
	}
	return r
}
func offsetOld4522(r *repObject, off, end int64) bool {
	pos := int64(0)
	for i := range r.Members {
		m := &r.Members[i]
		if pos < end && pos+m.Size > off && m.Role != repStored {
			return false
		}
		pos += m.Size
	}
	return true
}
func TestMA4522MembershipIntervals(t *testing.T) {
	for _, n := range []int{0, 1, 31, 32, 255, 256, 801, 7891} {
		for _, mix := range []bool{false, true} {
			x := offsetRep4522(n, mix)
			wire, e := x.marshal()
			ok4494(t, e)
			y, e := unmarshalRep(wire, repProdLimits)
			ok4494(t, e)
			ywire, e := y.marshal()
			ok4494(t, e)
			if string(ywire) != string(wire) {
				t.Fatal("wire changed", n, mix)
			}
			var bounds []int64
			var off int64
			for i, p := range y.Members {
				if i%31 == 0 {
					bounds = append(bounds, off)
				}
				off += p.Size
			}
			src := rand.New(rand.NewSource(int64(n + 132)))
			bounds = append(bounds, 0, y.Size)
			for i := 0; i < 1024; i++ {
				bounds = append(bounds, src.Int63n(y.Size+1))
			}
			for i, a := range bounds {
				b := min(y.Size, a+int64(i%32771))
				if i%13 == 0 {
					b = y.Size
				}
				if got, w := concatRangeSupported(y, a, b), offsetOld4522(x, a, b); got != w {
					t.Fatal("compatibility predicate", n, mix, a, b, got, w)
				}
				k, p := repConcatStart(y, a)
				if k < 0 || k > len(y.Members) || p > a {
					t.Fatal("invalid checkpoint", k, p, a)
				}
			}
			if (n >= 256) != (len(y.concatStarts) > 0) {
				t.Fatal("index guard", n)
			}
			t.Logf("MA4522 fixture=%d mix=%t retained_offsets=%d", n, mix, 8*cap(y.concatStarts))
		}
	}
}

var ma4522Sink bool

func TestMA4522Kernel(t *testing.T) {
	for _, n := range []int{64, 512, 8192} {
		x := offsetRep4522(n, false)
		w, e := x.marshal()
		ok4494(t, e)
		y, e := unmarshalRep(w, repProdLimits)
		ok4494(t, e)
		for _, rank := range []int{1, 50, 99} {
			a := y.Size * int64(rank) / 100
			for trial := 0; trial < 7; trial++ {
				var cost [2]int64
				for _, arm := range []int{trial & 1, 1 - (trial & 1)} {
					start := time.Now()
					z := true
					for i := 0; i < 12000; i++ {
						if arm == 0 {
							z = z && offsetOld4522(x, a, a+64)
						} else {
							z = z && concatRangeSupported(y, a, a+64)
						}
					}
					ma4522Sink = z
					cost[arm] = time.Since(start).Nanoseconds()
				}
				t.Logf("MA4522 kernel members=%d rank=%d trial=%d stock_ns=%d indexed_ns=%d", n, rank, trial, cost[0], cost[1])
			}
		}
	}
}
