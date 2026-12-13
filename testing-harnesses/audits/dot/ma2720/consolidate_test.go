package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

func ma2720Input(n, tiers int, shape string) ([]packUsage, []packUsage) {
	r := rand.New(rand.NewSource(int64(n * tiers)))
	all := make([]packUsage, n)
	var sel []packUsage
	for i := range all {
		u := packUsage{idx: int32(i), tier: tier(r.Intn(tiers)), Size: int64(r.Intn(1 << 21)), Records: 25, LiveRecords: r.Intn(25), ID: strconv.Itoa(i)}
		if shape == "dense-small" {
			u.Size %= 128 << 10
		}
		if shape == "large" {
			u.Size += 2 << 20
		}
		all[i] = u
		if shape == "many-chosen" && i%5 != 0 || shape != "many-chosen" && i%17 == 0 {
			sel = append(sel, u)
		}
	}
	return all, sel
}

func TestMA2720TierConsolidationExact(t *testing.T) {
	for _, n := range []int{0, 1, 19, 256, 4099} {
		for _, tiers := range []int{1, 2, 3, 7} {
			for _, shape := range []string{"dense-small", "many-chosen", "large", "mixed"} {
				in, sel := ma2720Input(n, tiers, shape)
				for _, minCount := range []int{1, 8, 99} {
					before := slices.Clone(in)
					a, b := RepackResult{ConsolidatedPacks: 2, ConsolidatedBytes: 21}, RepackResult{ConsolidatedPacks: 2, ConsolidatedBytes: 21}
					x, y := ma2720StockConsolidate(in, slices.Clone(sel), 1<<20, minCount, &a), consolidateSmallPacks(in, slices.Clone(sel), 1<<20, minCount, &b)
					if !slices.Equal(x, y) || !reflect.DeepEqual(a, b) || !slices.Equal(in, before) {
						t.Fatal("different rank, report or input", n, tiers, shape, minCount)
					}
				}
			}
		}
	}
}

var ma2720Keep []packUsage

func BenchmarkMA2720TierConsolidation(b *testing.B) {
	for _, c := range []struct {
		n, tiers, min int
		shape         string
	}{{128, 1, 8, "dense-small"}, {32768, 1, 8, "dense-small"}, {32768, 3, 8, "dense-small"}, {32768, 3, 1024, "many-chosen"}, {32768, 3, 8, "large"}, {32768, 3, 32768, "dense-small"}} {
		all, sel := ma2720Input(c.n, c.tiers, c.shape)
		for _, p := range []struct {
			name string
			f    func([]packUsage, []packUsage, int64, int, *RepackResult) []packUsage
		}{{"stock", ma2720StockConsolidate}, {"indices", consolidateSmallPacks}} {
			b.Run(fmt.Sprintf("%d/%d/%d/%s/%s", c.n, c.tiers, c.min, c.shape, p.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var res RepackResult
					ma2720Keep = p.f(all, slices.Clone(sel), 1<<20, c.min, &res)
				}
			})
		}
	}
}
