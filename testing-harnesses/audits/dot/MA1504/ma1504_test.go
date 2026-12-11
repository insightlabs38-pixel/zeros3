package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1504CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1504InterleavedRawProofCoRead(t *testing.T) {
	for _, name := range []string{"large", "mixed", "tiny"} {
		f, n, id := ma1502Fixtures(t, name)
		ref, e := buildRemoteReadIndex(f, n, id, 16379)
		mustOK(t, e)
		want := sha256.Sum256(ref)
		// File pages are warm in both arms. A fresh ReaderAt meter covers each
		// invocation. Measure userspace and kernel CPU independently of wall time.
		for p := 0; p < 7; p++ {
			for j := 0; j < 2; j++ {
				which := (p + j) % 2
				fn := buildRemoteReadIndex
				if which == 1 {
					fn = ma1502CoRead
				}
				_, e := io.Copy(io.Discard, io.NewSectionReader(f, 0, n))
				mustOK(t, e)
				runtime.GC()
				meter := ma1502Meter{from: f}
				before := ma1504CPU(t)
				st := time.Now()
				data, e := fn(&meter, n, id, 16379)
				wall := time.Since(st)
				cpu := ma1504CPU(t) - before
				if e != nil || sha256.Sum256(data) != want || !bytes.Equal(ref, data) {
					t.Fatal("sidecar bytes or proof differs", name, which, e)
				}
				t.Logf("MA1504 exact shape=%s pair=%d arm=%d wall_ns=%d process_cpu_ns=%d bytes=%d calls=%d",
					name, p, which, wall.Nanoseconds(), cpu, meter.bytes, meter.calls)
			}
		}
	}
}
