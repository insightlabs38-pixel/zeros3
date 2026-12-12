//go:build linux

package main

import (
	"bytes"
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
func TestMA1944NativeSketchQueryReuse(t *testing.T) {
	for _, file := range strings.Split(os.Getenv("MA1944_CORPORA"), ":") {
		t.Run(filepath.Base(file), func(t *testing.T) {
			source, e := os.ReadFile(file)
			ma1940OK(t, e)
			if len(source) < 1<<20 {
				t.Fatal("source holdout unexpectedly small")
			}
			q := &authSimilarityQuery{}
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
				for step := range 5 {
					mode := (rep + step) % 5
					var f func(uint64, int) ([]uint32, error)
					switch mode {
					case 0:
						f = q.ma1937StockWindow
					case 1:
						f = q.postingWindow
					case 2:
						f = q.ma1944Window
					case 3:
						f = q.ma1944Window
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1940CPU(t)
					now := time.Now()
					for base := 0; base < len(keys); base += 16 {
						if mode >= 3 {
							scope := new(authSimilarityLookupScratch)
							f = func(k uint64, n int) ([]uint32, error) { return q.ma1944Reuse(k, n, scope) }
							if mode == 3 {
								f = func(k uint64, n int) ([]uint32, error) { return q.ma1940Reuse(k, n, scope) }
							}
						}
						for i := base; i < min(base+16, len(keys)); i++ {
							got, e := f(keys[i], limits[i%len(limits)])
							ma1940OK(t, e)
							if !slices.Equal(got, want[i]) {
								t.Fatal("ordered answer differs", i, mode)
							}
						}
					}
					cpu := ma1940CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					t.Logf("MA1944 row corpus=%s mode=%d rep=%d probes=%d hits=%d wide=%d cpu_ns=%d wall_ns=%d alloc=%d", filepath.Base(file), mode, rep, len(keys), hits, wide, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
