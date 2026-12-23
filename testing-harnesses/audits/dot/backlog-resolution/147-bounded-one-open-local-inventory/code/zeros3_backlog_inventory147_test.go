package main

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func inv147Legacy(files []packInventoryFile) (*packState, error) {
	hintPackRecords(files)
	return loadPackInventoryAfter(files, nil)
}
func TestBacklogInventory147(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	var rows [][]byte
	seen := map[[32]byte]bool{}
	for off := 0; off+64 <= len(data) && len(rows) < 150000; off += 64 {
		p := data[off : off+64]
		h := sha256.Sum256(p)
		if !seen[h] {
			rows = append(rows, p)
			seen[h] = true
		}
	}
	if len(rows) < 128000 {
		t.Fatal("insufficient real rows")
	}
	for _, lane := range []struct {
		name     string
		packs, n int
		admitted bool
	}{{"tiny", 8000, 1, true}, {"dense", 1000, 128, false}} {
		t.Run(lane.name, func(t *testing.T) {
			counts := make([]int, lane.packs)
			for i := range counts {
				counts[i] = lane.n
			}
			files, sums := inv145Fixture(t, t.TempDir(), counts, rows)
			want, e := inv147Legacy(slices.Clone(files))
			if e != nil {
				t.Fatal(e)
			}
			if smallPackInventory(files) != lane.admitted {
				t.Fatal("unexpected sample admission")
			}
			// Check bounded speculative path's explicit fallback before measuring.
			if _, e = loadPackInventoryOnce(files, 128); !errors.Is(e, errPackInventoryBudget) {
				t.Fatal("budget did not defer", e)
			}
			// Exercise the exact production fallback policy, not just its sentinel.
			fb, e := loadPackInventoryAdaptive(slices.Clone(files), 128)
			if e != nil {
				t.Fatal(e)
			}
			inv145Check(t, want, fb, sums)
			mix := slices.Clone(files)
			mix[0].t = tierWarm
			if smallPackInventory(mix) {
				t.Fatal("mixed-tier admission")
			}
			for i := 0; i < 6; i++ {
				modes := []string{"legacy", "auto"}
				for k := range modes {
					mode := modes[(k+i)%2]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					opens := packOpens.Load()
					var st *packState
					if mode == "legacy" {
						st, e = inv147Legacy(slices.Clone(files))
					} else {
						st, e = loadPackInventory(slices.Clone(files))
					}
					elapsed := time.Since(start)
					opened := packOpens.Load() - opens
					runtime.ReadMemStats(&b)
					if e != nil {
						t.Fatal(e)
					}
					inv145Check(t, want, st, sums)
					t.Logf("rep=%d mode=%s packs=%d records=%d opens=%d wall=%s total_alloc=%d allocs=%d", i, mode, len(files), len(sums), opened, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			// Ordinary unavailable file in an otherwise valid inventory. Both paths
			// must attribute its omission identically and preserve other locators.
			missing := slices.Clone(files)
			missing[1].path = filepath.Join(filepath.Dir(files[1].path), "unavailable.pack")
			a, e := inv147Legacy(slices.Clone(missing))
			if e != nil {
				t.Fatal(e)
			}
			b, e := loadPackInventoryOnce(missing, 512<<10)
			if e != nil {
				t.Fatal(e)
			}
			inv145Check(t, a, b, sums)
		})
	}
}
