package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestLR119MultipartNativeSinks(t *testing.T) {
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
			run := func(mode int) (ns, cpu int64) {
				rd := &multipartReader{s: s, parts: parts}
				rd.handles.ordinary165 = true
				scratch := packDataScratch165{limit: cdcMaxChunkSize}
				rd.handles.data165 = &scratch
				defer rd.handles.close()
				span := &multipartSpans{parts: parts}
				opt := ingestOptions{size: int64(len(b)), known: span.known}
				prev := ingestAblate.noPipe
				defer func() { ingestAblate.noPipe = prev }()
				at := time.Now()
				before := lr119CPU()
				var got ingestResult
				switch mode {
				case 0:
					got, e = s.ingestPipelined(rd, false, opt)
				case 1:
					ingestAblate.noPipe = true
					got, e = s.ingestStream(rd, false, opt)
				case 2:
					got, e = s.lr119Ingest(rd, false, opt, looseSink{s.newCASBatch()}, false, 2, 6)
				}
				ns = time.Since(at).Nanoseconds()
				cpu = lr119CPU() - before
				if e != nil || got.objSHA256 != want || got.size != int64(len(b)) {
					t.Fatal("native recut proof changed", e)
				}
				if truth == nil {
					truth = got.chunks
				} else if !reflect.DeepEqual(truth, got.chunks) {
					t.Fatal("recut boundaries changed")
				}
				return
			}
			// Prime the same real canonical chunks before the paired deduplicating lane.
			run(0)
			for rep := range 6 {
				for step := range 3 {
					mode := (rep + step) % 3
					runtime.GC()
					ns, cpu := run(mode)
					fmt.Printf("LR119SINK %s %d %d %d %d %d\n", shape, rep, mode, len(truth), ns, cpu)
				}
			}
		})
	}
}
