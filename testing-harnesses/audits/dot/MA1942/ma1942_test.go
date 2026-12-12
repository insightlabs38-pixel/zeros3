//go:build linux

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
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

func ma1942OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1942CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1942OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1942CatalogGroupedRead(t *testing.T) {
	for _, file := range strings.Split(os.Getenv("MA1942_CORPORA"), ":") {
		t.Run(filepath.Base(file), func(t *testing.T) {
			source, e := os.ReadFile(file)
			ma1942OK(t, e)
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
					ma1942OK(t, e)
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
				ma1942OK(t, e)
				f, e := os.Open(filepath.Join(root, desc.Name))
				ma1942OK(t, e)
				q.files = append(q.files, f)
				stat, e := f.Stat()
				ma1942OK(t, e)
				run, e := openAuthSimilarityRun(f, stat.Size())
				ma1942OK(t, e)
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
				ma1942OK(t, e)
				want[i] = out
				if len(out) > 0 {
					hits++
				}
			}
			if wide == 0 || hits == 0 || hits == len(keys) {
				t.Fatal("need wide runs, hits and misses", wide, hits, len(keys))
			}
			rows, e := os.Create(filepath.Join(root, "catalog.raw"))
			ma1942OK(t, e)
			defer rows.Close()
			w := bufio.NewWriterSize(rows, 64<<10)
			const total = 400000
			for i := uint32(1); i <= total; i++ {
				var encoded [44]byte
				binary.LittleEndian.PutUint32(encoded[:], i)
				dig := sha256.Sum256(encoded[:4])
				copy(encoded[4:36], dig[:])
				binary.LittleEndian.PutUint64(encoded[36:], uint64(i)*392+77)
				_, e := w.Write(encoded[:])
				ma1942OK(t, e)
			}
			ma1942OK(t, w.Flush())
			ma1942OK(t, rows.Sync())
			for _, lane := range []string{"derived", "descending", "scattered"} {
				if lane != "derived" && filepath.Base(file) != "ssa.tar" {
					continue
				}
				trace := want
				if lane != "derived" {
					trace = make([][]uint32, len(want))
					for i := range trace {
						for j := range 24 {
							p := j
							if lane == "scattered" {
								p *= 417
							}
							trace[i] = append(trace[i], uint32(10+i*120+p))
						}
					}
				}
				calls, checks := ma1942CatalogScan(rows, trace, 0)
				if checks <= 0 || calls.bytes != checks*44 {
					t.Fatal("control did not read expected rows")
				}
				for rep := range 4 {
					for step := range 4 {
						mode := (rep + step) % 4
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						c := ma1942CPU(t)
						now := time.Now()
						charged, count := ma1942CatalogScan(rows, trace, mode)
						cpu := ma1942CPU(t) - c
						wall := time.Since(now)
						runtime.ReadMemStats(&b)
						if count != checks || charged.digest != calls.digest {
							t.Fatal("catalog answer changed", lane, mode, count, checks)
						}
						t.Logf("MA1942 row corpus=%s lane=%s mode=%d rep=%d rows=%d calls=%d returned=%d cpu_ns=%d wall_ns=%d alloc=%d", filepath.Base(file), lane, mode, rep, count, charged.calls, charged.bytes, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}

type ma1942Reads struct{ calls, bytes, digest int64 }

func ma1942CatalogScan(f io.ReaderAt, lists [][]uint32, mode int) (ma1942Reads, int64) {
	var m ma1942Reads
	var used int64
	var buf [32 * 44]byte
	for base := 0; base < len(lists); base += 16 {
		var lo, hi uint32
		resolved := map[uint32]struct{}{}
		for _, ids := range lists[base:min(base+16, len(lists))] {
			eligible := 0
			for j := len(ids) - 1; j >= 0 && eligible < 64; j-- {
				id := ids[j]
				if _, ok := resolved[id]; ok {
					if id%4 != 0 {
						eligible++
					}
					continue
				}
				resolved[id] = struct{}{}
				var row []byte
				if id >= lo && id < hi && mode != 0 {
					row = buf[(id-lo)*44 : (id-lo+1)*44]
				} else {
					lo, hi = id, id+1
					switch mode {
					case 1:
						lo = id - min(id-1, 15)
					case 2:
						if j > 0 && id-ids[j-1] <= 8 {
							lo = id - min(id-1, 15)
						}
					case 3:
						// Batch only a short descending streak of next uncached
						// ordinals, bounding both the gaps and the total span.
						for k := j - 1; k >= 0 && id-ids[k] < 32 && lo-ids[k] <= 4; k-- {
							if _, seen := resolved[ids[k]]; !seen {
								lo = ids[k]
							}
						}
					}
					n, e := f.ReadAt(buf[:(hi-lo)*44], int64(lo-1)*44)
					if e != nil {
						panic(fmt.Sprint("short catalog fixture: ", e))
					}
					m.calls++
					m.bytes += int64(n)
					row = buf[(id-lo)*44 : (id-lo+1)*44]
				}
				if binary.LittleEndian.Uint32(row) != id {
					panic("wrong catalog row")
				}
				used++
				// Fold all requested records in sequence, not unused trial rows.
				m.digest = m.digest*131 + int64(binary.LittleEndian.Uint64(row[4:])) + int64(binary.LittleEndian.Uint64(row[36:]))
				if id%4 != 0 {
					eligible++
				}
			}
		}
	}
	return m, used
}
