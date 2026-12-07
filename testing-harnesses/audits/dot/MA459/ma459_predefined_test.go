package main

import (
	"fmt"
	"testing"
)

func TestMA459Predefined(t *testing.T) {
	bytes := 0
	for k, f := range repZSpredTables {
		if f.inv == nil || f.symList == nil || f.byBase == nil || f.symOff == nil {
			t.Fatalf("predefined coding cache %d not prepared", k)
		}
		bytes += 2 * len(f.inv)
		for k := 0; k < 4; k++ {
			t.Run(fmt.Sprintf("table-%d-lane-%d", k, len(f.dec)), func(t *testing.T) {
				t.Parallel()
				for rep := 0; rep < 4; rep++ {
					for sym := range f.counts {
						for j := range f.dec {
							u, b, n, ok := f.prev(sym, j)
							if ok {
								e := f.dec[u]
								if int(e.sym) != sym || int(e.base)+int(b) != j || n != int(e.nb) || b >= 1<<e.nb {
									t.Fatal("predefined state mismatch")
								}
							}
						}
					}
				}
			})
		}
	}
	t.Logf("three complete predefined inverse payloads: %d bytes", bytes)
}
