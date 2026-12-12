//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1837CoverageBitmap(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(raw) < 1<<20 {
		t.Fatal("need source fixture")
	}
	defer func() { ma1836CoverMode = 0 }()
	for _, lane := range []string{"repeated", "source", "missing", "joint"} {
		var ctx []byte
		var records [][]byte
		switch lane {
		case "repeated":
			ctx = bytes.Repeat([]byte("struct fields and declaration\n"), 72)
			for range 6 {
				records = append(records, bytes.Repeat([]byte("struct fields and declaration\n"), 1024))
			}
		case "source", "missing":
			for i := range 16 {
				off := i * 19301
				records = append(records, raw[off:off+32768])
				ctx = append(ctx, records[i][:192]...)
			}
			if lane == "missing" {
				ctx = append(ctx, bytes.Repeat([]byte{0xff}, 48)...)
			}
		case "joint":
			ctx = []byte("0123456789abCDEFGHIJKLMN")
			records = [][]byte{ctx[:12], ctx[12:]}
		}
		for rep := range 3 {
			var expected bool
			var cells [32]byte
			for pos := range 4 {
				mode := (pos + rep) % 4
				t.Run(fmt.Sprintf("%s/%d/%d", lane, rep, mode), func(t *testing.T) {
					ma1836CoverMode = mode
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					c := newCtxCover(ctx)
					hit := c.hits(records[0])
					parallelFor(len(records), 2, 1, func(i int) { c.feed(records[i]) })
					got := c.complete()
					duration := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&z)
					marker := make([]byte, len(c.byte))
					for j, b := range c.byte {
						if b {
							marker[j] = 1
						}
					}
					digest := sha256.Sum256(marker)
					if pos == 0 {
						expected, cells = got, digest
					} else if got != expected || digest != cells {
						t.Fatal("coverage differed")
					}
					if (lane != "missing") != got || hit != (lane != "joint") {
						t.Fatal("invalid coverage fixture", lane, got, hit)
					}
					t.Logf("MA1837 row lane=%s rep=%d mode=%d eligible=%v remaining=%d ns=%d alloc=%d mallocs=%d", lane, rep, mode, got, c.left, duration, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				})
			}
		}
	}
}
