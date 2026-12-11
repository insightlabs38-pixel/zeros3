package main

import (
	"bytes"
	"compress/flate"
	"io"
	"runtime"
	"testing"
	"time"
)

func ma1441Eager() *packCompressor {
	w, e := flate.NewWriter(io.Discard, packDeflateLevel)
	if e != nil {
		panic(e)
	}
	return &packCompressor{fw: w}
}

func TestMA1441DeferredPackWriter(t *testing.T) {
	old := pdSmallRecords
	defer func() { pdSmallRecords = old }()
	n := []int{1, 64, 513, 2048, 4095, 4096, 4097, 8192, 32768}
	for _, prepared := range []bool{false, true} {
		pdSmallRecords = prepared
		for _, mode := range []struct {
			block  uint8
			native bool
		}{{0, false}, {14, false}, {14, true}} {
			a, b := ma1441Eager(), newPackCompressor()
			if b.fw != nil {
				t.Fatal("new compressor initialized a writer")
			}
			a.blockLog, b.blockLog = mode.block, mode.block
			a.native, b.native = mode.native, mode.native
			for rep := 0; rep < 9; rep++ {
				for i, sz := range n {
					data := df72Text(rep*len(n)+i, sz)
					if rep%2 == 0 {
						data = b4Body(1000+rep*len(n)+i, sz)
					}
					for _, bnd := range []int{sz, sz/2 + 1} {
						x, c := a.encodeIndependentBelow(data, bnd)
						y, d := b.encodeIndependentBelow(data, bnd)
						if c != d || !bytes.Equal(x, y) {
							t.Fatalf("independent mismatch prepared=%t width=%d limit=%d", prepared, sz, bnd)
						}
						if prepared && mode.block == 0 && i <= 5 && rep == 0 && b.fw != nil {
							t.Fatal("prepared-only batch allocated the standard writer")
						}
					}
					x, c := a.encode(data)
					y, d := b.encode(data)
					if c != d || !bytes.Equal(x, y) {
						t.Fatalf("pack encode mismatch prepared=%t width=%d mode=%+v", prepared, sz, mode)
					}
				}
			}
		}
	}
	pdSmallRecords = true
	if testing.Short() {
		return
	}
	small := [][]byte{df72Text(398, 64), b4Body(400, 512), df72Text(399, 1498), b4Body(401, 2048), df72Text(402, 4096)}
	wide := [][]byte{df72Text(406, 4097), b4Body(407, 8192), df72Text(408, 65536)}
	after := append(append([][]byte{}, small...), wide...)
	for _, g := range []struct {
		name string
		src  [][]byte
	}{{"empty", nil}, {"small", small}, {"large", wide}, {"small-then-large", after}} {
		for p := 0; p < 7; p++ {
			for j := 0; j < 2; j++ {
				arm := (j + p) % 2
				create := ma1441Eager
				if arm == 1 {
					create = newPackCompressor
				}
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				const reps = 20
				for i := 0; i < reps; i++ {
					c := create()
					for _, d := range g.src {
						c.encode(d)
					}
					runtime.KeepAlive(c)
				}
				dt := time.Since(start)
				runtime.ReadMemStats(&post)
				t.Logf("MA1441 lane=%s pair=%d arm=%d ns=%d bytes=%d allocs=%d", g.name, p, arm, dt.Nanoseconds()/reps, (post.TotalAlloc-pre.TotalAlloc)/reps, (post.Mallocs-pre.Mallocs)/reps)
			}
		}
	}
}
