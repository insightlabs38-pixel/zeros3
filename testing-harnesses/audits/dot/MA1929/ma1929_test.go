//go:build linux

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1929OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1929CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1929OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1929FullGenerationDirProof(t *testing.T) {
	defer func() { ma1929Mode = 0 }()
	store, e := OpenStore(t.TempDir())
	ma1929OK(t, e)
	defer store.Close()
	root := filepath.Join(store.root, "similarity-index", "generation-ma1929")
	ma1929OK(t, os.MkdirAll(root, 0700))
	const n = 262144
	const gen = 25192
	report := authSimilarityStageReport{Directory: root, Objects: n, LiveObjects: n, Generation: gen, Version: 2, Profile: 1, StoreID: store.formatSnapshot().StoreID}
	f, e := os.Create(filepath.Join(root, "catalog.zsc"))
	ma1929OK(t, e)
	h := sha256.New()
	w := bufio.NewWriter(io.MultiWriter(f, h))
	_, e = w.Write(binary.LittleEndian.AppendUint64([]byte("ZSC1"), gen))
	ma1929OK(t, e)
	for i := 1; i <= n; i++ {
		var row [44]byte
		binary.LittleEndian.PutUint32(row[:4], uint32(i))
		sum := sha256.Sum256(row[:4])
		copy(row[4:36], sum[:])
		binary.LittleEndian.PutUint64(row[36:], uint64(i%12345))
		_, e = w.Write(row[:])
		ma1929OK(t, e)
	}
	ma1929OK(t, w.Flush())
	ma1929OK(t, f.Sync())
	ma1929OK(t, f.Close())
	report.CatalogSHA = fmt.Sprintf("%x", h.Sum(nil))
	counts := []int{262144, 24, 65536, 262144, 4096, 65536, 262144, 262144}
	for range authSimilarityCachedDirectories {
		counts = append(counts, 4096)
	}
	for run, count := range counts {
		entries := make([]authSimilarityEntry, count)
		for i := range count {
			entries[i] = authSimilarityEntry{uint64(i+1)*0x9e3779b97f4a7c15 + uint64(run)<<24, uint32(i + 1)}
		}
		desc, e := writeAuthSimilarityStageRun(root, gen, entries)
		ma1929OK(t, e)
		report.Runs = append(report.Runs, desc)
	}

	raw, e := json.Marshal(report)
	ma1929OK(t, e)
	ma1929OK(t, os.WriteFile(filepath.Join(root, "index.json"), raw, 0600))
	base, e := store.readAuthSimilarityGeneration(filepath.Base(root))
	ma1929OK(t, e)
	expect, e := json.Marshal(base)
	ma1929OK(t, e)
	for rep := range 4 {
		for step := range 3 {
			mode := [...]int{0, 2, 3}[(rep+step)%3]
			ma1929Mode = mode
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			c := ma1929CPU(t)
			start := time.Now()
			got, e := store.readAuthSimilarityGeneration(filepath.Base(root))
			ma1929OK(t, e)
			cpu := ma1929CPU(t) - c
			wall := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&b)
			check, e := json.Marshal(got)
			ma1929OK(t, e)
			if !bytes.Equal(check, expect) || got.runBytes != base.runBytes {
				t.Fatal("verified generation receipt changed")
			}
			t.Logf("MA1929 row mode=%d rep=%d runs=%d cpu_ns=%d wall_ns=%d alloc=%d", mode, rep, len(counts), cpu, wall, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
