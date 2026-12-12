//go:build linux

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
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

func ma1925OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1925CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1925OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1925RunResidencyFullQuery(t *testing.T) {
	defer func() { ma1925Mode = 0 }()
	root := t.TempDir()
	const n = 262144
	const gen = 25192
	report := authSimilarityStageReport{Directory: root, Objects: n, Generation: gen}
	f, e := os.Create(filepath.Join(root, "catalog.zsc"))
	ma1925OK(t, e)
	h := sha256.New()
	w := bufio.NewWriter(io.MultiWriter(f, h))
	_, e = w.Write(binary.LittleEndian.AppendUint64([]byte("ZSC1"), gen))
	ma1925OK(t, e)
	for i := 1; i <= n; i++ {
		var row [44]byte
		binary.LittleEndian.PutUint32(row[:4], uint32(i))
		sum := sha256.Sum256(row[:4])
		copy(row[4:36], sum[:])
		binary.LittleEndian.PutUint64(row[36:], uint64(i%12345))
		_, e = w.Write(row[:])
		ma1925OK(t, e)
	}
	ma1925OK(t, w.Flush())
	ma1925OK(t, f.Sync())
	ma1925OK(t, f.Close())
	report.CatalogSHA = fmt.Sprintf("%x", h.Sum(nil))
	counts := []int{262144, 24, 65536, 262144, 4096, 65536, 262144, 262144}
	for range authSimilarityCachedDirectories {
		counts = append(counts, 4096)
	}
	feature := make([]uint64, len(counts))
	for run, count := range counts {
		entries := make([]authSimilarityEntry, count)
		for i := range count {
			entries[i] = authSimilarityEntry{uint64(i+1)*0x9e3779b97f4a7c15 + uint64(run)<<24, uint32(i + 1)}
		}
		feature[run] = entries[count/2].feature
		desc, e := writeAuthSimilarityStageRun(root, gen, entries)
		ma1925OK(t, e)
		report.Runs = append(report.Runs, desc)
	}
	expect, e := openAuthSimilarityQuery(report)
	ma1925OK(t, e)
	expected := make([][]uint32, len(feature))
	for i, v := range feature {
		expected[i], e = expect.runs[i].lookup(v, 8)
		ma1925OK(t, e)
	}
	expect.close()
	for rep := range 4 {
		for step := range 3 {
			mode := [...]int{0, 2, 3}[(rep+step)%3]
			ma1925Mode = mode
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			c := ma1925CPU(t)
			at := time.Now()
			q, e := openAuthSimilarityQuery(report)
			ma1925OK(t, e)
			cpu := ma1925CPU(t) - c
			wall := time.Since(at).Nanoseconds()
			runtime.ReadMemStats(&b)
			for i, w := range feature {
				v, e := q.runs[i].lookup(w, 8)
				ma1925OK(t, e)
				if !slices.Equal(expected[i], v) {
					t.Fatal("posting answer differed")
				}
				if (len(q.runs[i].directory) != 0) != (i >= len(counts)-authSimilarityCachedDirectories) {
					t.Fatal("retained directory policy changed")
				}
				if fmt.Sprintf("%x", q.runs[i].digest) != report.Runs[i].SHA256 {
					t.Fatal("generation digest changed")
				}
			}
			for _, id := range []uint32{1, 12345, n} {
				var v [4]byte
				binary.LittleEndian.PutUint32(v[:], id)
				key, sz, e := q.content(id)
				ma1925OK(t, e)
				if key != sha256.Sum256(v[:]) || sz != int64(id%12345) {
					t.Fatal("catalog answer differed")
				}
			}
			q.close()
			t.Logf("MA1925 row mode=%d rep=%d runs=%d old=%d cpu_ns=%d wall_ns=%d alloc=%d", mode, rep, len(counts), 8, cpu, wall, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
