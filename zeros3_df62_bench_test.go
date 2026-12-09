package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

// df62Pack writes a format 2 pack of n raw records of size bytes each through
// packBuilder and publishes it under its id.
func df62Pack(tb testing.TB, dir string, n, size int) (string, []packEntry) {
	f, err := os.CreateTemp(dir, "pack-*.tmp")
	if err != nil {
		tb.Fatal(err)
	}
	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), entries: make([]packEntry, 0, n), off: packHeaderSize, v2: true}
	var hdr [packHeaderSize]byte
	putPackHeaderV(hdr[:], true)
	b.w.Write(hdr[:])
	data := make([]byte, size)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint64(data, uint64(i)*0x9e3779b97f4a7c15)
		b.addEncoded(sha256.Sum256(data), size, data, packCodecRaw)
	}
	path, entries, err := b.Finish()
	if err != nil {
		tb.Fatal(err)
	}
	info, _, err := statPackFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	final := filepath.Join(dir, info.id+packFileSuffix)
	if err := os.Rename(path, final); err != nil {
		tb.Fatal(err)
	}
	return final, entries
}

// TestDF62CostMap times the per-pack index phases on one pack:
// ZEROS3_DF62_N records (default 32768) of ZEROS3_DF62_SIZE bytes (default 64).
func TestDF62CostMap(t *testing.T) {
	if os.Getenv("ZEROS3_DF62_COSTMAP") == "" {
		t.Skip("set ZEROS3_DF62_COSTMAP=1")
	}
	n, size, reps := 32768, 64, 9
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF62_N")); err == nil {
		n = v
	}
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF62_SIZE")); err == nil {
		size = v
	}
	dir := t.TempDir()
	path, entries := df62Pack(t, dir, n, size)
	var body [32]byte
	hex.Decode(body[:], []byte(filepath.Base(path)[:64]))
	measure := func(name string, fn func() error) {
		var best, total time.Duration
		var ms0, ms1 runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&ms0)
		for r := 0; r < reps; r++ {
			t0 := time.Now()
			if err := fn(); err != nil {
				t.Fatal(name, err)
			}
			d := time.Since(t0)
			total += d
			if r == 0 || d < best {
				best = d
			}
		}
		runtime.ReadMemStats(&ms1)
		t.Logf("%-14s n=%d best %8.1f ns/rec  mean %8.1f ns/rec  alloc %6.1f B/rec  mallocs %.3f/rec",
			name, n, float64(best)/float64(n), float64(total)/float64(reps*n),
			float64(ms1.TotalAlloc-ms0.TotalAlloc)/float64(reps*n), float64(ms1.Mallocs-ms0.Mallocs)/float64(reps*n))
	}
	measure("statPackFile", func() error { _, _, err := statPackFile(path); return err })
	dst := make([]locRec, n)
	var w packIndexWorker
	measure("worker.load", func() error { _, _, _, err := w.load(path, dst, 0, tierHot); return err })
	measure("verifyExact", func() error { _, err := verifyPackExact(path, entries, body); return err })
	measure("verifyFile", func() error { _, _, err := verifyPackFile(path); return err })
}

func BenchmarkDF62WorkerLoad(b *testing.B) {
	n := 32768
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF62_N")); err == nil {
		n = v
	}
	path, _ := df62Pack(b, b.TempDir(), n, 64)
	dst := make([]locRec, n)
	var w packIndexWorker
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, _, err := w.load(path, dst, 0, tierHot); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*n), "ns/rec")
}

func BenchmarkDF62StatPack(b *testing.B) {
	n := 32768
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF62_N")); err == nil {
		n = v
	}
	path, _ := df62Pack(b, b.TempDir(), n, 64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := statPackFile(path); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*n), "ns/rec")
}
