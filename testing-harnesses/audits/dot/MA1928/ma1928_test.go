//go:build linux

package main

import (
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1928OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1928CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1928OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1928DenseAndSparseFilesStayExact(t *testing.T) {
	defer func() { ma1928Mode = 0 }()
	const size = 16 << 20
	var wantHash [32]byte
	var gold []uint64
	for _, shape := range []string{"physically-sparse", "dense-zero-files"} {
		t.Run(shape, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "object.data")
			f, e := os.Create(path)
			ma1928OK(t, e)
			ma1928OK(t, f.Truncate(size))
			if shape == "dense-zero-files" {
				z := make([]byte, 256<<10)
				for off := int64(0); off < size; off += int64(len(z)) {
					_, e = f.WriteAt(z, off)
					ma1928OK(t, e)
				}
			}
			for i, off := range []int64{87, (1 << 20) - 17, (7 << 20) + 21, size - 8192} {
				payload := make([]byte, 127)
				for j := range payload {
					payload[j] = byte(j*17 + i*13)
				}
				_, e = f.WriteAt(payload, off)
				ma1928OK(t, e)
			}
			ma1928OK(t, f.Sync())
			ma1928OK(t, f.Close())
			f, e = os.Open(path)
			ma1928OK(t, e)
			defer f.Close()
			fi, e := f.Stat()
			ma1928OK(t, e)
			blocks := fi.Sys().(*syscall.Stat_t).Blocks * 512
			if shape == "physically-sparse" && (blocks <= 0 || blocks >= size/2) {
				t.Fatal("sparse fixture was not sparse", blocks)
			}
			if shape == "dense-zero-files" && blocks < size {
				t.Fatal("dense fixture was not allocated", blocks)
			}
			r := sha256.New()
			read, e := io.Copy(r, io.NewSectionReader(f, 0, size))
			ma1928OK(t, e)
			if read != size {
				t.Fatal("short input")
			}
			digest := [32]byte(r.Sum(nil))
			if gold == nil {
				wantHash = digest
				ma1928Mode = 0
				gold, e = authSketchAt(f, size, 16)
				ma1928OK(t, e)
			}
			if wantHash != digest {
				t.Fatal("physical layouts changed bytes")
			}
			for rep := range 4 {
				for step := range 2 {
					mode := (rep + step) % 2
					ma1928Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1928CPU(t)
					start := time.Now()
					src := &authSimilaritySketchReader{src: f, hash: sha256.New()}
					v, e := authSketchAt(src, size, 16)
					ma1928OK(t, e)
					wall := time.Since(start).Nanoseconds()
					cpu := ma1928CPU(t) - c
					runtime.ReadMemStats(&b)
					if !slices.Equal(v, gold) || src.off != size || [32]byte(src.hash.Sum(nil)) != wantHash {
						t.Fatal("full-file authentication or sketch differed")
					}
					t.Logf("MA1928 row shape=%s mode=%d rep=%d logical=%d allocated_file=%d cpu_ns=%d wall_ns=%d alloc=%d", shape, mode, rep, size, blocks, cpu, wall, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
