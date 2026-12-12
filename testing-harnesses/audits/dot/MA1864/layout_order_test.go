// Compare exact packed-locator orderings. This is a helper, not a disk benchmark.
package layoutorder

import (
	"cmp"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

type pos struct {
	pack uint32
	off  uint64
}

func orderReference(in []pos) []uint32 {
	where := slices.Clone(in)
	ord := make([]uint32, len(in))
	for i := range ord {
		ord[i] = uint32(i)
	}
	slices.SortFunc(ord, func(a, b uint32) int {
		return cmp.Or(cmp.Compare(where[a].pack, where[b].pack), cmp.Compare(where[a].off, where[b].off), cmp.Compare(a, b))
	})
	return ord
}

func compactKeys(in []pos) ([]uint64, bool) {
	keys := make([]uint64, len(in))
	for j, p := range in {
		if p.off > math.MaxUint32 {
			return nil, false
		}
		keys[j] = uint64(p.pack)<<32 | p.off
	}
	return keys, true
}
func orderCompare(in []pos) []uint32 {
	keys, ok := compactKeys(in)
	if !ok {
		return orderReference(in)
	}
	ord := make([]uint32, len(in))
	for i := range ord {
		ord[i] = uint32(i)
	}
	slices.SortFunc(ord, func(a, b uint32) int { return cmp.Or(cmp.Compare(keys[a], keys[b]), cmp.Compare(a, b)) })
	return ord
}
func orderRadix(in []pos) []uint32 {
	keys, ok := compactKeys(in)
	if !ok {
		return orderReference(in)
	}
	ord := make([]uint32, len(in))
	for i := range ord {
		ord[i] = uint32(i)
	}
	if len(keys) < 2 {
		return ord
	}
	var spread uint64
	for _, k := range keys[1:] {
		spread |= k ^ keys[0]
	}
	if spread == 0 {
		return ord
	}
	scratch := make([]uint32, len(in))
	for shift := uint(0); spread>>shift != 0; shift += 8 {
		if byte(spread>>shift) == 0 {
			continue
		}
		var count [256]int
		for _, p := range ord {
			count[byte(keys[p]>>shift)]++
		}
		var total int
		for i, n := range count {
			count[i], total = total, total+n
		}
		for _, p := range ord {
			v := byte(keys[p] >> shift)
			scratch[count[v]] = p
			count[v]++
		}
		ord, scratch = scratch, ord
	}
	return ord
}
func TestMA1864Order(t *testing.T) {
	for _, shape := range []string{"packed", "mixed", "loose", "long-offset"} {
		for _, n := range []int{8192, 65536, 262144} {
			if shape == "long-offset" && n != 8192 {
				continue
			}
			rng := rand.New(rand.NewPCG(1864, uint64(n)))
			in := make([]pos, n)
			for i := range in {
				if shape == "loose" || shape == "mixed" && i%4 == 0 {
					continue
				}
				// Packed rows appear in digest order, unrelated to pack offsets;
				// occasional repeated positions require stable original-index ties.
				in[i] = pos{1 + uint32(rng.IntN(32)), uint64(rng.IntN(1<<16)) * 512}
			}
			if shape == "long-offset" {
				in[n/2].off = uint64(1) << 38
			}
			want := orderReference(in)
			for run := range 5 {
				for step := range 3 {
					arm := (run + step) % 3
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					got := []func([]pos) []uint32{orderReference, orderCompare, orderRadix}[arm](in)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&z)
					if !slices.Equal(got, want) {
						t.Fatal("different exact physical order", shape, n, run, arm)
					}
					t.Logf("MA1864 row shape=%s count=%d run=%d arm=%d ns=%d alloc=%d", shape, n, run, arm, ns, z.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
}
