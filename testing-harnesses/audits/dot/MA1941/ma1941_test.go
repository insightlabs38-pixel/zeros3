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

func ma1937OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1937CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1937OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

type ma1941Tally struct{ calls, bytes int64 }
type ma1941File struct {
	io.ReaderAt
	tally *ma1941Tally
}

func (r ma1941File) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(b, off)
	r.tally.calls++
	r.tally.bytes += int64(n)
	return n, e
}
func TestMA1941PostingWindowScratch(t *testing.T) {
	for _, shape := range []string{"uniform-mix", "repeated-deep", "sparse-miss", "native-sketches"} {
		t.Run(shape, func(t *testing.T) {
			q := &authSimilarityQuery{}
			ma1941Build = true
			var tally ma1941Tally
			var source []byte
			if shape == "native-sketches" {
				var e error
				source, e = os.ReadFile(os.Getenv("MA1941_CORPUS"))
				ma1937OK(t, e)
			}
			var payload, wide int
			defer func() {
				for _, f := range q.files {
					f.Close()
				}
			}()
			root := t.TempDir()
			var keys []uint64
			for i := 0; i < 768 && shape != "native-sketches"; i++ {
				k := uint64(33+i%223) * 0xd6e8feb86659fd93
				if i%3 == 0 {
					k ^= 1 << 19
				}
				keys = append(keys, k)
			}
			for ri := range 40 {
				count := 4096
				if ri%8 == 0 {
					count = 262144
				}
				if ri%9 == 0 {
					count = 64
				}
				entries := make([]authSimilarityEntry, count)
				for i := range entries {
					slot := i % 511
					if shape == "repeated-deep" {
						slot = i%8 + 33
					}
					if shape == "sparse-miss" {
						slot = i%12 + 80
					}
					feature := uint64(slot) * 0xd6e8feb86659fd93
					// Repeat a subset of IDs across runs to exercise exact deduplication.
					id := uint32(i + 1 + ri/2*4096)
					entries[i] = authSimilarityEntry{feature, id}
					if i%141 == 73 && ri%5 == 0 {
						q.report.retired = append(q.report.retired, id)
					}
				}
				if shape == "native-sketches" {
					entries = entries[:0]
					for i := 0; len(entries) < count; i++ {
						base := (i*19997 + ri%5*80021) % (len(source) - 256)
						k, e := authSketchAt(bytes.NewReader(source[base:base+256]), 256, 16)
						ma1937OK(t, e)
						for _, feature := range k {
							entries = append(entries, authSimilarityEntry{feature, uint32(i + 1 + ri/2*20000)})
							if len(entries) == count {
								break
							}
						}
						if len(k) > 0 && i < 20 {
							f := k[i%len(k)]
							if i%4 == 0 {
								f ^= 1 << 17
							}
							keys = append(keys, f)
						}
					}
				}
				desc, e := writeAuthSimilarityStageRun(root, 34002, entries)
				ma1937OK(t, e)
				f, e := os.Open(filepath.Join(root, desc.Name))
				ma1937OK(t, e)
				q.files = append(q.files, f)
				stat, e := f.Stat()
				ma1937OK(t, e)
				run, e := openAuthSimilarityRun(f, stat.Size())
				ma1937OK(t, e)
				if ri < 8 {
					run.directory = nil
				}
				if run.prefix == 16 {
					wide++
				}
				payload += len(run.ma1941Max)*4 + len(run.ma1941Occupied)*8
				run.src = ma1941File{ReaderAt: f, tally: &tally}
				q.runs = append(q.runs, run)
			}
			slices.Sort(q.report.retired)
			q.report.retired = slices.Compact(q.report.retired)
			limits := []int{3, 16, 64}
			expected := make([][]uint32, len(keys))
			hits := 0
			for i, k := range keys {
				ids, e := q.ma1937StockWindow(k, limits[i%len(limits)])
				ma1937OK(t, e)
				expected[i] = ids
				if len(ids) > 0 {
					hits++
				}
			}
			if wide == 0 || hits == 0 || hits == len(keys) {
				t.Fatal("expected both hits and misses", hits)
			}
			for rep := range 6 {
				for step := range 4 {
					mode := (rep + step) % 4
					tally = ma1941Tally{}
					f := func(k uint64, n int) ([]uint32, error) { return q.ma1941Window(k, n, mode) }
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1937CPU(t)
					now := time.Now()
					for i, k := range keys {
						ids, e := f(k, limits[i%len(limits)])
						ma1937OK(t, e)
						if !slices.Equal(ids, expected[i]) {
							t.Fatal("posting answers changed", i)
						}
					}
					cpu := ma1937CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					t.Logf("MA1941 row shape=%s mode=%d rep=%d probes=%d hits=%d cpu_ns=%d wall_ns=%d alloc=%d calls=%d bytes=%d summaries_payload=%d wide_runs=%d", shape, mode, rep, len(keys), hits, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, tally.calls, tally.bytes, payload, wide)
				}
			}
		})
	}
}
