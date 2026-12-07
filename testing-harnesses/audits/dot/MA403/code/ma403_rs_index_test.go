package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func ma403Features(n, each int, skew bool) ([][]rsFeat, []uint8) {
	random := rand.New(rand.NewPCG(403, 113))
	fs := make([][]rsFeat, n)
	lvl := make([]uint8, n)
	for v := range fs {
		lvl[v] = 7 + uint8(v%6)
		for i := range each {
			h := random.Uint64()
			if skew && i%4 != 0 {
				h = uint64(i % 128)
			}
			fs[v] = append(fs[v], rsFeat{h: h, pos: uint32(i), lvl: lvl[v] + uint8(i%7)})
		}
		if v%19 == 0 {
			slices.Reverse(fs[v])
		}
	}
	return fs, lvl
}
func TestMA403ExactIndex(t *testing.T) {
	for _, n := range []int{0, 1, 25, 110, 500} {
		for _, skew := range []bool{false, true} {
			p := rsDefaultParams()
			fs, lvl := ma403Features(n, 250, skew)
			a, b := ma403Reference(p, fs, lvl), newRSIndex(p, fs, lvl)
			if a.shift != b.shift || !slices.Equal(a.dir, b.dir) || !slices.Equal(a.hs, b.hs) || !slices.Equal(a.nodes, b.nodes) || a.Bytes() != b.Bytes() {
				t.Fatal(n, skew, "array differs")
			}
			if n > 0 {
				for _, f := range fs[n/2] {
					if !slices.Equal(a.postings(f.h), b.postings(f.h)) {
						t.Fatal(n, skew, "postings differ", f.h)
					}
				}
			}
		}
	}
}

var ma403Sink *rsIndex

func BenchmarkMA403Build(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		for _, skew := range []bool{false, true} {
			fs, lvl := ma403Features(n, 200, skew)
			for _, lane := range []struct {
				name  string
				build func(rsParams, [][]rsFeat, []uint8) *rsIndex
			}{{"old", ma403Reference}, {"soa", newRSIndex}} {
				b.Run(fmt.Sprintf("n%d/skew%t/%s", n, skew, lane.name), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						ma403Sink = lane.build(rsDefaultParams(), fs, lvl)
					}
					ma403Sink = nil
				})
			}
		}
	}
}
