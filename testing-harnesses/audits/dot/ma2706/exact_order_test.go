package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestMA2706ProductionBundleSortExact(t *testing.T) {
	r := rand.New(rand.NewPCG(330, 31))
	for _, n := range []int{0, 1, 1023, 1024, 8192, 100000} {
		for mode := 0; mode < 5; mode++ {
			d := make([]bundleChunkDesc, n)
			for i := range d {
				id := r.Uint64()
				if mode == 0 {
					id = uint64(i)
				}
				if mode == 1 {
					id %= 257
				}
				s := sha256.Sum256(binary.AppendUvarint(nil, id))
				if mode == 2 {
					s[0] = 8
				}
				d[i] = bundleChunkDesc{sha: s, length: 15}
			}
			if mode == 0 {
				slices.SortFunc(d, func(a, b bundleChunkDesc) int {
					for i := range a.sha {
						if a.sha[i] != b.sha[i] {
							return int(a.sha[i]) - int(b.sha[i])
						}
					}
					return 0
				})
			}
			if mode == 4 && n >= 2 {
				d[n-2], d[n-1] = d[n-1], d[n-2]
			}
			a, e := ma2706OldPlan(slices.Clone(d))
			b, f := planBundleChunks(slices.Clone(d))
			if e != nil || f != nil || !slices.Equal(a, b) {
				t.Fatal(n, mode, e, f)
			}
		}
	}
	d := make([]bundleChunkDesc, 4096)
	for i := range d {
		d[i] = bundleChunkDesc{length: 9}
	}
	d[223].length = 10
	if _, e := planBundleChunks(d); e == nil {
		t.Fatal("expected contradictory length rejection")
	}
}
