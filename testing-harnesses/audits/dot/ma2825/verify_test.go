package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2822Verifier(t *testing.T) {
	shape := os.Getenv("MA2822_SHAPE")
	if shape == "" {
		t.Skip("native pack scratch benchmark only")
	}
	var parts [][]byte
	switch shape {
	case "raw-small":
		parts = ma2808Payloads(t, "short", 1024)
	case "raw-dense":
		parts = ma2808Payloads(t, "dense", 65536)
	case "compressed-small":
		parts = ma2808Payloads(t, "real-compressed", 8192)
	case "raw-page":
		raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
		for i := 0; i < 32; i++ {
			parts = append(parts, raw[i<<12:(i+1)<<12])
		}
	case "wide-last":
		raw := ma2777SourceCorpus(t, os.Getenv("MA2777_ARCHIVES"))
		for i := 0; i < 24; i++ {
			off := i * maxPackedChunkBytes
			n := 32 << 10
			if i == 23 {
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
	version := os.Getenv("ZEROS3_PACK_FORMAT")
	if version == "2" {
		mustOK(t, store.ensureFeature(packHeaderV2Feature))
	} else if version != "1" {
		t.Fatal("expected explicit V1 or V2", version)
	}
	var comp *packCompressor
	if shape == "compressed-small" {
		comp = newCompressor(true)
	}
	b, e := store.newPackBuilder(tierHot, comp, len(parts))
	mustOK(t, e)
	defer b.Abort()
	if b.v2 != (version == "2") {
		t.Fatal("unexpected pack format", version, b.v2)
	}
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
	for j := 0; j < scans; j++ {
		info, got, e := verifyPackFile(path)
		mustOK(t, e)
		if info.id != fmt.Sprintf("%x", b.sum) || !slices.Equal(got, want) {
			t.Fatal("native verification changed")
		}
	}
	cpu, wall := df72CPU()-c, time.Since(start)
	runtime.ReadMemStats(&z)
	t.Logf("MA2825 shape=%s version=%s arm=%s pair=%s records=%d encoded=%d scans=%d id=%x alloc=%d cpu=%d wall=%d", shape, version, os.Getenv("MA2822_MODE"), os.Getenv("MA2822_PAIR"), len(parts), enc, scans, b.sum, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), wall.Nanoseconds())
}
