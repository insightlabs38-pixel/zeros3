package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
	"time"
)

func TestMA396ExactPreparationPositions(t *testing.T) {
	for _, n := range []int{256, 4096, 32768} {
		seq := make([]int32, n)
		for i := range seq {
			seq[i] = int32(i*3 + 1)
		}
		rand.New(rand.NewSource(396)).Shuffle(n, func(i, j int) { seq[i], seq[j] = seq[j], seq[i] })
		for _, stride := range []int{1, 16} {
			t.Run(fmt.Sprintf("%d/%d", n, stride), func(t *testing.T) {
				var old, now uint64
				at := time.Now()
				for i := 0; i < n; i += stride {
					a := slices.Index(seq, seq[i])
					old += uint64(len(seq[a:])) + uint64(seq[a])
				}
				scan := time.Since(at).Microseconds()
				at = time.Now()
				for i := 0; i < n; i += stride {
					now += uint64(len(seq[i:])) + uint64(seq[i])
				}
				indexed := time.Since(at).Microseconds()
				if old != now {
					t.Fatal("order changed", old, now)
				}
				t.Logf("MA396 rows %d stride %d scan_us %d passed_position_us %d", n, stride, scan, indexed)
			})
		}
	}
}
