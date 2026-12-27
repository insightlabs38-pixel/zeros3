//go:build df217lab

package main

// Lab measurements of the zstd writer of section 16zz3 against files that DF217/code makes; not a regression test.

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestDF217LabZstdSize(t *testing.T) {
	p, err := os.ReadFile(os.Getenv("DF217_CHUNK"))
	if err != nil {
		t.Skip("lab only")
	}
	t.Logf("%d -> %d", len(p), len(arrayZstd(p, false)))
}

func TestDF217LabZstdFrame(t *testing.T) {
	p, err := os.ReadFile(os.Getenv("DF217_CHUNKS"))
	if err != nil {
		t.Skip("lab only")
	}
	total, n := 0, 0
	var sizes []int
	for i := 0; i+131072 <= len(p); i += 131072 {
		f := arrayZstd(p[i:i+131072], n%2 == 1)
		if got, err := arrayUnzstd(f, 131072); err != nil || !bytes.Equal(got, p[i:i+131072]) {
			t.Fatalf("chunk %d: %v", n, err)
		}
		os.WriteFile(fmt.Sprintf("%s.%d.zst", os.Getenv("DF217_CHUNKS"), n), f, 0o644)
		s := len(f)
		sizes = append(sizes, s)
		total += s
		n++
	}
	os.WriteFile(os.Getenv("DF217_CHUNKS")+".mine", []byte(fmt.Sprint(sizes)), 0o644)
	t0 := time.Now()
	for i := 0; i+131072 <= len(p); i += 131072 {
		arrayZstd(p[i:i+131072], false)
	}
	t.Logf("%d chunks -> %d, %.1f MB/s", n, total, float64(len(p))/time.Since(t0).Seconds()/1e6)
}

// TestDF217LabMetaHang mutates the seeds of FuzzDF217Metadata and names the first input that takes over a second.
func TestDF217LabMetaHang(t *testing.T) {
	var seeds [][]byte
	for _, p := range []string{"plain", "gz", "sharded", "half", "grp/t", "scalar", ""} {
		b, _ := os.ReadFile("testdata/df217/zarr/" + p + "/zarr.json")
		seeds = append(seeds, b)
	}
	rng := uint64(1)
	next := func() uint64 { rng ^= rng << 13; rng ^= rng >> 7; rng ^= rng << 17; return rng }
	for i := 0; i < 200000; i++ {
		b := append([]byte(nil), seeds[next()%uint64(len(seeds))]...)
		for k := int(next() % 4); k >= 0; k-- {
			j := int(next() % uint64(len(b)))
			switch next() % 3 {
			case 0:
				b[j] = byte(next())
			case 1:
				b[j] = "0123456789-e.,[]"[next()%16]
			case 2:
				b = append(b[:j], append([]byte("9999999999"), b[j:]...)...)
			}
		}
		done := make(chan struct{})
		go func() {
			defer func() { recover(); close(done) }()
			n, err := parseArrayNode("a", b)
			if err != nil || n.group || n.opaque != "" {
				return
			}
			if arrayProd(n.shape) < 1<<16 && arrayProd(n.chunk) < 1<<16 {
				n.grid()
				n.keyOf(make([]int64, len(n.shape)))
			}
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			os.WriteFile("/tmp/rc/hang.json", b, 0o644)
			t.Fatalf("hang at %d: %s", i, b)
		}
	}
}
