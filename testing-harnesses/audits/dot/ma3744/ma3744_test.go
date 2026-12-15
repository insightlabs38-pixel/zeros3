package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

var ma3744Mode int

func TestMA3744Retention(t *testing.T) {
	defer func() { ma3744Mode = 0 }()
	rounds, n := 5, 65536
	if os.Getenv("MA3744_RACE") == "1" {
		rounds, n = 1, 8192
	}
	names := make([]*repRoot, n)
	for i := range names {
		names[i] = &repRoot{ManifestUUID: fmt.Sprintf("key-%09d", i)}
	}
	for r := 0; r < rounds; r++ {
		for _, replace := range []bool{false, true} {
			arms := []int{0, 1, 2, 3}
			if r%2 != 0 {
				arms = []int{3, 2, 1, 0}
			}
			for _, a := range arms {
				ma3744Mode = a % 3
				c := newRepReadCache(96 << 20)
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				start := time.Now()
				for i := range names {
					k := i
					if replace {
						k = i % 24
					} else if i >= 24 {
						c.dropRoot(names[i-24].ManifestUUID)
					}
					c.putRoot(names[k], 0, repFileSignature{ino: uint64(i + 1)})
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&y)
				if len(c.roots) != 24 || c.cost != 24*512 {
					t.Fatal("live accounting changed")
				}
				for i := n - 24; i < n; i++ {
					k := i
					if replace {
						k = i % 24
					}
					if c.getRoot(names[k].ManifestUUID, repFileSignature{ino: uint64(i + 1)}) != names[k] {
						t.Fatal("newest incarnation changed")
					}
				}
				if ma3744Mode == 0 && len(c.order) != n {
					t.Fatal("stock backlog absent")
				}
				if ma3744Mode != 0 && (len(c.order) > 304 || cap(c.order) > 1120) {
					t.Fatal("unbounded ticket backing")
				}
				t.Logf("MA3744 price replace=%t r=%d arm=%d ns=%d bytes=%d allocs=%d len=%d cap=%d", replace, r, a, elapsed, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs, len(c.order), cap(c.order))
			}
		}
	}
	for _, mode := range []int{0, 1, 2} {
		ma3744Mode = mode
		c := newRepReadCache(96 << 20)
		for i, name := range names {
			c.putRoot(name, 0, repFileSignature{ino: uint64(i + 1)})
		}
		big := cap(c.order)
		for _, name := range names[:len(names)-16] {
			c.dropRoot(name.ManifestUUID)
		}
		if len(c.roots) != 16 || c.cost != 16*512 {
			t.Fatal("contraction accounting invalid")
		}
		if mode != 0 && cap(c.order) > 1500 {
			t.Fatalf("large backing retained after contraction: cap=%d live=%d", cap(c.order), len(c.roots))
		}
		t.Logf("MA3744 contraction arm=%d before=%d after=%d", mode, big, cap(c.order))
	}
	t.Log("MA3744 exact: quiet root incarnations and wide-to-small contraction")
}
