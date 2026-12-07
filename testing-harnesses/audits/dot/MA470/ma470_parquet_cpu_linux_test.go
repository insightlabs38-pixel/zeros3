package main

import (
	"io"
	"path/filepath"
	"syscall"
	"testing"
)

func ma470CPU(t testing.TB) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func BenchmarkMA470NativeCPU(b *testing.B) {
	for _, f := range ma465Files {
		b.Run(filepath.Base(f), func(b *testing.B) {
			b.Setenv("ZEROS3_PQ_WORKERS", "1")
			data, raw, get, lim, _ := ma465Prepare(b, f)
			b.SetBytes(int64(len(data)))
			start := ma470CPU(b)
			for b.Loop() {
				if e := repPQDecode(io.Discard, raw, get, lim); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(ma470CPU(b)-start)/float64(b.N), "CPU-ns/op")
		})
	}
}
