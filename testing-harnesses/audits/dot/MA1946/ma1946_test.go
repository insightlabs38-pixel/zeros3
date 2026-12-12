//go:build linux

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma1940OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1940CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1940OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

type ma1946Tally struct{ calls, bytes int64 }
type ma1946File struct {
	io.ReaderAt
	tally *ma1946Tally
}

func (f ma1946File) ReadAt(b []byte, x int64) (int, error) {
	n, e := f.ReaderAt.ReadAt(b, x)
	f.tally.calls++
	f.tally.bytes += int64(n)
	return n, e
}
func TestMA1946TailProbe(t *testing.T) {
	for _, file := range strings.Split(os.Getenv("MA1946_CORPORA"), ":") {
		t.Run(filepath.Base(file), func(t *testing.T) {
			source, e := os.ReadFile(file)
			ma1940OK(t, e)
			if len(source) < 1<<20 {
				t.Fatal("source holdout unexpectedly small")
			}
			q := &authSimilarityQuery{}
			var tally ma1946Tally
			defer func() {
				for _, f := range q.files {
					f.Close()
				}
			}()
			root := t.TempDir()
			var keys []uint64
			for ri := range 40 {
				n := 384
				if ri%9 == 0 {
					n = 16800
				}
				if ri%7 == 0 {
					n = 35
				}
				entries := make([]authSimilarityEntry, 0, n*16)
				for i := range n {
					// Mostly shifted histories, retaining some common windows to create
					// real repeated signatures and multiple matching IDs per feature.
					group := ri % 6
					if i%8 == 0 {
						group = 0
					}
					start := (i*19997 + group*88331) % (len(source) - 384)
					keysHere, e := authSketchAt(bytes.NewReader(source[start:start+384]), 384, 16)
					ma1940OK(t, e)
					id := uint32(ri/2*20000 + i + 1)
					for _, k := range keysHere {
						entries = append(entries, authSimilarityEntry{k, id})
					}
					if i >= 8 && i < 24 && len(keysHere) > 0 && ri%2 == 0 {
						k := keysHere[i%len(keysHere)]
						if i%3 == 0 {
							k ^= 1 << 19
						}
						keys = append(keys, k)
					}
					if i%149 == 37 && ri%5 == 0 {
						q.report.retired = append(q.report.retired, id)
					}
				}
				desc, e := writeAuthSimilarityStageRun(root, 34004, entries)
				ma1940OK(t, e)
				f, e := os.Open(filepath.Join(root, desc.Name))
				ma1940OK(t, e)
				q.files = append(q.files, f)
				stat, e := f.Stat()
				ma1940OK(t, e)
				run, e := openAuthSimilarityRun(f, stat.Size())
				ma1940OK(t, e)
				if ri < 8 {
					run.directory = nil
				}
				run.src = ma1946File{ReaderAt: f, tally: &tally}
				q.runs = append(q.runs, run)
			}
			slices.Sort(q.report.retired)
			q.report.retired = slices.Compact(q.report.retired)
			limits := []int{4, 16, 64, 128}
			want := make([][]uint32, len(keys))
			hits, wide := 0, 0
			for _, r := range q.runs {
				if r.prefix == 16 {
					wide++
				}
			}
			for i, k := range keys {
				out, e := q.ma1937StockWindow(k, limits[i%len(limits)])
				ma1940OK(t, e)
				want[i] = out
				if len(out) > 0 {
					hits++
				}
			}
			if wide == 0 || hits == 0 || hits == len(keys) {
				t.Fatal("need wide runs, hits and misses", wide, hits, len(keys))
			}
			for rep := range 6 {
				for step := range 3 {
					mode := (rep + step) % 3
					ma1946Mode = mode
					tally = ma1946Tally{}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1940CPU(t)
					now := time.Now()
					for base := 0; base < len(keys); base += 16 {
						scope := new(authSimilarityLookupScratch)
						for i := base; i < min(base+16, len(keys)); i++ {
							got, e := q.postingWindowScratch(keys[i], limits[i%len(limits)], scope)
							ma1940OK(t, e)
							if !slices.Equal(got, want[i]) {
								t.Fatal("ordered answer differs", i, mode)
							}
						}
					}
					cpu := ma1940CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					t.Logf("MA1946 row corpus=%s mode=%d rep=%d probes=%d hits=%d wide=%d calls=%d bytes=%d cpu_ns=%d wall_ns=%d alloc=%d", filepath.Base(file), mode, rep, len(keys), hits, wide, tally.calls, tally.bytes, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
