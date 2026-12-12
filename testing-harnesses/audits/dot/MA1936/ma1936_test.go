//go:build linux

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma1934Reader struct {
	inner        io.ReaderAt
	bytes, calls int64
}

func (r *ma1934Reader) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.inner.ReadAt(b, off)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func ma1934OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1934CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1934OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1936AdjacentPackedDirectory(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1936_CORPUS"))
	ma1934OK(t, e)
	const rows = 262144
	for _, shape := range []string{"uniform", "native-sketches", "clustered"} {
		t.Run(shape, func(t *testing.T) {
			entries := make([]authSimilarityEntry, 0, rows)
			if shape == "native-sketches" {
				for i := 0; len(entries) < rows; i++ {
					off := (i * 19997) % (len(source) - 256)
					b := source[off : off+256]
					keys, e := authSketchAt(bytes.NewReader(b), 256, 16)
					ma1934OK(t, e)
					for _, key := range keys {
						entries = append(entries, authSimilarityEntry{key, uint32(i + 1)})
						if len(entries) == rows {
							break
						}
					}
				}
			} else {
				for i := range rows {
					x := uint64(i+1) * 0x9e3779b97f4a7c15
					if shape == "clustered" {
						x = 0x4920000000000000 | (x & ((1 << 52) - 1))
					}
					entries = append(entries, authSimilarityEntry{x, uint32(i + 1)})
				}
			}
			keys := make([]uint64, 8192)
			for i := range keys {
				keys[i] = entries[(i*127+11)%rows].feature
				if i%3 == 0 {
					keys[i] ^= 1 << 19
				}
			}
			root := t.TempDir()
			f, e := os.Create(filepath.Join(root, "run.zsr"))
			ma1934OK(t, e)
			defer f.Close()
			ma1934OK(t, ma1934Write(f, 1934, slices.Clone(entries), 16))
			ma1934OK(t, f.Sync())
			stat, e := f.Stat()
			ma1934OK(t, e)
			open := &ma1934Reader{inner: f}
			base, e := openAuthSimilarityRun(open, stat.Size())
			ma1934OK(t, e)
			estimate := [4]int{len(base.directory) * 4, 0, 0, 0}
			exact := ma1934Compact(base.directory)
			estimate[1] = exact.payloadBytes()
			for i, x := range base.directory {
				if x != exact.at(uint64(i)) {
					t.Fatal("ordinal changed at bucket", i)
				}
			}
			packed := ma1936Packed(base.directory)
			if packed == nil || ma1936Packed([]uint32{0, 0x1000000}) != nil {
				t.Fatal("packed count fence failed")
			}
			estimate[3] = len(packed)
			for i := 0; i+1 < len(base.directory); i++ {
				a, b := ma1936Pair(packed, uint64(i))
				if a != base.directory[i] || b != base.directory[i+1] {
					t.Fatal("packed bounds differ at", i)
				}
			}
			versions := [4]authSimilarityRun{*base, *base, *base, *base}
			versions[3].directory = nil
			versions[3].ma1936Packed = packed
			versions[1].directory = nil
			versions[1].ma1934Directory = exact
			versions[2].directory = nil
			readers := [4]*ma1934Reader{{inner: f}, {inner: f}, {inner: f}, {inner: f}}
			for i := range versions {
				versions[i].src = readers[i]
			}
			expected := make([][]uint32, len(keys))
			var hits int
			for i, key := range keys {
				expected[i], e = base.lookup(key, 16)
				ma1934OK(t, e)
				if len(expected[i]) > 0 {
					hits++
				}
			}
			if hits == 0 || hits == len(keys) {
				t.Fatal("need both hits and misses")
			}
			for rep := range 8 {
				for step := range 4 {
					mode := (rep + step) % 4
					run := &versions[mode]
					readers[mode].bytes, readers[mode].calls = 0, 0
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					cpu := ma1934CPU(t)
					for i, key := range keys {
						got, e := run.lookup(key, 16)
						ma1934OK(t, e)
						if !slices.Equal(got, expected[i]) {
							t.Fatal("returned posting results changed", i)
						}
					}
					cpu = ma1934CPU(t) - cpu
					wall := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					t.Logf("MA1936 row shape=%s mode=%d rep=%d postings=%d payload=%d wide_groups=%d probes=%d hits=%d reads=%d bytes=%d cpu_ns=%d wall_ns=%d alloc=%d",
						shape, mode, rep, rows, estimate[mode], len(exact.overflow), len(keys), hits, readers[mode].calls, readers[mode].bytes, cpu, wall, y.TotalAlloc-x.TotalAlloc)
				}
			}
		})
	}
}
