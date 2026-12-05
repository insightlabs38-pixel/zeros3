package main

import (
	"bytes"
	"fmt"
	"runtime"
	"sync"
	"testing"
)

func TestMA81ParallelExactness(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	src := ma81File(t, "MA81_LR", "jquery32768.q7.br")
	d, tr, e := hcBrotliz3DecodeTrace(src, 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	r, ok := hcBrotliz3Derive(src, d, tr, 0)
	if !ok {
		t.Fatal("reference producer unexpectedly missed")
	}
	expect := r.Marshal()
	var base, end runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&base)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for k := 0; k < 3; k++ {
				r, ok := hcBrotliz3Derive(src, d, tr, 0)
				if !ok || !bytes.Equal(r.Marshal(), expect) {
					t.Error("parallel exact winner differed")
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	runtime.GC()
	runtime.ReadMemStats(&end)
	fmt.Printf("parallel calls=12 alloc_delta=%d post_gc_base=%d post_gc_end=%d\n", end.TotalAlloc-base.TotalAlloc, base.HeapAlloc, end.HeapAlloc)
}
