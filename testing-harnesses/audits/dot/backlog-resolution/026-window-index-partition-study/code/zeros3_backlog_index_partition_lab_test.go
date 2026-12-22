//go:build backloglab

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

// Index lab only: construct the same sampled mixed anchors and table geometry as
// the production window index, in deterministic source order.
func backlogIndexAnchors(body []byte) (*dwDcoreWIndex, []uint64, []int64) {
	p := dwDcoreDefaultParams()
	x := &dwDcoreWIndex{p: p, size: int64(len(body))}
	for x.nbits = uint(p.MinSampleBits); x.size>>x.nbits > int64(p.MaxAnchors); x.nbits++ {
	}
	est := int(x.size>>x.nbits) + 64
	tbits := uint(4)
	for 1<<tbits < est*3/2 {
		tbits++
	}
	x.table = make([]uint64, 1<<tbits)
	x.tmask = 1<<tbits - 1
	x.tshift = 64 - tbits
	var ms []uint64
	var os []int64
	if len(body) < p.Window {
		return x, ms, os
	}
	h := dwDcore_rollInit(body[:p.Window])
	for i := 0; i <= len(body)-p.Window; i++ {
		if x.sampled(h) {
			ms = append(ms, dwDcore_mix64(h))
			os = append(os, int64(i))
		}
		if i < len(body)-p.Window {
			h = dwDcore_rollNext(h, body[i], body[i+p.Window], p.Window)
		}
	}
	return x, ms, os
}

// Exact circular separation: a boundary before i is safe only if no possible
// probe from any home in the previous MaxProbe-1 slots can reach i. This
// is stronger than merely disjoint home slots; it avoids cross-region effects.
func backlogIndexParallel(x *dwDcoreWIndex, ms []uint64, offs []int64, workers int) (stored int64, cuts []int, counts []int) {
	n := len(x.table)
	homes := make([]uint64, (n+63)/64)
	for _, m := range ms {
		home := m >> x.tshift
		homes[home>>6] |= uint64(1) << (home & 63)
	}
	safe := func(i int) bool {
		for k := 1; k < x.p.MaxProbe; k++ {
			h := (i - k) & (n - 1)
			if homes[h>>6]&(uint64(1)<<uint(h&63)) != 0 {
				return false
			}
		}
		return true
	}

	origin := -1
	for i := 0; i < min(n, 65536); i++ {
		if safe(i) {
			origin = i
			break
		}
	}
	if origin < 0 {
		return x.insertBatched(ms, offs), nil, nil
	}
	cuts = []int{0}
	for j := 1; j < workers; j++ {
		at := j * n / workers
		for d := 0; d < min(n/(workers*4), 65536); d++ {
			if safe((origin + at + d) & (n - 1)) {
				cuts = append(cuts, at+d)
				break
			}
			if safe((origin + at - d) & (n - 1)) {
				cuts = append(cuts, at-d)
				break
			}
		}
	}
	if len(cuts) < 2 {
		return x.insertBatched(ms, offs), cuts, nil
	}
	cuts = append(cuts, n)
	counts = make([]int, len(cuts)-1)
	var wg sync.WaitGroup
	tot := make([]int64, len(counts))
	for i := range counts {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			local := *x
			lo, hi := cuts[i], cuts[i+1]
			var batch [64]uint64
			var offbuf [64]int64
			k := 0
			for j, m := range ms {
				home := (int(m>>x.tshift) - origin) & (n - 1)
				if home < lo || home >= hi {
					continue
				}
				batch[k] = m
				offbuf[k] = offs[j]
				k++
				counts[i]++
				if k == len(batch) {
					tot[i] += local.insertBatched(batch[:], offbuf[:])
					k = 0
				}
			}
			tot[i] += local.insertBatched(batch[:k], offbuf[:k])
		}(i)
	}
	wg.Wait()
	for _, n := range tot {
		stored += n
	}

	return stored, cuts, counts
}

func TestBacklogIndexPartition(t *testing.T) {
	real, e := os.ReadFile("zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewPCG(115, 123))
	random := make([]byte, 16<<20)
	for i := range random {
		random[i] = byte(rng.Uint32())
	}
	pattern := make([]byte, 4<<20)
	for i := range pattern {
		pattern[i] = byte(i % 37)
	}
	for _, shape := range []struct {
		name string
		body []byte
	}{{"source", real}, {"random", random}, {"pattern", pattern}} {
		t.Run(shape.name, func(t *testing.T) {
			x, ms, offs := backlogIndexAnchors(shape.body)
			t.Logf("geometry bytes=%d table=%d sampled=%d", len(shape.body), len(x.table), len(ms))
			want := make([]uint64, len(x.table))
			var wantN int64
			for i := range 3 {
				for _, parallel := range []bool{i%2 == 1, i%2 == 0} {
					clear(x.table)
					x.touch = 0
					runtime.GC()
					var pre, post runtime.MemStats
					runtime.ReadMemStats(&pre)
					start := time.Now()
					var n int64
					var cuts, counts []int
					if parallel {
						n, cuts, counts = backlogIndexParallel(x, ms, offs, 3)
					} else {
						n = x.insertBatched(ms, offs)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&post)
					if i == 0 && !parallel {
						copy(want, x.table)
						wantN = n
					} else if n != wantN || !slices.Equal(want, x.table) {
						t.Fatalf("table differs round %d parallel %v: %d/%d", i, parallel, n, wantN)
					}
					t.Logf("round=%d parallel=%v elapsed=%v allocated=%d stored=%d cuts=%v counts=%v", i, parallel, elapsed, post.TotalAlloc-pre.TotalAlloc, n, cuts, counts)
				}
			}
			fmt.Sprint(wantN)
		})
	}
}
