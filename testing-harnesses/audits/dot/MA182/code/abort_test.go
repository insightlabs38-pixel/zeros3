package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"testing"
)

var ma182Err = errors.New("test ingest interruption")

type ma182Reader struct {
	payload  []byte
	at, stop int
}

func (r *ma182Reader) Read(dst []byte) (int, error) {
	if r.at >= r.stop {
		return 0, ma182Err
	}
	n := copy(dst, r.payload[r.at:r.stop])
	r.at += n
	return n, nil
}

type ma182Sink struct {
	fail             int
	n, bytes         int
	flushed, aborted bool
	boom             bool
}

func (s *ma182Sink) Put(_ [32]byte, b []byte) error {
	s.n++
	s.bytes += len(b)
	if s.boom {
		panic(ma182Err)
	}
	if s.fail == 1 {
		return ma182Err
	}
	return nil
}
func (s *ma182Sink) Flush() error {
	if s.fail == 2 {
		return ma182Err
	}
	s.flushed = true
	return nil
}
func (s *ma182Sink) Abort() { s.aborted = true }
func ma182Body() []byte {
	blob := make([]byte, 3<<20)
	var x uint64 = 9013
	for i := range blob {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		blob[i] = byte(x)
	}
	return blob
}
func ma182RunFail(t testing.TB, blob []byte, mode string) {
	t.Helper()
	var r io.Reader = bytes.NewReader(blob)
	sink := &ma182Sink{}
	switch mode {
	case "initial-read":
		r = &ma182Reader{payload: blob}
	case "late-read":
		r = &ma182Reader{payload: blob, stop: 2 << 20}
	case "sink-put":
		sink.fail = 1
	case "sink-flush":
		sink.fail = 2
	}
	opt := ingestOptions{size: int64(len(blob))}
	_, e := (&Store{}).ingestPipelinedTo(r, true, opt, sink)
	if !errors.Is(e, ma182Err) || !sink.aborted || sink.flushed {
		t.Fatalf("changed failure %s error=%v sink=%+v", mode, e, sink)
	}
}
func TestMA182IngestAbortAndRecovery(t *testing.T) {
	blob := ma182Body()
	for _, mode := range []string{"initial-read", "late-read", "sink-put", "sink-flush"} {
		t.Run(mode, func(t *testing.T) {
			for range 12 {
				ma182RunFail(t, blob, mode)
			}
		})
	}
	func() {
		sink := &ma182Sink{boom: true}
		defer func() {
			if recover() != ma182Err || !sink.aborted {
				t.Fatal("sink panic not preserved")
			}
		}()
		_, _ = (&Store{}).ingestPipelinedTo(bytes.NewReader(blob), true, ingestOptions{size: int64(len(blob))}, sink)
	}()
	for _, withMD5 := range []bool{false, true} {
		sink := &ma182Sink{}
		got, e := (&Store{}).ingestPipelinedTo(bytes.NewReader(blob), withMD5, ingestOptions{size: int64(len(blob))}, sink)
		if e != nil || got.objSHA256 != sha256.Sum256(blob) || (withMD5 && got.etagMD5 != md5.Sum(blob)) || !sink.flushed || sink.bytes != len(blob) {
			t.Fatal("ingest did not recover", e, sink)
		}
	}
}
func BenchmarkMA182AbortBuffers(b *testing.B) {
	blob := ma182Body()
	for _, mode := range []string{"initial-read", "late-read", "sink-put", "sink-flush"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma182RunFail(b, blob, mode)
			}
		})
	}
	b.Run("success", func(b *testing.B) {
		want := sha256.Sum256(blob)
		b.ReportAllocs()
		for b.Loop() {
			sink := &ma182Sink{}
			got, e := (&Store{}).ingestPipelinedTo(bytes.NewReader(blob), true, ingestOptions{size: int64(len(blob))}, sink)
			if e != nil || got.objSHA256 != want || !sink.flushed {
				b.Fatal(fmt.Sprint(e, sink))
			}
		}
	})
}
