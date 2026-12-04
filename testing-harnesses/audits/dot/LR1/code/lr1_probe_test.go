package main

import (
	"bytes"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

func lr1Scalar(data []byte) int {
	d := data[:min(len(data), cdcMaxChunkSize)]
	var h uint64
	for i, b := range d {
		h = (h << 1) + gearTable[b]
		n := i + 1
		if n < cdcMinChunkSize {
			continue
		}
		mask := uint64(cdcMaskS)
		if n >= cdcTargetChunkSize {
			mask = cdcMaskL
		}
		if h&mask == 0 {
			return n
		}
	}
	return len(d)
}
func lr1Source(tb testing.TB) []byte {
	tb.Helper()
	d, e := os.ReadFile(os.Getenv("ZEROS3_LR_SOURCE"))
	if e != nil {
		tb.Fatal(e)
	}
	if len(d) < 8<<20 {
		d = bytes.Repeat(d, (8<<20)/len(d)+1)[:8<<20]
	}
	return d
}
func lr1Random(n int) []byte {
	r := rand.New(rand.NewPCG(192, 1924))
	out := make([]byte, n)
	for i := range out {
		out[i] = byte(r.Uint32())
	}
	return out
}
func TestLR1ExactBoundaries(t *testing.T) {
	corp := [][]byte{lr1Random(4 << 20), lr1Source(t), make([]byte, 700000), bytes.Repeat([]byte("aabbcccDDD"), 70000)}
	for _, d := range corp {
		for at := 0; at < len(d); {
			got := findCDCBoundary(d[at:], true)
			want := lr1Scalar(d[at:])
			if got != want || got == 0 {
				t.Fatalf("at %d: current %d scalar %d", at, got, want)
			}
			at += got
		}
		for shift := 0; shift < 24; shift++ {
			for _, sz := range []int{0, 1, cdcMinChunkSize - 18, cdcMinChunkSize - 1, cdcMinChunkSize, cdcMinChunkSize + 1, cdcMinChunkSize + 4, cdcTargetChunkSize - 1, cdcTargetChunkSize, cdcTargetChunkSize + 1, cdcMaxChunkSize - 1, cdcMaxChunkSize, cdcMaxChunkSize + 1} {
				part := d[shift : shift+sz]
				for _, eof := range []bool{false, true} {
					if got, want := findCDCBoundary(part, eof), lr1Scalar(part); got != want {
						t.Fatalf("shift %d length %d eof %t: %d != %d", shift, sz, eof, got, want)
					}
				}
			}
		}
	}
	// The scanner's non-cut return includes the entire rolling word, not
	// just masked bits. Compare its index AND hash at varied offsets/masks.
	d := lr1Random(131072)
	r := rand.New(rand.NewPCG(1, 85))
	for k := 0; k < 3200; k++ {
		lo := r.IntN(len(d) - 128)
		hi := lo + r.IntN(min(len(d)-lo, 4096))
		h := r.Uint64()
		start := h
		mask := uint64(cdcMaskS)
		if k&1 == 0 {
			mask = cdcMaskL
		}
		if k%7 == 0 {
			mask = start | 1<<63
		}
		want := -(hi + 1)
		for i := lo; i < hi; i++ {
			h = (h << 1) + gearTable[d[i]]
			if h&mask == 0 {
				want = i
				break
			}
		}
		got, word := cdcScan(d, lo, hi, start, mask)
		if got != want || word != h {
			t.Fatalf("scan %d..%d got %d/%x want %d/%x", lo, hi, got, word, want, h)
		}
	}
}

var lr1N int

func BenchmarkLR1Chunker(b *testing.B) {
	for _, c := range []struct {
		name string
		d    []byte
	}{
		{"random8m", lr1Random(8 << 20)}, {"source8m", lr1Source(b)}, {"zeros8m", make([]byte, 8<<20)}, {"tiny4k", lr1Random(4 << 10)},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.SetBytes(int64(len(c.d)))
			b.ReportAllocs()
			for b.Loop() {
				var r bytes.Reader
				r.Reset(c.d)
				chunker := newCDCChunker(&r)
				n := 0
				for {
					data, err := chunker.nextView()
					if err == io.EOF {
						break
					}
					if err != nil {
						b.Fatal(err)
					}
					n += len(data)
				}
				chunker.release()
				if n != len(c.d) {
					b.Fatal(n)
				}
				lr1N = n
			}
		})
	}
}
func BenchmarkLR1RepeatIngest(b *testing.B) {
	for _, c := range []struct {
		name string
		d    []byte
	}{
		{"random8m", lr1Random(8 << 20)}, {"source8m", lr1Source(b)},
	} {
		b.Run(c.name, func(b *testing.B) {
			s, err := OpenStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			defer s.Close()
			opt := ingestOptions{size: int64(len(c.d))}
			first, err := s.ingestStream(bytes.NewReader(c.d), false, opt)
			if err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(len(c.d)))
			b.ReportAllocs()
			for b.Loop() {
				r, err := s.ingestStream(bytes.NewReader(c.d), false, opt)
				if err != nil || r.objSHA256 != first.objSHA256 || len(r.chunks) != len(first.chunks) {
					b.Fatalf("repeat ingest mismatch: %v", err)
				}
			}
		})
	}
}
