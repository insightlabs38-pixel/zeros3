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

type ma1908Partial struct {
	raw  *bytes.Reader
	step int
}

func (r ma1908Partial) ReadAt(p []byte, off int64) (int, error) {
	return r.raw.ReadAt(p[:min(r.step, len(p))], off)
}
func ma1908CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1908SketchChainHoldout(t *testing.T) {
	defer func() { ma1908Mode = 0 }()
	source, e := os.ReadFile(os.Getenv("MA1908_CORPUS"))
	if e != nil {
		t.Fatal(e)
	}
	if len(source) < 2<<20 {
		t.Fatal("short corpus")
	}
	repetitive := bytes.Repeat([]byte{14, 25, 92, 0, 25, 0, 14}, 1<<18)
	for _, shape := range []struct {
		lane  string
		data  []byte
		count int
	}{
		{"unaligned-small", source[19:4170], 128}, {"archive", source[11 : 1<<20+143], 5}, {"repetitive", repetitive, 5},
	} {
		t.Run(shape.lane, func(t *testing.T) {
			expected := authFeatures(shape.data, 16)
			sha := sha256.Sum256(shape.data)
			for mode := range 5 {
				ma1908Mode = mode
				for _, span := range []int{1, 15, 16, 17, 1123, 4093, 8193} {
					// Small boundaries cover every carry alignment without changing
					// the caller's accepted partial/nonzero ReaderAt behavior.
					b := shape.data[:min(len(shape.data), 17033)]
					v, e := authSketchAt(ma1908Partial{bytes.NewReader(b), span}, int64(len(b)), 16)
					if e != nil || !slices.Equal(v, authFeatures(b, 16)) {
						t.Fatal("partial boundary output differed", mode, span, e)
					}
				}
			}
			for rep := range 4 {
				for step := range 4 {
					mode := 1 + (step+rep)%4
					ma1908Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1908CPU(t)
					begin := time.Now()
					for range shape.count {
						reader := &authSimilaritySketchReader{src: bytes.NewReader(shape.data), hash: sha256.New()}
						v, e := authSketchAt(reader, int64(len(shape.data)), 16)
						if e != nil || !slices.Equal(v, expected) || [32]byte(reader.hash.Sum(nil)) != sha || reader.off != int64(len(shape.data)) {
							t.Fatal("driver changed rank, body proof, or consumed bytes", e)
						}
					}
					wall := time.Since(begin).Nanoseconds()
					cpu = ma1908CPU(t) - cpu
					runtime.ReadMemStats(&b)
					t.Logf("MA1908 row lane=%s mode=%d rep=%d bytes=%d iterations=%d alloc=%d cpu_ns=%d wall_ns=%d", shape.lane, mode, rep, len(shape.data), shape.count, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
	for _, n := range []int{0, 1, 15, 16, 17} {
		t.Run(fmt.Sprint("edge-", n), func(t *testing.T) {
			for _, k := range []int{1, 4, 16, 64} {
				for mode := range 5 {
					ma1908Mode = mode
					v, e := authSketchAt(bytes.NewReader(source[:n]), int64(n), k)
					if e != nil && e != io.EOF || !slices.Equal(v, authFeatures(source[:n], k)) {
						t.Fatal("edge disagrees", mode, k, e)
					}
				}
			}
		})
	}
}
