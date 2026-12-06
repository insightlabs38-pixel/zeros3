package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type lr119Sink struct {
	n, bytes int
	flushed  bool
}

func (s *lr119Sink) Put(_ [32]byte, b []byte) error { s.n++; s.bytes += len(b); return nil }
func (s *lr119Sink) Flush() error                   { s.flushed = true; return nil }
func (*lr119Sink) Abort()                           {}
func lr119CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		return 0
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func lr119Input(t *testing.T, f string, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	switch f {
	case "real":
		rel, e := os.ReadFile(filepath.Join(os.Getenv("LR119_CORPUS"), "curl-8.13.0.tar.gz"))
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < len(b); i += len(rel) {
			copy(b[i:], rel)
		}
	case "random":
		x := uint64(0x123456789abc)
		for i := range b {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			b[i] = byte(x)
		}
	}
	return b
}
func TestLR119IngestWorkerTopology(t *testing.T) {
	s := &Store{}
	for _, f := range []string{"zero", "real", "random"} {
		for _, size := range []int{8 << 20, 64 << 20} {
			t.Run(fmt.Sprintf("%s-%d", f, size), func(t *testing.T) {
				b := lr119Input(t, f, size)
				wantSHA := sha256.Sum256(b)
				wantMD := md5.Sum(b)
				opt := ingestOptions{size: int64(size)}
				native, e := s.ingestPipelinedTo(bytes.NewReader(b), true, opt, &lr119Sink{})
				if e != nil || native.objSHA256 != wantSHA || native.etagMD5 != wantMD {
					t.Fatal(e)
				}
				for rep := range 5 {
					for step := range 5 {
						mode := (rep + step) % 5
						runtime.GC()
						var a, c runtime.MemStats
						runtime.ReadMemStats(&a)
						measured := lr119CPU()
						at := time.Now()
						sink := &lr119Sink{}
						var got ingestResult
						if mode == 0 {
							got, e = s.ingestPipelinedTo(bytes.NewReader(b), true, opt, sink)
						} else {
							fused := mode == 1 || mode == 3
							workers := 2
							if mode == 2 || mode == 3 {
								workers = 1
							}
							buffers := 6
							if mode == 4 {
								buffers = 3
							}
							got, e = s.lr119Ingest(bytes.NewReader(b), true, opt, sink, fused, workers, buffers)
						}
						elapsed := time.Since(at).Nanoseconds()
						cpu := lr119CPU() - measured
						runtime.ReadMemStats(&c)
						if e != nil || !sink.flushed || sink.bytes != len(b) || sink.n != len(native.chunks) || got.objSHA256 != wantSHA || got.etagMD5 != wantMD || !reflect.DeepEqual(got.chunks, native.chunks) {
							t.Fatal("chunking or digest differs", mode, e, sink)
						}
						fmt.Printf("LR119PIPE %s %d %d %d %d %d %d %d\n", f, size, rep, mode, sink.n, elapsed, cpu, c.TotalAlloc-a.TotalAlloc)
					}
				}
			})
		}
	}
}
