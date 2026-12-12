//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma1933Reader struct {
	inner        io.ReaderAt
	bytes, calls int64
}

func (r *ma1933Reader) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.inner.ReadAt(b, off)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func ma1933OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1933CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1933OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1933RunPrefixPareto(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1933_CORPUS"))
	ma1933OK(t, e)
	const rows = 262144
	for _, shape := range []string{"uniform", "native-sketches", "clustered"} {
		t.Run(shape, func(t *testing.T) {
			entries := make([]authSimilarityEntry, 0, rows)
			if shape == "native-sketches" {
				for i := 0; len(entries) < rows; i++ {
					off := (i * 19997) % (len(source) - 256)
					b := source[off : off+256]
					keys, e := authSketchAt(bytes.NewReader(b), 256, 16)
					ma1933OK(t, e)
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
			keys := make([]uint64, 2048)
			for i := range keys {
				keys[i] = entries[(i*127+11)%rows].feature
				if i%3 == 0 {
					keys[i] ^= 1 << 19
				}
			}
			root := t.TempDir()
			var runs [2]*authSimilarityRun
			var rs [2]*ma1933Reader
			var stored [2]int64
			var dirLens [2]int
			for i, prefix := range []int{12, 16} {
				f, e := os.Create(filepath.Join(root, fmt.Sprint(prefix)))
				ma1933OK(t, e)
				defer f.Close()
				ma1933OK(t, ma1933Write(f, 1933, slices.Clone(entries), prefix))
				ma1933OK(t, f.Sync())
				stat, e := f.Stat()
				ma1933OK(t, e)
				stored[i] = stat.Size()
				rs[i] = &ma1933Reader{inner: f}
				runs[i], e = openAuthSimilarityRun(rs[i], stored[i])
				ma1933OK(t, e)
				if runs[i].prefix != prefix || int(runs[i].count) != rows {
					t.Fatal("real encoded format differs")
				}
				dirLens[i] = len(runs[i].directory) * 4
			}
			expected := make([][]uint32, len(keys))
			matched := 0
			for i, key := range keys {
				expected[i], e = runs[1].lookup(key, 16)
				ma1933OK(t, e)
				if len(expected[i]) > 0 {
					matched++
				}
			}
			if matched == 0 || matched == len(keys) {
				t.Fatal("need both hits and misses")
			}
			for state := range 2 {
				if state == 1 {
					runs[0].directory = nil
					runs[1].directory = nil
				}
				for rep := range 4 {
					for step := range 2 {
						mode := (rep + step) % 2
						rs[mode].bytes, rs[mode].calls = 0, 0
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						cpu := ma1933CPU(t)
						for i, key := range keys {
							got, e := runs[mode].lookup(key, 16)
							ma1933OK(t, e)
							if !slices.Equal(got, expected[i]) {
								t.Fatal("identical posting set queried differently", i)
							}
						}
						wall := time.Since(start).Nanoseconds()
						cpu = ma1933CPU(t) - cpu
						runtime.ReadMemStats(&b)
						t.Logf("MA1933 row shape=%s state=%d prefix=%d rep=%d file=%d dir=%d probes=%d hits=%d read_calls=%d read_bytes=%d cpu_ns=%d wall_ns=%d alloc=%d",
							shape, state, runs[mode].prefix, rep, stored[mode], len(runs[mode].directory)*4, len(keys), matched, rs[mode].calls, rs[mode].bytes, cpu, wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			if dirLens[0] >= dirLens[1] {
				t.Fatal("expected a narrower resident directory")
			}
		})
	}
}
