package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma83ColdRead(t testing.TB, n string) []byte {
	t.Helper()
	v, e := os.ReadFile(filepath.Join(os.Getenv("MA83_COLD"), n))
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func TestMA83ColdCodecs(t *testing.T) {
	if hcBrotliz3_theDict.Load() != nil {
		t.Skip("requires a fresh process")
	}
	lz := ma83ColdRead(t, "typescript8192.l1.lzb")
	lp := ma83ColdRead(t, "typescript8192.plain")
	before, after := runtime.MemStats{}, runtime.MemStats{}
	runtime.ReadMemStats(&before)
	start := time.Now()
	c := repPQNewCompressor(repPQCodecLZ4Raw, repPQLimits{})
	d, r, e := c.Analyze(lz, int64(len(lp)))
	if e != nil || !bytes.Equal(d, lp) {
		t.Fatal(e)
	}
	w, e := c.Replay(r, d)
	if e != nil || !bytes.Equal(w, lz) {
		t.Fatal("LZ4 repr", e)
	}
	initialized := hcBrotliz3_theDict.Load() != nil
	took := time.Since(start)
	runtime.ReadMemStats(&after)
	if os.Getenv("MA83_REQUIRE_LAZY") == "1" && initialized {
		t.Fatal("LZ4-only analysis initialized Brotli")
	}
	fmt.Printf("LZ4 cold initialized-brotli=%t allocation=%d duration=%v recipe=%d\n", initialized, after.TotalAlloc-before.TotalAlloc, took, r.ID)
	bz := ma83ColdRead(t, "jquery32768.q7.br")
	bp := ma83ColdRead(t, "jquery32768.plain")
	c = repPQNewCompressor(repPQCodecBrotli, repPQLimits{})
	d, r, e = c.Analyze(bz, int64(len(bp)))
	if e != nil || !bytes.Equal(d, bp) {
		t.Fatal("Brotli analyze", e)
	}
	w, e = c.Replay(r, d)
	if e != nil || !bytes.Equal(w, bz) || hcBrotliz3_theDict.Load() == nil {
		t.Fatal("Brotli first use", e)
	}
}
