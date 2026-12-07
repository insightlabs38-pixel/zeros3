package main

import (
	"fmt"
	"hash/maphash"
	"math/bits"
	"reflect"
	"testing"
)

func lr181Geometry(rows []syncChunkDescriptor, limit, numer, denom int) ([]syncChunkDescriptor, bool) {
	if len(rows) == 0 || len(rows) > 1<<20 {
		return uniqueRelayChunks329(rows), false
	}
	need := (len(rows)*numer + denom - 1) / denom
	slots := make([]uint32, 1<<bits.Len(uint(need-1)))
	seed := maphash.MakeSeed()
	var out []syncChunkDescriptor
	for i, r := range rows {
		switch lr181Mark(rows, slots, i, maphash.String(seed, r.SHA256), limit, true) {
		case -1:
			return uniqueRelayChunks329(rows), true
		case 0:
			if out == nil {
				out = append(make([]syncChunkDescriptor, 0, min(len(rows)-1, max(i*2, 8))), rows[:i]...)
			}
		case 1:
			if out != nil {
				out = append(out, r)
			}
		}
	}
	if out == nil {
		return rows[:len(rows):len(rows)], false
	}
	return out, false
}

func TestLR181GeometryFallback(t *testing.T) {
	geometries := [][3]int{{48, 3, 2}, {96, 3, 2}, {96, 2, 1}, {64, 9, 4}}
	for _, n := range []int{131072, 174762, 174763} {
		for _, mode := range []string{"unique", "late", "repeat16"} {
			rows := lr181Rows(n, mode)
			want := uniqueRelayChunks329(rows)
			for _, g := range geometries {
				fell := 0
				for range 24 {
					got, fallback := lr181Geometry(rows, g[0], g[1], g[2])
					if !reflect.DeepEqual(got, want) {
						t.Fatal(n, mode, g)
					}
					if fallback {
						fell++
					}
				}
				fmt.Printf("LR181_GEOMETRY %d %s %d %d %d %d 24\n", n, mode, g[0], g[1], g[2], fell)
			}
		}
	}
}

func BenchmarkLR181Geometry(b *testing.B) {
	for _, n := range []int{4096, 174762, 174763} {
		for _, mode := range []string{"unique", "repeat16", "late"} {
			rows := lr181Rows(n, mode)
			for _, g := range [][3]int{{0, 0, 0}, {96, 2, 1}, {64, 9, 4}, {0, 0, 1}} {
				b.Run(fmt.Sprintf("%d/%s/%d-%d-%d", n, mode, g[0], g[1], g[2]), func(b *testing.B) {
					b.ReportAllocs()
					fell := 0
					for range b.N {
						if g[0] == 0 {
							lr181Sink = uniqueRelayChunks329(rows)
							continue
						}
						var f bool
						lr181Sink, f = lr181Geometry(rows, g[0], g[1], g[2])
						if f {
							fell++
						}
					}
					b.ReportMetric(float64(fell)/float64(b.N), "fallback/op")
				})
			}
		}
	}
}
