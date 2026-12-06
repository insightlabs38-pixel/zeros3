package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type lr120Sink struct {
	n, bytes int
	delay    bool
	done     bool
}

func (s *lr120Sink) Put(_ [32]byte, b []byte) error {
	s.n++
	s.bytes += len(b)
	if s.delay && s.n%16 == 0 {
		time.Sleep(120 * time.Microsecond)
	}
	return nil
}
func (s *lr120Sink) Flush() error { s.done = true; return nil }
func (*lr120Sink) Abort()         {}

type lr120ReadLimit struct{ base io.Reader }

func (r lr120ReadLimit) Read(b []byte) (int, error) {
	if len(b) > 24<<10 {
		b = b[:24<<10]
	}
	runtime.Gosched()
	return r.base.Read(b)
}
func TestLR120IngestDemandLeasePanel(t *testing.T) {
	rel, e := os.ReadFile(filepath.Join(os.Getenv("LR119_CORPUS"), "curl-8.13.0.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	s := &Store{}
	for _, n := range []int{2 << 20, 32 << 20, 96 << 20} {
		b := make([]byte, n)
		for i := 0; i < len(b); i += len(rel) {
			copy(b[i:], rel)
		}
		wantSHA, wantMD := sha256.Sum256(b), md5.Sum(b)
		opt := ingestOptions{size: int64(n)}
		for _, shape := range []string{"resident", "fragmented", "slow-sink"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				var want []chunkRef
				for rep := range 4 {
					for step := range 5 {
						mode := (rep + step) % 5
						initial := []int{6, 0, 2, -3, -4}[mode]
						var source io.Reader = bytes.NewReader(b)
						if shape == "fragmented" {
							source = lr120ReadLimit{source}
						}
						sink := &lr120Sink{delay: shape == "slow-sink"}
						var leases int
						runtime.GC()
						var first, last runtime.MemStats
						runtime.ReadMemStats(&first)
						at := time.Now()
						out, e := s.lr120Ingest(source, true, opt, sink, initial, &leases)
						ns := time.Since(at).Nanoseconds()
						runtime.ReadMemStats(&last)
						if e != nil || out.objSHA256 != wantSHA || out.etagMD5 != wantMD || !sink.done || sink.bytes != n || leases < 1 || leases > 6 {
							t.Fatal("ingest changed", e, sink, leases)
						}
						if want == nil {
							want = out.chunks
						} else if !reflect.DeepEqual(want, out.chunks) {
							t.Fatal("cut order changed")
						}
						fmt.Printf("LR120LEASE %d %s %d %d %d %d %d %d\n", n, shape, rep, mode, leases, leases*pipeBufBytes, ns, last.TotalAlloc-first.TotalAlloc)
					}
				}
			})
		}
	}
}
