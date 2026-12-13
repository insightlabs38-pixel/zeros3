package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func ma2712Input(n int, repeat bool) (*digestTable, []wholeMember, [][]int32) {
	tbl := &digestTable{keys: make([][32]byte, n), lens: make([]int64, n)}
	for i := range tbl.lens {
		tbl.lens[i] = int64(1024 + (i%31)*1024)
	}
	var ms []wholeMember
	var groups [][]int32
	for start := 0; start < n; start += 512 {
		var g []int32
		end := min(n, start+512)
		for j := 0; j < 3; j++ {
			var refs []uint32
			for pos := start; pos < end; pos++ {
				if !repeat && (pos+j)%3 != 0 {
					continue
				}
				refs = append(refs, uint32(start+(pos-start+j*17)%(end-start)))
			}
			if len(refs) == 0 {
				continue
			}
			g = append(g, int32(len(ms)))
			ms = append(ms, wholeMember{refs: refs})
		}
		groups = append(groups, g)
	}
	return tbl, ms, groups
}
func TestMA2712SequenceReuseExact(t *testing.T) {
	rng := rand.New(rand.NewSource(2712))
	same := func(a, b *wholePlan) bool {
		return a.peak == b.peak && slices.Equal(a.seqM, b.seqM) && slices.Equal(a.seqR, b.seqR) && slices.Equal(a.reads, b.reads) && slices.Equal(a.uses, b.uses)
	}
	for i := 0; i < 76; i++ {
		n := 1 + rng.Intn(8000)
		if i == 75 {
			n = 131072
		}
		tab, ms, g := ma2712Input(n, i%2 == 0)
		// Exercise cloned, independently reused dirty scratch and non-contiguous group windows.
		a, b := make([]int32, n), make([]int32, n)
		for j := range a {
			a[j] = int32(rng.Int())
			b[j] = a[j]
		}
		for _, lim := range []int64{0, 512 << 10, 64 << 20} {
			for s := 0; s < len(g); s += 3 {
				win := g[s:min(s+3, len(g))]
				if !same(ma2712StockPlan(tab, ms, win, lim, a), planWholeGroups(tab, ms, win, lim, b)) || !slices.Equal(a, b) {
					t.Fatalf("different at n=%d group=%d cap=%d", n, s, lim)
				}
			}
		}
	}
}

var ma2712Keep *wholePlan

func BenchmarkMA2712SequenceReuse(b *testing.B) {
	for _, n := range []int{2048, 65536, 131072} {
		for _, rep := range []bool{false, true} {
			tab, ms, g := ma2712Input(n, rep)
			for _, x := range []struct {
				name string
				fn   func(*digestTable, []wholeMember, [][]int32, int64, []int32) *wholePlan
			}{{"stock", ma2712StockPlan}, {"reuse", planWholeGroups}} {
				b.Run(fmt.Sprintf("%d/%v/%s", n, rep, x.name), func(b *testing.B) {
					a := make([]int32, n)
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						ma2712Keep = x.fn(tab, ms, g, 4<<20, a)
					}
				})
			}
		}
	}
}
