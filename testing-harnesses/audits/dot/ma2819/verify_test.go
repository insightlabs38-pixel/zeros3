package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA2819VerifyBounds(t *testing.T) {
	shape := os.Getenv("MA2819_SHAPE")
	if shape == "" {
		t.Skip("native pack scratch benchmark only")
	}
	var parts [][]byte
	switch shape {
	case "raw-small":
		parts = ma2808Payloads(t, "short", 1024)
	case "compressed-small":
		parts = ma2808Payloads(t, "real-compressed", 8192)
	case "wide-last", "wide-mixed":
		raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
		for i := 0; i < 24; i++ {
			off := i * maxPackedChunkBytes
			n := 32 << 10
			if shape == "wide-mixed" && i%3 == 1 || i == 23 {
				n = maxPackedChunkBytes
			}
			parts = append(parts, raw[off:off+n])
		}
	default:
		t.Fatal(shape)
	}
	store, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer store.Close()
	var comp *packCompressor
	if shape == "compressed-small" || shape == "wide-mixed" {
		comp = newCompressor(true)
	}
	b, e := store.newPackBuilder(tierHot, comp, len(parts))
	mustOK(t, e)
	defer b.Abort()
	for _, p := range parts {
		b.Add(sha256.Sum256(p), p)
	}
	path, want, e := b.Finish()
	mustOK(t, e)
	defer os.Remove(path)
	enc := 0
	for _, p := range want {
		if p.codec != packCodecRaw {
			enc++
		}
	}
	if shape == "compressed-small" && enc == 0 {
		t.Fatal("expected compressed source rows")
	}
	// The verifier opens the file independently and still decodes/proves
	// every record. The timed loop excludes building the file.
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, start := df72CPU(), time.Now()
	const scans = 8
	var count int
	for j := 0; j < scans; j++ {
		info, got, e := verifyPackFileWhile(path, func(r packEntry, logical, stored []byte) bool {
			i := count % len(parts)
			if r != want[i] || len(logical) != len(parts[i]) || len(stored) != int(r.stored) {
				return false
			}
			count++
			return true
		})
		mustOK(t, e)
		if info.id != fmt.Sprintf("%x", b.sum) || len(got) != len(want) {
			t.Fatal("native verification changed")
		}
	}
	cpu, wall := df72CPU()-c, time.Since(start)
	runtime.ReadMemStats(&z)
	if count != scans*len(parts) {
		t.Fatal("native full scan count", count)
	}
	t.Logf("MA2819 shape=%s arm=%s pair=%s records=%d encoded=%d scans=%d id=%x alloc=%d cpu=%d wall=%d", shape, os.Getenv("MA2819_MODE"), os.Getenv("MA2819_PAIR"), len(parts), enc, scans, b.sum, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
