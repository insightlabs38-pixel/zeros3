package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma3636Digest(v int) [32]byte {
	var sha [32]byte
	binary.LittleEndian.PutUint64(sha[:], uint64(v))
	return sha
}
func TestMA3636RetirePricing(t *testing.T) {
	for _, n := range []int{64, 65536} {
		for _, width := range []int{1, 4, 16, 256, 65536} {
			if n == 64 && width > 64 {
				continue
			}
			for _, overlap := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d-%d-%v", n, width, overlap), func(t *testing.T) {
					retained := make([]*historyVersionEntry, n)
					for i := range retained {
						retained[i] = &historyVersionEntry{manifestSHA256: ma3636Digest(i + 1)}
					}
					var gone [][32]byte
					for i := 0; i < width; i++ {
						d := 2*n + i
						if overlap && i%3 == 0 {
							d = i + 1
						}
						if i == 0 && width > 1 {
							d = 0
						}
						if i == 1 && width > 4 {
							d = 2*n + width + 3
						}
						if i == 2 && width > 4 {
							d = 2*n + width + 3
						}
						gone = append(gone, ma3636Digest(d))
					}
					current := &objectEntry{manifestSHA256: ma3636Digest(2*n + width + 3)}
					expected := ma3636RetiringDigests(retained, append([][32]byte(nil), gone...), current, 0)
					rounds, reps := 5, 8
					if os.Getenv("MA3636_RACE") == "1" {
						rounds, reps = 1, 2
					}
					for r := 0; r < rounds; r++ {
						seq := []int{0, 1, 2, 3}
						if r%2 == 1 {
							seq = []int{3, 2, 1, 0}
						}
						for _, m := range seq {
							operands := make([][][32]byte, reps)
							for k := range operands {
								operands[k] = append([][32]byte(nil), gone...)
							}
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							ts := time.Now()
							var result [][32]byte
							for k := 0; k < reps; k++ {
								result = ma3636RetiringDigests(retained, operands[k], current, uint32(m%3))
							}
							ns := time.Since(ts).Nanoseconds()
							runtime.ReadMemStats(&b)
							if !reflect.DeepEqual(result, expected) {
								t.Fatal("retire order, current or zero sentinel changed")
							}
							t.Logf("MA3636 price n=%d width=%d overlap=%v r=%d mode=%d ns=%d alloc=%d reps=%d", n, width, overlap, r, m, ns, b.TotalAlloc-a.TotalAlloc, reps)
						}
					}
				})
			}
		}
	}
	t.Log("MA3636 exact: retained and current tags, duplicates, order and sentinel identical")
}
func TestMA3636ActualRetire(t *testing.T) {
	ma3636Mode.Store(2)
	defer ma3636Mode.Store(0)
	t.Run("precise", TestDF50PrecisePurgeOnPrune)
	t.Run("shared", TestPrune_SharedAndRestoredRootsStayPinned)
	t.Run("replay", TestPrune_ReplayRejectsMalformedAndToleratesAbsent)
	t.Log("MA3636 exact: actual precise prune, shared roots and replay")
}
