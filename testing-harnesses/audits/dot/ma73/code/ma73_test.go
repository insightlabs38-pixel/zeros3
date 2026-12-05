package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

func m73OK(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func m73Log(t testing.TB, v any) { data, e := json.Marshal(v); m73OK(t, e); t.Log(string(data)) }
func m73Data(n int, seed uint64, noise bool) []byte {
	r := rand.New(rand.NewPCG(73091, seed))
	p := make([]byte, n)
	for i := range p {
		v := byte(r.IntN(256))
		if !noise {
			v = byte(i>>3) % 29
		}
		p[i] = v
	}
	return p
}
func m73Ops(size int, shape string) []dwDcoreOp {
	d := m73Data(size, 42, shape != "pattern")
	o := make([]dwDcoreOp, 0, (size+8191)/8192)
	for p := 0; p < size; {
		width := 8192
		if shape == "literals" || shape == "pattern" {
			width = size
		}
		n := min(width, size-p)
		base := -1
		if shape == "mix" && (p/width)%3 != 0 {
			base = ((p / width) % 7) * 3
		}
		if shape == "copy" {
			base = 0
		}
		o = append(o, dwDcoreOp{Base: base, TPos: int64(p), N: int64(n), Off: int64(p * 2), Lit: d[p : p+n]})
		p += n
	}
	return o
}

// Independent stream accounting for the legacy exact oracle. Use actual
// stdlib raw DEFLATE frames and standard-library varint writes.
func m73EnvelopeReference(t testing.TB, ops []dwDcoreOp, spanLimit int64) int64 {
	t.Helper()
	if spanLimit <= 0 {
		spanLimit = 128 << 10
	}
	seen := map[int]int{}
	var tab bytes.Buffer
	var payload bytes.Buffer
	var span, frames int64
	var vb [binary.MaxVarintLen64]byte
	put := func(w *bytes.Buffer, v uint64) { n := binary.PutUvarint(vb[:], v); w.Write(vb[:n]) }
	closeFrame := func() {
		if span == 0 {
			return
		}
		var packed bytes.Buffer
		w, e := flate.NewWriter(&packed, 6)
		m73OK(t, e)
		_, e = w.Write(payload.Bytes())
		m73OK(t, e)
		m73OK(t, w.Close())
		n := min(packed.Len(), payload.Len())
		tab.WriteByte(0)
		put(&tab, uint64(span))
		put(&tab, uint64(n))
		tab.Write(make([]byte, n))
		frames++
		span = 0
		payload.Reset()
	}
	for _, op := range ops {
		if op.Base < 0 {
			for a := 0; a < len(op.Lit); {
				n := min(dwDcoreLitSplit, len(op.Lit)-a)
				payload.WriteByte(0)
				put(&payload, uint64(n))
				payload.Write(op.Lit[a : a+n])
				a += n
				span += int64(n)
				if span >= spanLimit || payload.Len() >= dwDcoreLitSplit {
					closeFrame()
				}
			}
			continue
		}
		id, ok := seen[op.Base]
		if !ok {
			id = len(seen)
			seen[op.Base] = id
		}
		payload.WriteByte(1)
		put(&payload, uint64(id))
		put(&payload, uint64(op.Off))
		put(&payload, uint64(op.N))
		span += op.N
		if span >= spanLimit {
			closeFrame()
		}
	}
	closeFrame()
	n := binary.PutUvarint(vb[:], uint64(frames))
	return int64(dwDcoreEnvelopeFixed + len(seen)*dwDcoreBaseRefBytes + tab.Len() + n)
}

func TestMA73Envelope(t *testing.T) {
	for _, shape := range []string{"mix", "copy", "pattern", "literals"} {
		for _, size := range []int{0, 8319, 32768, 2 << 20} {
			for _, span := range []int64{0, 4096, 136031} {
				ops := m73Ops(size, shape)
				got, want := dwDcoreEnvelopeSize(ops, span), m73EnvelopeReference(t, ops, span)
				if got != want {
					t.Fatalf("%s/%d/%d: envelope %d want %d", shape, size, span, got, want)
				}
				p, _ := dwDcoreProgram(ops)
				st := dwDcoreStats(ops)
				if st.RawProgramBytes() != int64(len(p)) {
					t.Fatalf("stats %d and actual program %d", st.RawProgramBytes(), len(p))
				}
			}
		}
	}
}
func TestMA73EstimateBound(t *testing.T) {
	ops := make([]dwDcoreOp, 64)
	for i := range ops {
		ops[i] = dwDcoreOp{Base: 0, Off: int64(i) * 65536, N: 128 << 10, TPos: int64(i) * 128 << 10}
	}
	got := dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{})
	expected := dwDcoreEnvelopeSize(ops, 0)
	m73Log(t, map[string]any{"type": "upper-bound", "raw_program_B": got.Stats.RawProgramBytes(), "upper_B": got.Upper, "measured_B": expected, "holds": got.Upper >= expected})
	if os.Getenv("MA73_REQUIRE_BOUND") == "1" && got.Upper < expected {
		t.Fatal("declared conservative bound too small")
	}
}

func BenchmarkMA73Cost(b *testing.B) {
	for _, shape := range []string{"mix", "copy", "literals"} {
		b.Run(shape, func(b *testing.B) {
			ops := m73Ops(1<<20, shape)
			b.Run("estimate", func(b *testing.B) {
				b.ReportAllocs()
				var ans int64
				for b.Loop() {
					ans = dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Est
				}
				b.ReportMetric(float64(ans), "estimatedB")
			})
			b.Run("exact", func(b *testing.B) {
				b.ReportAllocs()
				var ans int64
				for b.Loop() {
					ans = dwDcoreEnvelopeSize(ops, 0)
				}
				b.ReportMetric(float64(ans), "envelopeB")
			})
		})
	}
}

type m73Window struct {
	src, target, encoded []byte
	w                    *dwDcoreWRecord
	wp                   dwDcoreWParams
}

func m73WindowFixture(t testing.TB, shape string, mode int) m73Window {
	t.Helper()
	size := 5*(128<<10) + 7131
	base := m73Data(size+1337, 49, shape == "random")
	if shape == "gofmt" {
		raw, e := os.ReadFile(os.Getenv("MA73_GOFMT"))
		m73OK(t, e)
		if len(raw) < size+1337 {
			t.Fatal("gofmt fixture too small")
		}
		base = raw[:size+1337]
	}
	target := bytes.Clone(base[577 : 577+size])
	for i := 669; i < len(target); i += 11527 {
		copy(target[i:], m73Data(157, uint64(i), true))
	}
	wp := dwDcoreDefaultWParams()
	wp.Anchor.MaxAnchors = 1 << 15
	wp.Workers = 2
	wp.Window = 128 << 10
	wp.PageSize = 8 << 10
	wp.CachePages = 8
	if mode > 1 {
		wp.Segment = 16 << 10
	}
	if mode > 2 {
		wp.Coded = true
		wp.Resid = true
		wp.Demote = true
	}
	index, e := dwDcoreBuildWIndex(bytes.NewReader(base), int64(len(base)), wp.Anchor, wp.Workers, nil)
	m73OK(t, e)
	if sha256.Sum256(base) != index.SHA {
		t.Fatal("base digest mismatch")
	}
	var out bytes.Buffer
	_, e = dwDcoreWEncode(&out, bytes.NewReader(target), int64(len(target)), bytes.NewReader(base), int64(len(base)), index, wp)
	m73OK(t, e)
	enc := out.Bytes()
	w, e := dwDcoreOpenWRecord(bytes.NewReader(enc), int64(len(enc)))
	m73OK(t, e)
	if w.SHA != sha256.Sum256(target) {
		t.Fatal("target digest mismatch")
	}
	return m73Window{base, target, enc, w, wp}
}

func TestMA73WindowRead(t *testing.T) {
	for _, shape := range []string{"random", "pattern", "gofmt"} {
		for _, mode := range []int{1, 2, 3} {
			t.Run(fmt.Sprintf("%s/%d", shape, mode), func(t *testing.T) {
				x := m73WindowFixture(t, shape, mode)
				rd := bytes.NewReader(x.src)
				view := dwDcore_newPageView(rd, x.w.BaseSize, x.wp.PageSize, x.wp.CachePages)
				var buf bytes.Buffer
				_, e := x.w.Decode(&buf, rd, x.wp)
				m73OK(t, e)
				if !bytes.Equal(buf.Bytes(), x.target) {
					t.Fatal("whole differs")
				}
				var scratch, tmp []byte
				for i, a := range []int64{0, 1, 31, 127 << 10, 128 << 10, 131070, 132299, int64(len(x.target)) - 521, int64(len(x.target)) - 10, int64(len(x.target))} {
					n := min(int64((i+1)*107), int64(len(x.target))-a)
					r, _, e := x.w.DecodeRange(rd, x.wp, a, n)
					m73OK(t, e)
					tmp, e = x.w.DecodeRangeInto(tmp, &scratch, view, a, n)
					m73OK(t, e)
					if !bytes.Equal(r, x.target[a:a+n]) || !bytes.Equal(tmp, r) {
						t.Fatal("window bytes differ")
					}
				}
				m73Log(t, map[string]any{"type": "artifact", "shape": shape, "mode": mode, "record_B": len(x.encoded),
					"record_sha256": fmt.Sprintf("%x", sha256.Sum256(x.encoded)), "target_sha256": fmt.Sprintf("%x", sha256.Sum256(x.target))})
			})
		}
	}
}

func BenchmarkMA73WindowRead(b *testing.B) {
	for _, mode := range []int{1, 2, 3} {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			x := m73WindowFixture(b, "gofmt", mode)
			for _, lane := range []string{"head", "cross", "tail", "zero", "whole"} {
				b.Run(lane, func(b *testing.B) {
					rd := bytes.NewReader(x.src)
					o, n := int64(307), int64(128)
					switch lane {
					case "cross":
						o = (128 << 10) - 33
						n = 128
					case "tail":
						o = int64(len(x.target)) - 511
					case "zero":
						o = int64(len(x.target))
						n = 0
					}
					b.ReportAllocs()
					var reads, payload int64
					for b.Loop() {
						if lane == "whole" {
							st, e := x.w.Decode(io.Discard, rd, x.wp)
							m73OK(b, e)
							reads += st.BaseReadBytes
							payload += st.PayloadBytes
						} else {
							r, st, e := x.w.DecodeRange(rd, x.wp, o, n)
							m73OK(b, e)
							if !bytes.Equal(r, x.target[o:o+n]) {
								b.Fatal("range differs")
							}
							reads += st.BaseReadBytes
							payload += st.PayloadBytes
						}
					}
					b.ReportMetric(float64(reads)/float64(b.N), "baseB/op")
					b.ReportMetric(float64(payload)/float64(b.N), "programB/op")
				})
			}
		})
	}
}
