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
	"syscall"
	"testing"
	"time"
)

func ma1922OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1922CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1922OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1922CatalogVerifyScratchExact(t *testing.T) {

	for _, n := range []int{4, 64, 2048, 32767, 32768, 32769, 131072} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "catalog.zsc")
			f, e := os.Create(name)
			ma1922OK(t, e)
			h := sha256.New()
			w := bufio.NewWriter(io.MultiWriter(f, h))
			header := binary.LittleEndian.AppendUint64([]byte("ZSC1"), 920)
			_, e = w.Write(header)
			ma1922OK(t, e)
			for i := range n {
				var row [44]byte
				binary.LittleEndian.PutUint32(row[:4], uint32(i+1))
				sum := sha256.Sum256(row[:4])
				copy(row[4:36], sum[:])
				binary.LittleEndian.PutUint64(row[36:], uint64(i*31%256000))
				_, e = w.Write(row[:])
				ma1922OK(t, e)
			}
			ma1922OK(t, w.Flush())
			ma1922OK(t, f.Close())
			report := authSimilarityStageReport{Objects: uint32(n), Generation: 920, CatalogSHA: fmt.Sprintf("%x", h.Sum(nil))}
			f, e = os.Open(name)
			ma1922OK(t, e)
			defer f.Close()
			count := 1
			for rep := range 1 {
				for step := range 1 {
					mode := (rep + step) % 4

					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1922CPU(t)
					start := time.Now()
					for range count {
						_, e := f.Seek(0, 0)
						ma1922OK(t, e)
						ma1922OK(t, verifyAuthSimilarityCatalog(f, report))
					}
					wall := time.Since(start).Nanoseconds()
					cpu = ma1922CPU(t) - cpu
					runtime.ReadMemStats(&b)
					t.Logf("MA1922 row entries=%d mode=%d rep=%d cycles=%d alloc=%d cpu_ns=%d wall_ns=%d", n, mode, rep, count, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
