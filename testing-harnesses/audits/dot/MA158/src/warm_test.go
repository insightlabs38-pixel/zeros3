package main

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestMA158WarmCache(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d := want157(t)
	first, _, firstD := makeNative157(t, s, d, d[25<<10:105<<10])
	second, _, secondD := makeNative157(t, s, d[:64<<10], d[20<<10:60<<10])
	a, b := first.dictFor(0), second.dictFor(0)
	h, k := first.dictForHot158(0), second.dictForHot158(0)
	for _, v := range []struct {
		r packDictFunc
		d *packDict
	}{{a, firstD}, {b, secondD}, {h, firstD}, {k, secondD}} {
		if got, e := v.r(v.d.sha); e != nil || !bytes.Equal(got.data, v.d.data) {
			t.Fatalf("cache warmup %v", e)
		}
	}
	for _, keys := range []int{1, 2} {
		for _, g := range []int{1, 8, 32} {
			for rep := range 5 {
				for j := range 2 {
					hot := (j+rep)%2 == 0
					aa, bb := a, b
					if hot {
						aa, bb = h, k
					}
					const total = 120000
					var before, after runtime.MemStats
					runtime.GC()
					ready := make(chan struct{})
					errc := make(chan error, g)
					var wg sync.WaitGroup
					for i := range g {
						wg.Go(func() {
							<-ready
							for k := i; k < total; k += g {
								f, dict := aa, firstD
								if keys == 2 && k%2 != 0 {
									f, dict = bb, secondD
								}
								if v, e := f(dict.sha); e != nil || len(v.data) != len(dict.data) {
									errc <- fmt.Errorf("lookup %v", e)
									return
								}
							}
						})
					}
					runtime.ReadMemStats(&before)
					start := time.Now()
					close(ready)
					wg.Wait()
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&after)
					close(errc)
					for e := range errc {
						t.Fatal(e)
					}
					fmt.Printf("MA158HOT %d %d %d %t %d %d\n", keys, g, rep, hot, ns, after.TotalAlloc-before.TotalAlloc)
				}
			}
		}
	}
}
