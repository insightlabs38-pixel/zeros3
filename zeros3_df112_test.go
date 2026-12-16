package main

import (
	"sync"
	"testing"
)

// TestDF112ZstdPredefinedTablesShared: the predefined FSE tables are shared by every concurrent zstd parse and
// replay (SST and Parquet structured reads among them), so they must be published with every lazily built index
// present. prev otherwise counted its calls and built the dense inverse on the shared table: a data race between
// concurrent structured reads (F38, reproduced on the DF112 baseline with -race). Run under -race to check it.
func TestDF112ZstdPredefinedTablesShared(t *testing.T) {
	for i, tb := range repZSpredTables {
		if tb == nil || tb.symList == nil || tb.inv == nil {
			t.Fatalf("predefined table %d is not fully initialized", i)
		}
	}
	// Each goroutine asks the shared tables what prev asks during replay; every answer must equal the one the
	// table's own binary search gives (the inverse and the search agree), and no goroutine writes the table.
	// The expected answers come from private copies of the same distributions, so the shared tables see only
	// the concurrent callers.
	want := make([][]int, len(repZSpredTables))
	for k, d := range []struct {
		c   []int16
		acc int
	}{{repZSpredLL, 6}, {repZSpredOF, 5}, {repZSpredML, 6}} {
		tb, err := repZSbuildFSE(d.c, d.acc)
		if err != nil {
			t.Fatal(err)
		}
		for sym := range tb.counts {
			for next := range tb.dec {
				s, _, _, ok := tb.prev(sym, next)
				if !ok {
					s = -1
				}
				want[k] = append(want[k], s)
			}
		}
	}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k, tb := range repZSpredTables {
				i := 0
				for sym := range tb.counts {
					for next := range tb.dec {
						s, _, _, ok := tb.prev(sym, next)
						if !ok {
							s = -1
						}
						if s != want[k][i] {
							t.Errorf("table %d prev(%d, %d) = %d, want %d", k, sym, next, s, want[k][i])
							return
						}
						i++
					}
				}
			}
		}()
	}
	wg.Wait()
}
