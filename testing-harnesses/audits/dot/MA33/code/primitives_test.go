package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func ma33ByteRing(w *repDFWindow, d, n int) {
	for i := 0; i < n; i++ {
		w.buf[w.n&w.mask] = w.buf[(w.n-int64(d))&w.mask]
		w.n++
	}
}

func TestMA33CopyExact(t *testing.T) {
	r := rand.New(rand.NewPCG(341, 93))
	for _, sz := range []int{32768, 131072} {
		got, want := repDFNewWindow(sz), repDFNewWindow(sz)
		seed := make([]byte, sz)
		for i := range seed {
			seed[i] = byte(r.Uint64())
		}
		for _, off := range []int{0, 1, 3, 15, 47, sz - 259, sz - 257, sz - 15, sz - 1} {
			n0 := int64(sz)*3 + int64(off)
			for _, d := range []int{1, 2, 3, 7, 15, 16, 31, 32, 127, 258, 257, 511, sz / 2, sz - 15, sz - 1, min(sz, 32768)} {
				for _, n := range []int{0, 3, 6, 15, 16, 17, 31, 63, 127, 257, 258, sz + 7} {
					copy(got.buf, seed)
					copy(want.buf, seed)
					got.n, want.n = n0, n0
					got.Copy(d, n)
					ma33ByteRing(want, d, n)
					if got.n != want.n || !bytes.Equal(got.buf, want.buf) {
						t.Fatalf("ring size=%d off=%d distance=%d length=%d", sz, off, d, n)
					}
				}
			}
		}
	}
	for j := 0; j < 2048; j++ {
		d, n := 1+r.IntN(700), r.IntN(259)
		raw := make([]byte, d)
		for i := range raw {
			raw[i] = byte(r.Uint64())
		}
		want := slices.Clone(raw)
		for k := 0; k < n; k++ {
			want = append(want, want[k])
		}
		for _, capExtra := range []int{0, n, n + 23} {
			b := make([]byte, d, d+capExtra)
			copy(b, raw)
			if g := repDFappendMatch(b, d, n); !bytes.Equal(g, want) {
				t.Fatalf("slice distance=%d length=%d capacity=%d", d, n, cap(b))
			}
		}
	}
}

// Exercise ordinary successful byte reads at every starting accumulator
// width, with non-byte-aligned boundaries, alternating buffer edges and
// sized source chunks. Check prefetched state against the previous loop.
type ma33Chunks struct {
	*bytes.Reader
	piece int
	calls int
}

func (r *ma33Chunks) Read(p []byte) (int, error) {
	r.calls++
	return r.Reader.Read(p[:min(len(p), r.piece)])
}

func ma33ByteFill(b *repDFbitReader) {
	for b.nacc <= 56 {
		if b.pos >= len(b.data) {
			if b.src == nil || !b.refill() {
				return
			}
		}
		b.acc |= uint64(b.data[b.pos]) << b.nacc
		b.pos++
		b.nacc += 8
	}
}

func ma33OldLeft(b *repDFbitReader) []byte {
	var out []byte
	for b.nacc >= 8 {
		out = append(out, byte(b.acc))
		b.acc >>= 8
		b.nacc -= 8
	}
	return append(out, b.data[b.pos:]...)
}

func TestMA33RefillExact(t *testing.T) {
	raw := make([]byte, 101)
	for i := range raw {
		raw[i] = byte(i*17 + 9)
	}
	for width := 0; width < 64; width++ {
		for remain := 0; remain < 21; remain++ {
			for _, chunk := range []int{0, 1, 3, 7, 8, 9, 15, 64} {
				d := make([]byte, remain, 64)
				copy(d, raw[20:20+remain])
				got := repDFbitReader{data: d, acc: uint64(0x42a58e219ef3b650) & (^uint64(0) >> (64 - width)), nacc: uint(width)}
				want := got
				want.data = make([]byte, remain, 64)
				copy(want.data, d)
				var gs, ws *ma33Chunks
				if chunk != 0 {
					gs = &ma33Chunks{Reader: bytes.NewReader(raw), piece: chunk}
					ws = &ma33Chunks{Reader: bytes.NewReader(raw), piece: chunk}
					got.src, want.src = gs, ws
				}
				got.fill()
				ma33ByteFill(&want)
				if got.pos != want.pos || got.nacc != want.nacc || got.acc != want.acc || got.base != want.base || got.bitPos() != want.bitPos() || !bytes.Equal(got.data, want.data) || chunk != 0 && gs.calls != ws.calls {
					t.Fatalf("different state width=%d remain=%d chunk=%d", width, remain, chunk)
				}
				a, b := got.leftover(), ma33OldLeft(&want)
				if (a == nil) != (b == nil) || !bytes.Equal(a, b) || got.acc != want.acc || got.nacc != want.nacc {
					t.Fatal("leftover differs")
				}
			}
		}
	}
}

type ma33Sink struct {
	w             *repDFWindow
	wr            *repDFStreamWriter
	plain, stored []byte
	n             int
}

func (s *ma33Sink) BeginBlock(b *repDFBlock) error {
	s.stored = s.stored[:0]
	if s.wr != nil {
		return s.wr.Begin(b)
	}
	return nil
}
func (s *ma33Sink) Token(t repDFToken) error {
	if s.wr == nil {
		s.n++
		return nil
	}
	n := int64(1)
	if !t.IsLiteral() {
		n = int64(t.Length())
	}
	hi := s.w.Len()
	s.plain = append(s.plain, s.w.Read(hi-n, hi)...)
	return s.wr.Token(t)
}
func (s *ma33Sink) StoredData(p []byte) error {
	if s.wr != nil {
		s.stored = append(s.stored, p...)
		s.plain = append(s.plain, p...)
	}
	return nil
}
func (s *ma33Sink) EndBlock(b *repDFBlock, n int) error {
	if s.wr == nil {
		return nil
	}
	if b.Kind == repDFStored {
		return s.wr.Stored(b, s.stored)
	}
	return s.wr.End()
}

type ma33Archive struct {
	name string
	gz   []byte
}

func ma33Gzip(tb testing.TB, name string, plain []byte, level, flush int) ma33Archive {
	tb.Helper()
	var out bytes.Buffer
	w, e := gzip.NewWriterLevel(&out, level)
	if e != nil {
		tb.Fatal(e)
	}
	if flush == 0 {
		flush = len(plain) + 1
	}
	for i := 0; i < len(plain); i += flush {
		if _, e = w.Write(plain[i:min(i+flush, len(plain))]); e != nil {
			tb.Fatal(e)
		}
		if i+flush < len(plain) {
			if e = w.Flush(); e != nil {
				tb.Fatal(e)
			}
		}
	}
	if e = w.Close(); e != nil {
		tb.Fatal(e)
	}
	return ma33Archive{name, out.Bytes()}
}
func ma33Archives(tb testing.TB) []ma33Archive {
	tb.Helper()
	r := rand.New(rand.NewPCG(341, 13))
	p := make([]byte, 96<<10)
	for i := range p {
		p[i] = byte(r.Uint64())
	}
	text := bytes.Repeat([]byte("field:k channel:k item k/1/2/3 :: log allocation path\n"), 1500)
	var multi []byte
	for k := 0; k < 20; k++ {
		for i := 0; i < 4096; i++ {
			multi = append(multi, byte(r.IntN(16)+(k&3)*32))
		}
	}
	out := []ma33Archive{
		ma33Gzip(tb, "stored", p, gzip.NoCompression, 0),
		ma33Gzip(tb, "fixed", []byte("abcdefghijklmnopxyz8765"), gzip.BestCompression, 0),
		ma33Gzip(tb, "rle", bytes.Repeat([]byte{'X'}, 128<<10), gzip.BestCompression, 0),
		ma33Gzip(tb, "text", text, gzip.BestCompression, 0),
		ma33Gzip(tb, "multi", multi, gzip.DefaultCompression, 4096),
	}
	if path := os.Getenv("MA33_FIXTURES"); path != "" {
		for _, name := range []string{"curl", "lua", "nginx"} {
			if v, e := os.ReadFile(filepath.Join(path, name+".1.gz")); e == nil {
				out = append(out, ma33Archive{name, v})
			}
		}
	}
	return out
}

func TestMA33ArchivesExact(t *testing.T) {
	var kinds [3]int
	for _, a := range ma33Archives(t) {
		if a.name == "curl" && os.Getenv("MA33_INCLUDE_CURL") != "1" {
			continue
		}
		t.Run(a.name, func(t *testing.T) {
			r, e := gzip.NewReader(bytes.NewReader(a.gz))
			if e != nil {
				t.Fatal(e)
			}
			want, e := io.ReadAll(r)
			if e != nil {
				t.Fatal(e)
			}
			r.Close()
			h, st, e := splitTranslationGzip(a.gz)
			if e != nil || !bytes.Equal(st.Plain, want) {
				t.Fatalf("memory parse mismatch %v", e)
			}
			wire := a.gz[h : len(a.gz)-8]
			got, e := st.Bytes()
			if e != nil || !bytes.Equal(wire, got) {
				t.Fatalf("exact native memory replay: %v", e)
			}
			for _, b := range st.Blocks {
				kinds[b.Kind]++
			}
			chunks := []int{23, 511, 65536}
			if len(wire) < 8192 {
				chunks = append(chunks, 1, 7)
			}
			for _, piece := range chunks {
				tail := append(slices.Clone(a.gz[h:]), []byte("ordinary next frame suffix")...)
				rr := &ma33Chunks{Reader: bytes.NewReader(tail), piece: piece}
				win := repDFNewWindow(32768)
				var replay bytes.Buffer
				s := &ma33Sink{w: win, wr: repDFNewStreamWriter(&replay)}
				result, e := repDFStreamParse(rr, win, s, repDFOptions{})
				if e != nil || !bytes.Equal(s.plain, want) || result.Consumed != int64(len(wire)) || result.Plain != int64(len(want)) || result.Blocks != len(st.Blocks) {
					t.Fatalf("stream/structure differs: %v", e)
				}
				if e := s.wr.Finish(result.TailPadBits, result.TailPadLen); e != nil || !bytes.Equal(replay.Bytes(), wire) {
					t.Fatalf("bit-exact streaming replay: %v", e)
				}
				rest, e := io.ReadAll(rr)
				if e != nil || !bytes.Equal(append(result.Rest, rest...), tail[len(wire):]) {
					t.Fatalf("ordinary reader-ahead suffix differs: %v", e)
				}
			}
			t.Logf("MA33EXACT compressed=%x plaintext=%x blocks=%d", sha256.Sum256(a.gz), sha256.Sum256(want), len(st.Blocks))
		})
	}
	if slices.Contains(kinds[:], 0) {
		t.Fatalf("not all block kinds covered: %v", kinds)
	}
}

func ma33CPU() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1_000_000_000 + (r.Utime.Usec+r.Stime.Usec)*1000
}

func ma33ReportCPU(b *testing.B, before int64) {
	if b.N > 0 {
		b.ReportMetric(float64(ma33CPU()-before)/float64(b.N), "cpu-ns/op")
	}
}

var ma33N int64

func BenchmarkMA33Archive(b *testing.B) {
	for _, a := range ma33Archives(b) {
		h, e := gzipHeaderLen(a.gz)
		if e != nil {
			b.Fatal(e)
		}
		wire := a.gz[h : len(a.gz)-8]
		plainN := int64(binary.LittleEndian.Uint32(a.gz[len(a.gz)-4:]))
		b.Run("stream/"+a.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(plainN)
			startCPU := ma33CPU()
			defer ma33ReportCPU(b, startCPU)
			for b.Loop() {
				w := repDFNewWindow(32768)
				s := &ma33Sink{w: w}
				res, e := repDFStreamParse(bytes.NewReader(a.gz[h:]), w, s, repDFOptions{})
				if e != nil || res.Consumed != int64(len(wire)) || res.Plain != plainN {
					b.Fatalf("stream bench %v", e)
				}
				ma33N += res.Plain
			}
		})
		b.Run("memory/"+a.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(plainN)
			startCPU := ma33CPU()
			defer ma33ReportCPU(b, startCPU)
			for b.Loop() {
				_, st, e := splitTranslationGzip(a.gz)
				if e != nil || int64(len(st.Plain)) != plainN {
					b.Fatalf("memory bench %v", e)
				}
				ma33N += int64(len(st.Plain))
			}
		})
	}
}
func BenchmarkMA33Ring(b *testing.B) {
	for _, p := range [][2]int{{1, 258}, {3, 258}, {19, 81}, {257, 258}, {4096, 258}, {1, 3}, {32768, 258}} {
		b.Run(fmt.Sprintf("%d-%d", p[0], p[1]), func(b *testing.B) {
			w := repDFNewWindow(32768)
			w.Write(make([]byte, 32768))
			b.SetBytes(int64(p[1]))
			b.ReportAllocs()
			startCPU := ma33CPU()
			defer ma33ReportCPU(b, startCPU)
			for b.Loop() {
				w.Copy(p[0], p[1])
			}
			ma33N += w.n
		})
	}
}
