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
