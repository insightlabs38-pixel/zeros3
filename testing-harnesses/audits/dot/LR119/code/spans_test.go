package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func lr119ExistingParts(t *testing.T, s *Store, b []byte, cuts []int) []*multipartPart {
	t.Helper()
	var p []*multipartPart
	a := 0
	for _, z := range append(cuts, len(b)) {
		ing, e := s.ingestStream(bytes.NewReader(b[a:z]), false, ingestOptions{size: int64(z - a)})
		if e != nil {
			t.Fatal(e)
		}
		if e = ing.finishIngest(); e != nil {
			t.Fatal(e)
		}
		p = append(p, &multipartPart{size: ing.size, chunks: ing.chunks})
		a = z
	}
	return p
}
func lr119NearestCut(t *testing.T, b []byte, near int) int {
	t.Helper()
	ch := newCDCChunker(bytes.NewReader(b))
	defer ch.release()
	off := 0
	for off < near {
		part, e := ch.nextView()
		if e != nil {
			t.Fatal(e)
		}
		off += len(part)
	}
	return off
}
func TestLR119VerifiedMultipartSpanReuse(t *testing.T) {
	for _, shape := range []string{"real-aligned", "real-shift", "zero-shift"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			family := "real"
			if shape == "zero-shift" {
				family = "zero"
			}
			b := lr119Input(t, family, 48<<20)
			c1, c2 := lr119NearestCut(t, b, 16<<20), lr119NearestCut(t, b, 32<<20)
			if shape != "real-aligned" {
				c1 += 47
				c2 += 123
			}
			parts := lr119ExistingParts(t, s, b, []int{c1, c2})
			want := sha256.Sum256(b)
			var truth []chunkRef
			for rep := range 5 {
				for step := range 2 {
					mode := (rep + step) % 2
					rd := &multipartReader{s: s, parts: parts}
					rd.handles.ordinary165 = true
					scratch := packDataScratch165{limit: cdcMaxChunkSize}
					rd.handles.data165 = &scratch
					span := &multipartSpans{parts: parts}
					queries, hits := 0, 0
					opt := ingestOptions{size: int64(len(b)), known: func(off, n int64) ([32]byte, bool) {
						queries++
						sum, ok := span.known(off, n)
						if ok {
							hits++
						}
						return sum, ok
					}}
					runtime.GC()
					sink := &lr119Sink{}
					at := time.Now()
					var got ingestResult
					if mode == 0 {
						got, e = s.ingestPipelinedTo(rd, false, opt, sink)
					} else {
						got, e = s.lr119Ingest(rd, false, opt, sink, false, 2, 6)
					}
					elapsed := time.Since(at).Nanoseconds()
					rd.handles.close()
					if e != nil || got.objSHA256 != want || got.size != int64(len(b)) {
						t.Fatal("native stream proof changed", e)
					}
					if truth == nil {
						truth = got.chunks
					} else if !reflect.DeepEqual(truth, got.chunks) {
						t.Fatal("canonical recuts changed")
					}
					if mode == 0 && (queries != 0 || hits != 0) || mode == 1 && (queries != len(truth) || sink.n+hits != len(truth)) {
						t.Fatal("wrong counters", mode, queries, hits, sink.n, len(truth))
					}
					fmt.Printf("LR119SPAN %s %d %d %d %d %d %d %d\n", shape, rep, mode, len(truth), queries, hits, sink.n, elapsed)
				}
			}
		})
	}
}
