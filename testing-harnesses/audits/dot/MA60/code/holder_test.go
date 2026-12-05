package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestMA60HolderKeyExact(t *testing.T) {
	r := rand.New(rand.NewPCG(6019, 34709))
	vals := [][]int32{nil, {}, {0}, {1, 100}, {1, 2}, {0, math.MinInt32, math.MaxInt32}, {-12, -110, 9}}
	for i := 0; i < 1500; i++ {
		n := r.IntN(65)
		a := make([]int32, n)
		for j := range a {
			a[j] = int32(r.IntN(1<<12) * r.IntN(1<<10))
		}
		vals = append(vals, a)
	}
	d, s := make([]string, len(vals)), make([]string, len(vals))
	for i, v := range vals {
		d[i], s[i] = fmt.Sprint(v), rgHolderKey(v)
		if d[i] != s[i] {
			t.Fatalf("exact key mismatch %q %q", d[i], s[i])
		}
	}
	slices.Sort(d)
	slices.Sort(s)
	if !slices.Equal(d, s) {
		t.Fatal("first improving group's order might change")
	}
}
func BenchmarkMA60HolderKeyNative(b *testing.B) {
	for _, n := range []int{4, 16, 64} {
		v := make([]int32, n)
		for i := range v {
			v[i] = int32(i * 94743)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma60KeySink = rgHolderKey(v)
			}
		})
	}
}
