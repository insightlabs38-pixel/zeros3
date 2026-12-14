package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA3133RepairDonorRetention(t *testing.T) {
	for _, shape := range []struct {
		name           string
		distinct, each int
	}{
		{"disjoint", 64, 1}, {"mixed", 32, 2}, {"repeated", 8, 8},
	} {
		donors := make([][]byte, shape.distinct)
		sums := make([][32]byte, shape.distinct)
		once := map[string]bool{}
		for i := range donors {
			donors[i] = bytes.Repeat([]byte{byte(i)}, 256<<10)
			sums[i] = sha256.Sum256(donors[i])
			once[fmt.Sprintf("%x", sums[i])] = shape.each == 1
		}
		for _, limit := range []int{1 << 20, 16 << 20} {
			stock := map[[32]byte][]byte{}
			alt := ma3133RepairCache{data: make(map[[32]byte][]byte), once: once, limit: limit}
			stockLoads, altLoads := 0, 0
			for r := 0; r < shape.each; r++ {
				for i, sum := range sums {
					want := donors[i]
					if stock[sum] == nil {
						stock[sum] = want
						stockLoads++
					}
					have := alt.data[sum]
					if have == nil {
						altLoads++
						have = want
						alt.keep(fmt.Sprintf("%x", sum), sum, have)
					}
					if len(have) != len(want) || sha256.Sum256(have) != sum || alt.used > limit {
						t.Fatal("wrong donor or accounting")
					}
				}
			}
			if shape.each == 1 && (alt.used != 0 || stockLoads != altLoads) {
				t.Fatal("disjoint retention changed serves")
			}
			if limit == 16<<20 && stockLoads != altLoads {
				t.Fatal("fitting reuse regressed")
			}
			t.Logf("MA3133_LANE shape=%s cap=%d stock_live=%d candidate_live=%d stock_loads=%d candidate_loads=%d", shape.name, limit, len(stock)*(256<<10), alt.used, stockLoads, altLoads)
		}
	}
	t.Log("MA3133 exact modeled donor uses=384")
}
