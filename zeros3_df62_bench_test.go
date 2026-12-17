package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strconv"
	"strings"
	"sync/atomic"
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

// TestDF62Native measures native store opens. ZEROS3_DF62_STORE=<dir>;
// ZEROS3_DF62_BUILD=<objects>:<size> instead fills a fresh store there.
// ZEROS3_DF62_OPEN=open|reload measures one OpenStore, or ten reloadPacks
// (the default open's pack index scan and locator build) on an open store.
func TestDF62Native(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF62_STORE")
	if dir == "" {
		t.Skip("set ZEROS3_DF62_STORE")
	}
	if spec := os.Getenv("ZEROS3_DF62_BUILD"); strings.HasPrefix(spec, "packs:") {
		// <packs> packs of <records> raw 256 B records each, written and
		// published by the engine's pack builder (unreferenced chunks).
		var packs, records int
		fmt.Sscanf(spec, "packs:%d:%d", &packs, &records)
		s, err := OpenStore(dir)
		mustOK(t, err)
		for p := range packs {
			b, err := s.newPackBuilder(tierHot, nil, records)
			mustOK(t, err)
			for r := range records {
				d := p1cBody(p*records+r, 256)
				b.Add(sha256.Sum256(d), d)
			}
			staged, entries, err := b.Finish()
			mustOK(t, err)
			_, err = s.publishPackExact(tierHot, staged, entries, &b.sum)
			mustOK(t, err)
		}
		mustOK(t, s.Close())
		return
	} else if spec != "" {
		var n, size int
		fmt.Sscanf(spec, "%d:%d", &n, &size)
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		for i := range n {
			_, err := s.PutObject("b", fmt.Sprintf("s/%07d", i), p1cBody(i, size), "application/octet-stream", nil)
			mustOK(t, err)
		}
		mustOK(t, s.Close())
		return
	}
	mode := os.Getenv("ZEROS3_DF62_OPEN")
	var ms0, ms1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&ms0)
	c0, w0 := df61CPU(), time.Now()
	s, err := OpenStore(dir)
	mustOK(t, err)
	cpu, wall := df61CPU()-c0, time.Since(w0)
	reps := 1
	var peak atomic.Uint64 // heap object bytes (live and not yet collected), sampled
	if mode == "reload" {
		reps = 10
		runtime.GC()
		runtime.ReadMemStats(&ms0)
		done := make(chan struct{})
		go func() {
			sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
			for {
				select {
				case <-done:
					return
				case <-time.After(100 * time.Microsecond):
				}
				metrics.Read(sample)
				if v := sample[0].Value.Uint64(); v > peak.Load() {
					peak.Store(v)
				}
			}
		}()
		c0, w0 = df61CPU(), time.Now()
		for range reps {
			mustOK(t, s.reloadPacks())
		}
		cpu, wall = df61CPU()-c0, time.Since(w0)
		close(done)
	}
	runtime.ReadMemStats(&ms1)
	_, records, _ := s.packTotals()
	runtime.GC()
	var ms2 runtime.MemStats
	runtime.ReadMemStats(&ms2)
	status, _ := os.ReadFile("/proc/self/status")
	hwm := ""
	for _, l := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(l, "VmHWM:") {
			hwm = strings.Join(strings.Fields(l)[1:], "")
		}
	}
	t.Logf("DF62NATIVE mode=%s records=%d cpu_us=%d wall_us=%d alloc_B=%d mallocs=%d heap_peak_B=%d heap_after_gc_B=%d vmhwm=%s",
		mode, records, cpu.Microseconds()/int64(reps), wall.Microseconds()/int64(reps),
		(ms1.TotalAlloc-ms0.TotalAlloc)/uint64(reps), (ms1.Mallocs-ms0.Mallocs)/uint64(reps), peak.Load(), ms2.HeapAlloc, hwm)
	mustOK(t, s.Close())
}

func BenchmarkDF62VerifyExact(b *testing.B) {
	n, size := 32768, 1024
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF62_N")); err == nil {
		n = v
	}
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF62_SIZE")); err == nil {
		size = v
	}
	path, entries := df62Pack(b, b.TempDir(), n, size)
	var body [32]byte
	hex.Decode(body[:], []byte(filepath.Base(path)[:64]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := verifyPackExact(path, entries, body); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.Elapsed())/float64(b.N*n), "ns/rec")
}
