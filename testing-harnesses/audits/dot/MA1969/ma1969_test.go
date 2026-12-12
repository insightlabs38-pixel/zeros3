//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1964CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1969MonotoneSortGuard(t *testing.T) {
	file := os.Getenv("MA1969_CORPUS")
	source, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	const max = 1 << 20
	pool := make([]bundleChunkDesc, max)
	for i := range max {
		var b [268]byte
		start := (i * 71791) % (len(source) - 256)
		copy(b[:], source[start:start+256])
		binary.LittleEndian.PutUint64(b[256:], uint64(i))
		pool[i] = bundleChunkDesc{sha: sha256.Sum256(b[:]), length: uint32(1 + (i*7177)%(256<<10))}
	}
	for _, n := range []int{1 << 14, 1 << 16, 1 << 18, 1 << 20} {
		for _, shape := range []string{"spread", "sorted", "reverse", "nearly-sorted", "nearly-reverse", "repeat"} {
			work := make([]bundleChunkDesc, n)
			input := make([]bundleChunkDesc, n)
			for i := range input {
				j := (i * 71723) & (n - 1)
				if shape == "repeat" {
					j &= (n / 16) - 1
				}
				input[i] = pool[j]
			}
			if shape == "sorted" || shape == "reverse" || shape == "nearly-sorted" || shape == "nearly-reverse" {
				slices.SortFunc(input, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })
				if shape == "reverse" || shape == "nearly-reverse" {
					slices.Reverse(input)
				}
				if shape == "nearly-sorted" || shape == "nearly-reverse" {
					for k := range n / 400 {
						i, j := (k*576835+28721)&(n-1), (k*25197+117)&(n-1)
						input[i], input[j] = input[j], input[i]
					}
				}
			}
			exact, e := planBundleChunks(slices.Clone(input))
			if e != nil {
				t.Fatal(e)
			}
			for rep := range 4 {
				for step := range 2 {
					mode := (rep + step) % 2
					copy(work, input)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1964CPU(t)
					now := time.Now()
					var got []bundleChunkDesc
					var e error
					switch mode {
					case 0:
						got, e = planBundleChunks(work)
					case 1:
						got, e = ma1969Plan(work, 1)
					}
					cpu := ma1964CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					if e != nil || !slices.Equal(got, exact) {
						t.Fatal("canonical plan changed", n, shape, mode, e)
					}
					t.Logf("MA1969 row corpus=%s shape=%s n=%d mode=%d rep=%d cpu_ns=%d wall_ns=%d alloc=%d", filepath.Base(file), shape, n, mode, rep, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
}
