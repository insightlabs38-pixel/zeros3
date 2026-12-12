//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type ma1916Partial struct {
	raw  *bytes.Reader
	step int
}

func (r ma1916Partial) ReadAt(p []byte, off int64) (int, error) {
	return r.raw.ReadAt(p[:min(r.step, len(p))], off)
}
func ma1916CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1916ExactMemoHoldout(t *testing.T) {
	defer func() { ma1916Mode = 0 }()
	var cache ma1916Memo
	if cache.alreadySaw(0) || !cache.alreadySaw(0) || cache.alreadySaw(64) || cache.alreadySaw(0) {
		t.Fatal("memo skipped an unseen value or introduced a false positive")
	}
	source, e := os.ReadFile(os.Getenv("MA1916_CORPUS"))
	if e != nil {
		t.Fatal(e)
	}
	if len(source) < 2<<20 {
		t.Fatal("short corpus")
	}
	repetitive := bytes.Repeat([]byte{14, 25, 92, 0, 25, 0, 14}, 1<<18)
	mixed := append(bytes.Clone(repetitive[:1<<20]), source[25:1<<20+25]...)
	zeros := make([]byte, 1<<20)
	for _, shape := range []struct {
		lane  string
		data  []byte
		count int
	}{
		{"archive", source[11 : 2<<20+57], 5}, {"repetitive", repetitive, 5}, {"mixed", mixed, 5}, {"zero-filled", zeros, 5},
	} {
		t.Run(shape.lane, func(t *testing.T) {
			expected := authFeatures(shape.data, 16)
			sha := sha256.Sum256(shape.data)
			for mode := range 3 {
				ma1916Mode = mode
				for _, span := range []int{1, 15, 16, 17, 1123, 4093, 8193} {
					// Small boundaries cover every carry alignment without changing
					// the caller's accepted partial/nonzero ReaderAt behavior.
					b := shape.data[:min(len(shape.data), 17033)]
					v, e := authSketchAt(ma1916Partial{bytes.NewReader(b), span}, int64(len(b)), 16)
					if e != nil || !slices.Equal(v, authFeatures(b, 16)) {
						t.Fatal("partial boundary output differed", mode, span, e)
					}
				}
			}
			for rep := range 4 {
				for step := range 3 {
					mode := (step + rep) % 3
					ma1916Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1916CPU(t)
					begin := time.Now()
					for range shape.count {
						reader := &authSimilaritySketchReader{src: bytes.NewReader(shape.data), hash: sha256.New()}
						v, e := authSketchAt(reader, int64(len(shape.data)), 16)
						if e != nil || !slices.Equal(v, expected) || [32]byte(reader.hash.Sum(nil)) != sha || reader.off != int64(len(shape.data)) {
							t.Fatal("driver changed rank, body proof, or consumed bytes", e)
						}
					}
					wall := time.Since(begin).Nanoseconds()
					cpu = ma1916CPU(t) - cpu
					runtime.ReadMemStats(&b)
					t.Logf("MA1916 row lane=%s mode=%d rep=%d bytes=%d iterations=%d alloc=%d cpu_ns=%d wall_ns=%d", shape.lane, mode, rep, len(shape.data), shape.count, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
	for _, n := range []int{0, 1, 15, 16, 17} {
		t.Run(fmt.Sprint("edge-", n), func(t *testing.T) {
			for _, k := range []int{1, 4, 16, 64} {
				for mode := range 3 {
					ma1916Mode = mode
					v, e := authSketchAt(bytes.NewReader(source[:n]), int64(n), k)
					if e != nil && e != io.EOF || !slices.Equal(v, authFeatures(source[:n], k)) {
						t.Fatal("edge disagrees", mode, k, e)
					}
				}
			}
		})
	}
}
