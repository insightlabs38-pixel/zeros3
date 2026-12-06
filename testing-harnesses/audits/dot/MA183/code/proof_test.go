package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"reflect"
	"testing"
)

type ma183PinSink struct {
	n   int
	buf int64
}

func (s *ma183PinSink) Put(_ [32]byte, b []byte) error { s.n++; s.buf += int64(len(b)); return nil }
func (*ma183PinSink) Flush() error                     { return nil }
func (*ma183PinSink) Abort()                           {}
func TestMA183KnownSpansActualPinnedAndMissingStorage(t *testing.T) {
	bytesBody := bytes.Repeat([]byte("verified local recut equivalence and fallback\x00"), 150000)
	want := sha256.Sum256(bytesBody)
	for _, present := range []bool{true, false} {
		t.Run(fmt.Sprint(present), func(t *testing.T) {
			source, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer source.Close()
			partsBody, e := source.ingestStream(bytes.NewReader(bytesBody), false, ingestOptions{size: int64(len(bytesBody))})
			if e != nil {
				t.Fatal(e)
			}
			if e = partsBody.finishIngest(); e != nil {
				t.Fatal(e)
			}
			target := source
			if !present {
				target, e = OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer target.Close()
			}
			parts := []*multipartPart{{size: partsBody.size, chunks: partsBody.chunks}}
			rd := &multipartReader{s: source, parts: parts}
			rd.handles.ordinary165 = true
			rd.handles.data165 = &packDataScratch165{limit: cdcMaxChunkSize}
			defer rd.handles.close()
			m := &multipartSpans{parts: parts}
			calls, hits := 0, 0
			var last int64 = -1
			known := func(off, n int64) ([32]byte, bool) {
				if off <= last {
					panic("nonordered verified cursor")
				}
				last = off
				calls++
				h, ok := m.known(off, n)
				if ok {
					hits++
				}
				return h, ok
			}
			sink := &ma183PinSink{}
			got, e := target.ingestPipelinedTo(rd, false, ingestOptions{size: int64(len(bytesBody)), known: known}, sink)
			if e != nil || got.objSHA256 != want || !reflect.DeepEqual(got.chunks, partsBody.chunks) {
				t.Fatal("exact native re-cut changed", e)
			}
			if calls != len(got.chunks) || hits != len(got.chunks) || (present && sink.n != 0) || (!present && sink.n != len(got.chunks)) {
				t.Fatal("presence fallback changed", present, calls, hits, sink.n)
			}
		})
	}
}
func TestMA183NormalProbeWithBothHashes(t *testing.T) {
	b := bytes.Repeat([]byte("regular signed upload still uses whole digests"), 70000)
	sink := &ma183PinSink{}
	got, e := (&Store{}).ingestPipelinedTo(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))}, sink)
	if e != nil || got.objSHA256 != sha256.Sum256(b) || got.etagMD5 != md5.Sum(b) || sink.buf != int64(len(b)) {
		t.Fatal(e)
	}
}

var _ io.Reader = (*multipartReader)(nil)
