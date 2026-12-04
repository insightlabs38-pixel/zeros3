package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type ma33WriterTrace struct {
	seq             []byte
	calls, intended int
	retErr          error
}

func (w *ma33WriterTrace) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.intended {
		w.seq = binary.LittleEndian.AppendUint32(w.seq, uint32(len(p)))
		return 0, w.retErr
	}
	w.seq = binary.LittleEndian.AppendUint32(w.seq, uint32(len(p)))
	w.seq = append(w.seq, p...)
	return len(p), nil
}

// Compare actual flush boundaries and sticky writer errors, not just the
// concatenation, on normal valid public streams. (The stock tape is retained
// beside the candidate's and compared outside the binary.)
func TestMA33WriterTrace(t *testing.T) {
	wantErr := errors.New("normal synthetic output failure")
	for _, a := range ma33Archives(t) {
		if a.name == "curl" && os.Getenv("MA33_INCLUDE_CURL") != "1" {
			continue
		}
		h, st, e := splitTranslationGzip(a.gz)
		if e != nil {
			t.Fatal(e)
		}
		wire := a.gz[h : len(a.gz)-8]
		for _, stop := range []int{0, 1, 2} {
			trace := &ma33WriterTrace{intended: stop, retErr: wantErr}
			e = st.Replay(trace)
			if stop > 0 && trace.calls == stop {
				if !errors.Is(e, wantErr) {
					t.Fatalf("sticky write failure was lost: %v", e)
				}
			} else if e != nil {
				t.Fatal(e)
			}
			t.Logf("MA33OUT %s replay stop=%d calls=%d seq=%x", a.name, stop, trace.calls, sha256.Sum256(trace.seq))
			trace = &ma33WriterTrace{intended: stop, retErr: wantErr}
			win := repDFNewWindow(32768)
			sink := &ma33Sink{w: win, wr: repDFNewStreamWriter(trace)}
			result, e := repDFStreamParse(bytes.NewReader(wire), win, sink, repDFOptions{})
			if e == nil {
				e = sink.wr.Finish(result.TailPadBits, result.TailPadLen)
			}
			if stop > 0 && trace.calls == stop {
				if !errors.Is(e, wantErr) {
					t.Fatalf("stream write failure was lost: %v", e)
				}
			} else if e != nil {
				t.Fatal(e)
			}
			t.Logf("MA33OUT %s stream stop=%d calls=%d seq=%x", a.name, stop, trace.calls, sha256.Sum256(trace.seq))
		}
	}
}
func BenchmarkMA33Writer(b *testing.B) {
	for _, a := range ma33Archives(b) {
		if a.name == "curl" && strings.TrimSpace(os.Getenv("MA33_BENCH_CURL")) != "1" {
			continue
		}
		b.Run(a.name, func(b *testing.B) {
			_, st, e := splitTranslationGzip(a.gz)
			if e != nil {
				b.Fatal(e)
			}
			b.SetBytes(int64(len(a.gz)))
			b.ReportAllocs()
			startCPU := ma33CPU()
			defer ma33ReportCPU(b, startCPU)
			for b.Loop() {
				if e = st.Replay(io.Discard); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
