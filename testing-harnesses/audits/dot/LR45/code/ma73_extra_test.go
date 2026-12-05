package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"sync/atomic"
	"testing"
)

func TestMA73VarintWidth(t *testing.T) {
	r := rand.New(rand.NewPCG(1173, 494))
	values := []uint64{0, 1, 127, 128, ^uint64(0)}
	for i := 1; i < 64; i++ {
		v := uint64(1) << i
		values = append(values, v-1, v, v+1)
	}
	for range 10000 {
		values = append(values, r.Uint64())
	}
	var a [binary.MaxVarintLen64]byte
	for _, v := range values {
		if dwDcore_uvLen(v) != binary.PutUvarint(a[:], v) {
			t.Fatalf("different width %d", v)
		}
	}
}
func TestMA73EstimatedScores(t *testing.T) {
	for _, size := range []int{0, 91, 8192, 32768, 262144, 2 << 20} {
		for _, shape := range []string{"literals", "mix", "copy", "pattern"} {
			ops := m73Ops(size, shape)
			for _, opt := range []dwDcoreEstimateOpts{{}, {Entropy: true}, {SampleBytes: 2444, Slices: 11, CopyRatio: 0.67}} {
				r := dwDcoreEstimateProgram(ops, opt)
				m73Log(t, map[string]any{"type": "ranks", "shape": shape, "size": size, "options": opt, "estimate": r.Est, "lower": r.Lower, "stats": r.Stats})
				if r.Est > r.Upper {
					t.Fatal("estimate invariant")
				}
			}
		}
	}
	if os.Getenv("MA73_REQUIRE_BOUND") == "1" {
		for _, shape := range []string{"literals", "copy", "mix", "pattern"} {
			ops := m73Ops(1<<20, shape)
			r := dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{})
			for _, frame := range []int64{1, 1024, 128 << 10, 163 << 10, 2 << 20} {
				if exact := dwDcoreEnvelopeSize(ops, frame); exact > r.Upper {
					t.Fatalf("bound below oracle for %s %d", shape, frame)
				}
			}
		}
		// An optional diagnostic budget smaller than its slice count
		// gives no valid sample; it must return rather than spin.
		opt := dwDcoreEstimateOpts{SampleBytes: 1, Slices: 4096}
		_ = dwDcoreEstimateProgram(m73Ops(128, "literals"), opt)
	}
}

type m73Meter struct {
	io.ReaderAt
	n, c atomic.Int64
}

func (m *m73Meter) ReadAt(b []byte, off int64) (int, error) {
	n, e := m.ReaderAt.ReadAt(b, off)
	m.n.Add(int64(n))
	m.c.Add(1)
	return n, e
}
func TestMA73IndexSingle(t *testing.T) {
	p := dwDcoreDefaultParams()
	p.MaxAnchors = 1 << 15
	for _, n := range []int{0, 1, p.Window - 1, p.Window, (1 << 20) - 9, (1 << 20) + 9, 3*(1<<20) + 137} {
		b := m73Data(n, uint64(n), true)
		sum := sha256.Sum256(b)
		r := &m73Meter{ReaderAt: bytes.NewReader(b)}
		x, e := dwDcoreBuildWIndex(r, int64(n), p, 1, nil)
		m73OK(t, e)
		y, e := dwDcoreBuildWIndex(bytes.NewReader(b), int64(n), p, 2, &sum)
		m73OK(t, e)
		if x.SHA != sum || x.SHA != y.SHA || x.Anchors != y.Anchors || x.BuildReads != y.BuildReads || !slices.Equal(x.table, y.table) {
			t.Fatalf("single-worker table/identity differs for %d", n)
		}
		m73Log(t, map[string]any{"type": "single-build", "input_B": n, "shape": "random", "input_read_B": r.n.Load(), "input_calls": r.c.Load(), "anchors": x.Anchors, "anchor_read_B": x.BuildReads})
	}
}
func BenchmarkMA73IndexSingle(b *testing.B) {
	for _, shape := range []string{"random", "periodic", "gofmt"} {
		for _, known := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/known=%t", shape, known), func(b *testing.B) {
				buf := m73Data(3<<20, 7313, shape != "periodic")
				if shape == "gofmt" {
					var e error
					buf, e = os.ReadFile(os.Getenv("MA73_GOFMT"))
					m73OK(b, e)
				}
				sum := sha256.Sum256(buf)
				var trusted *[32]byte
				if known {
					trusted = &sum
				}
				p := dwDcoreDefaultParams()
				p.MaxAnchors = 1 << 16
				r := &m73Meter{ReaderAt: bytes.NewReader(buf)}
				b.ReportAllocs()
				b.SetBytes(int64(len(buf)))
				for b.Loop() {
					x, e := dwDcoreBuildWIndex(r, int64(len(buf)), p, 1, trusted)
					m73OK(b, e)
					if x.SHA != sum {
						b.Fatal("base identity")
					}
				}
				b.ReportMetric(float64(r.n.Load())/float64(b.N), "inputB/op")
				b.ReportMetric(float64(r.c.Load())/float64(b.N), "inputCalls/op")
			})
		}
	}
}

func BenchmarkMA73Encode(b *testing.B) {
	for _, size := range []int{64 << 10, 704 << 10} {
		for _, profile := range []int{1, 2, 3} {
			b.Run(fmt.Sprintf("%d/%d", size, profile), func(b *testing.B) {
				base := m73Data(size+1999, 7501, true)
				target := bytes.Clone(base[188 : 188+size])
				for i := 732; i < len(target); i += 7919 {
					copy(target[i:], m73Data(877, uint64(i), true))
				}
				p := dwDcoreDefaultWParams()
				p.Anchor.MaxAnchors = 1 << 15
				p.PageSize = 8 << 10
				p.CachePages = 8
				p.Workers = 2
				if size > 64<<10 {
					p.Window = 128 << 10
				}
				if profile > 1 {
					p.Segment = 16 << 10
				}
				if profile == 3 {
					p.Coded = true
					p.Resid = true
					p.Demote = true
				}
				baseR := bytes.NewReader(base)
				tgtR := bytes.NewReader(target)
				idx, e := dwDcoreBuildWIndex(baseR, int64(len(base)), p.Anchor, 2, nil)
				m73OK(b, e)
				var expect bytes.Buffer
				_, e = dwDcoreWEncode(&expect, tgtR, int64(len(target)), baseR, int64(len(base)), idx, p)
				m73OK(b, e)
				b.ReportAllocs()
				b.SetBytes(int64(size))
				for b.Loop() {
					st, e := dwDcoreWEncode(io.Discard, tgtR, int64(len(target)), baseR, int64(len(base)), idx, p)
					m73OK(b, e)
					if st.RecordBytes != int64(expect.Len()) {
						b.Fatal("unstable native record size")
					}
				}
				b.ReportMetric(float64(expect.Len()), "wireB")
			})
		}
	}
}

func TestMA73PageFIFO(t *testing.T) {
	p := m73Data(25*(8<<10)+37, 9901, true)
	seq := []int64{0, 1, 0, 2, 0, 1, 3, 7, 7, 4, 25, 5, 25, 3, 0}
	for _, cap := range []int{2, 3, 4, 9} {
		r := &m73Meter{ReaderAt: bytes.NewReader(p)}
		v := dwDcore_newPageView(r, int64(len(p)), 8<<10, cap)
		var fifo []int64
		reads, calls := int64(0), int64(0)
		for _, n := range seq {
			if !slices.Contains(fifo, n) {
				if len(fifo) == cap {
					fifo = fifo[1:]
				}
				fifo = append(fifo, n)
				calls++
				reads += min(8<<10, int64(len(p))-n*(8<<10))
			}
			if !bytes.Equal(v.page(n), p[n*(8<<10):min(int64(len(p)), (n+1)*(8<<10))]) || calls != r.c.Load() || reads != r.n.Load() || reads != v.Reads {
				t.Fatalf("FIFO or page-byte mismatch cap=%d page=%d", cap, n)
			}
		}
	}
}

func BenchmarkMA73PageFIFO(b *testing.B) {
	p := m73Data(257*(8<<10), 9901, true)
	for _, cap := range []int{8, 64, 256} {
		b.Run(fmt.Sprint(cap), func(b *testing.B) {
			r := &m73Meter{ReaderAt: bytes.NewReader(p)}
			b.ReportAllocs()
			for b.Loop() {
				v := dwDcore_newPageView(r, int64(len(p)), 8<<10, cap)
				for n := int64(0); n < 4096; n++ {
					page := (n * 33) % 257
					if v.page(page)[0] != p[page*(8<<10)] {
						b.Fatal("wrong page")
					}
				}
			}
			b.ReportMetric(float64(r.c.Load())/float64(b.N), "reads/op")
		})
	}
}

func TestMA73WriterAdmission(t *testing.T) {
	if os.Getenv("MA73_REQUIRE_ADMISSION") != "1" {
		t.Skip("selected admission mutant")
	}
	w := dwDcoreDefaultWParams()
	w.Window = 8192
	r := &m73Meter{ReaderAt: bytes.NewReader(nil)}
	idx, e := dwDcoreBuildWIndex(r, 0, w.Anchor, 1, nil)
	m73OK(t, e)
	for _, cell := range []struct{ size, seg int64 }{{1<<63 - 1, 0}, {(dwDcoreWMaxFrames + 1) * 8192, 0}, {4097, 1}, {8192, 1}} {
		w.Segment = cell.seg
		var out bytes.Buffer
		if _, e = dwDcoreWEncode(&out, r, cell.size, r, 0, idx, w); e != dwDcoreErrTooLarge || out.Len() != 0 || r.c.Load() != 0 {
			t.Fatalf("wanted preflight refusal at %#v, got %v with %d output bytes and %d reads", cell, e, out.Len(), r.c.Load())
		}
	}
}
