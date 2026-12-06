package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const block62N = 128
const block62Body = 64 << 10

type block62Rec struct {
	p    int64
	s, c byte
	b    []byte
}
type block62Layout struct {
	f                                    *os.File
	w                                    *bufio.Writer
	r                                    *bufio.Reader
	reading                              bool
	last, readPrev, base, logical, limit int64
	count, readCount, n, remain, cur     int
	cells                                [block62N][4]uint64
	width                                [4]uint
	indices                              [4]int
	body                                 []byte
	got                                  []byte
	meta                                 [2048]byte
	header                               [15]byte
}

func block62New(dir string, limit int64) (*block62Layout, error) {
	f, e := os.CreateTemp(dir, "spool-block-")
	if e != nil {
		return nil, e
	}
	return &block62Layout{f: f, w: bufio.NewWriterSize(f, 64<<10), r: bufio.NewReaderSize(f, 64<<10), last: -1, limit: limit, body: make([]byte, 0, block62Body)}, nil
}
func (s *block62Layout) close() { _ = s.f.Close(); _ = os.Remove(s.f.Name()) }
func block62Write(w io.Writer, p []byte) error {
	n, e := w.Write(p)
	if e != nil {
		return e
	}
	if n != len(p) {
		return io.ErrShortWrite
	}
	return nil
}
func (s *block62Layout) append(v block62Rec) error {
	if s.reading || v.p < 0 || v.p < s.last || len(v.b) > 16<<20 || s.logical > s.limit || int64(len(v.b))+14 > s.limit-s.logical {
		return errors.New("block reference limits/order")
	}
	var e error
	if s.n == block62N || len(s.body)+len(v.b) > block62Body {
		e = s.flush()
		if e != nil {
			return e
		}
	}
	if len(v.b) > block62Body {
		h := s.header[:]
		h[0] = 1
		binary.LittleEndian.PutUint64(h[1:9], uint64(v.p))
		h[9], h[10] = v.s, v.c
		binary.LittleEndian.PutUint32(h[11:], uint32(len(v.b)))
		if e = block62Write(s.w, h); e != nil {
			return e
		}
		if e = block62Write(s.w, v.b); e != nil {
			return e
		}
	} else {
		prev := max(s.last, 0)
		if s.n == 0 {
			s.base = prev
		}
		s.cells[s.n] = [4]uint64{uint64(v.p - prev), uint64(v.s), uint64(v.c), uint64(len(v.b))}
		for j, x := range s.cells[s.n] {
			s.width[j] = max(s.width[j], uint(bits.Len64(x)))
		}
		s.n++
		s.body = append(s.body, v.b...)
	}
	s.last = v.p
	s.count++
	s.logical += int64(len(v.b)) + 14
	return nil
}
func block62Put(dst []byte, pos uint, n uint, v uint64) {
	if n == 0 {
		return
	}
	k, shift := pos>>3, pos&7
	dst[k] |= byte(v << shift)
	w := 8 - shift
	for w < n {
		k++
		dst[k] |= byte(v >> w)
		w += 8
	}
}
func block62Get(src []byte, pos uint, n uint) uint64 {
	if n == 0 {
		return 0
	}
	k, shift := pos>>3, pos&7
	v := uint64(src[k] >> shift)
	w := 8 - shift
	for w < n {
		k++
		v |= uint64(src[k]) << w
		w += 8
	}
	return v & ((uint64(1) << n) - 1)
}
func (s *block62Layout) flush() error {
	if s.n == 0 {
		return nil
	}
	h := s.header[:]
	h[0] = 0
	binary.LittleEndian.PutUint16(h[1:3], uint16(s.n))
	binary.LittleEndian.PutUint64(h[3:11], uint64(s.base))
	m := 0
	for j, w := range s.width {
		h[11+j] = byte(w)
		n := (int(w)*s.n + 7) / 8
		out := s.meta[m : m+n]
		clear(out)
		for i := 0; i < s.n; i++ {
			block62Put(out, uint(i)*w, w, s.cells[i][j])
		}
		m += n
	}
	for _, p := range [][]byte{h, s.meta[:m], s.body} {
		if e := block62Write(s.w, p); e != nil {
			return e
		}
	}
	s.body = s.body[:0]
	s.n = 0
	s.width = [4]uint{}
	return nil
}
func (s *block62Layout) rewind() error {
	if e := s.flush(); e != nil {
		return e
	}
	if e := s.w.Flush(); e != nil {
		return e
	}
	s.reading = true
	s.readPrev = 0
	s.readCount = 0
	s.remain = 0
	s.cur = 0
	_, e := s.f.Seek(0, io.SeekStart)
	s.r.Reset(s.f)
	return e
}
func block62Expected(e error) error {
	if e == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return e
}
func (s *block62Layout) payload(p int64, sp, cl byte, n int) (block62Rec, error) {
	if n > 16<<20 || p < s.readPrev {
		return block62Rec{}, errors.New("block reference payload/order")
	}
	if cap(s.got) < n {
		s.got = make([]byte, n)
	} else {
		s.got = s.got[:n]
	}
	if _, e := io.ReadFull(s.r, s.got); e != nil {
		return block62Rec{}, block62Expected(e)
	}
	s.readPrev = p
	s.readCount++
	return block62Rec{p, sp, cl, s.got}, nil
}
func (s *block62Layout) next() (block62Rec, error) {
	if !s.reading {
		return block62Rec{}, errors.New("not rewound")
	}
	if s.remain == 0 {
		h := s.header[:]
		kind, e := s.r.ReadByte()
		if e != nil {
			if s.readCount < s.count {
				e = block62Expected(e)
			}
			return block62Rec{}, e
		}
		if _, e = io.ReadFull(s.r, h[1:]); e != nil {
			return block62Rec{}, block62Expected(e)
		}
		switch kind {
		case 1:
			return s.payload(int64(binary.LittleEndian.Uint64(h[1:9])), h[9], h[10], int(binary.LittleEndian.Uint32(h[11:])))
		case 0:
			count := int(binary.LittleEndian.Uint16(h[1:3]))
			base := int64(binary.LittleEndian.Uint64(h[3:11]))
			if count < 1 || count > block62N || count > s.count-s.readCount || base != s.readPrev {
				return block62Rec{}, errors.New("block count/base")
			}
			m := 0
			high := [4]byte{63, 8, 8, 25}
			for j, w := range h[11:] {
				if w > high[j] {
					return block62Rec{}, errors.New("block column width")
				}
				s.width[j] = uint(w)
				s.indices[j] = m
				m += (int(w)*count + 7) / 8
			}
			if _, e = io.ReadFull(s.r, s.meta[:m]); e != nil {
				return block62Rec{}, block62Expected(e)
			}
			s.remain = count
			s.cur = 0
		default:
			return block62Rec{}, errors.New("block kind")
		}
	}
	var v [4]uint64
	for j, w := range s.width {
		v[j] = block62Get(s.meta[s.indices[j]:], uint(s.cur)*w, w)
	}
	if v[0] > uint64(math.MaxInt64-s.readPrev) {
		return block62Rec{}, errors.New("block reference position")
	}
	r, e := s.payload(s.readPrev+int64(v[0]), byte(v[1]), byte(v[2]), int(v[3]))
	if e == nil {
		s.cur++
		s.remain--
	}
	return r, e
}

func block62Tape(v *[]byte) block62Rec {
	h := (*v)[:14]
	n := int(binary.LittleEndian.Uint32(h[10:]))
	r := block62Rec{int64(binary.LittleEndian.Uint64(h)), h[8], h[9], (*v)[14 : 14+n]}
	*v = (*v)[14+n:]
	return r
}
func block62Files(t testing.TB) []string {
	t.Helper()
	var files []string
	for _, p := range strings.Split(os.Getenv("LR62_TAPES"), ":") {
		paths, e := filepath.Glob(p)
		if e != nil {
			t.Fatal(e)
		}
		files = append(files, paths...)
	}
	if len(files) == 0 {
		t.Skip("set LR62_TAPES")
	}
	return files
}
func block62Fill(t testing.TB, dir string, raw []byte) *block62Layout {
	t.Helper()
	s, e := block62New(dir, int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	for len(raw) > 0 {
		if e = s.append(block62Tape(&raw)); e != nil {
			s.close()
			t.Fatal(e)
		}
	}
	return s
}
func TestLR62BlockTapes(t *testing.T) {
	for _, path := range block62Files(t) {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		s := block62Fill(t, t.TempDir(), raw)
		for i := 0; i < 2; i++ {
			if e = s.rewind(); e != nil {
				t.Fatal(e)
			}
			remaining := raw
			for len(remaining) > 0 {
				v := block62Tape(&remaining)
				got, e := s.next()
				if e != nil || got.p != v.p || got.s != v.s || got.c != v.c || !bytes.Equal(got.b, v.b) {
					t.Fatalf("%s block %d %v", path, i, e)
				}
			}
			if _, e = s.next(); e != io.EOF {
				t.Fatal(e)
			}
		}
		stat, e := s.f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("block62\t%s\t%d\t%d\t%d", filepath.Base(path), s.count, s.logical, stat.Size())
		s.close()
	}
}
func TestLR62BlockBoundary(t *testing.T) {
	s, e := block62New(t.TempDir(), 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	defer s.close()
	in := []block62Rec{{0, 0, 0, nil}, {1, 8, 255, []byte{2}}, {1, 1, 0, bytes.Repeat([]byte{23}, (64<<10)+1)}, {math.MaxInt64 - 5, 255, 200, []byte{22, 0, 1}}, {math.MaxInt64, 0, 0, []byte{1}}}
	for _, r := range in {
		if e = s.append(r); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.rewind(); e != nil {
		t.Fatal(e)
	}
	for i, r := range in {
		got, e := s.next()
		if e != nil || got.p != r.p || got.s != r.s || got.c != r.c || !bytes.Equal(got.b, r.b) {
			t.Fatal(i, got.p, e)
		}
	}
	if _, e = s.next(); e != io.EOF {
		t.Fatal(e)
	}
	st, e := s.f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if e = s.f.Truncate(st.Size() - 1); e != nil {
		t.Fatal(e)
	}
	if e = s.rewind(); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < len(in)-1; i++ {
		if _, e = s.next(); e != nil {
			t.Fatal(i, e)
		}
	}
	if _, e = s.next(); !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatal("known partial final record", e)
	}
}

var block62Sink int64

func BenchmarkLR62Blocks(b *testing.B) {
	d := b.TempDir()
	for _, path := range block62Files(b) {
		raw, e := os.ReadFile(path)
		if e != nil {
			b.Fatal(e)
		}
		b.Run("write/"+filepath.Base(path), func(b *testing.B) {
			b.ReportAllocs()
			var n int
			var physical int64
			for b.Loop() {
				s := block62Fill(b, d, raw)
				if e = s.rewind(); e != nil {
					b.Fatal(e)
				}
				st, e := s.f.Stat()
				if e != nil {
					b.Fatal(e)
				}
				n, physical = s.count, st.Size()
				s.close()
			}
			b.ReportMetric(float64(physical), "physical-B/op")
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*max(n, 1)), "ns/record")
		})
		b.Run("replay2/"+filepath.Base(path), func(b *testing.B) {
			s := block62Fill(b, d, raw)
			defer s.close()
			b.ReportAllocs()
			for b.Loop() {
				var sum int64
				for r := 0; r < 2; r++ {
					if e := s.rewind(); e != nil {
						b.Fatal(e)
					}
					for i := 0; i < s.count; i++ {
						v, e := s.next()
						if e != nil {
							b.Fatal(e)
						}
						sum += v.p + int64(len(v.b))
					}
				}
				block62Sink = sum
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*max(2*s.count, 1)), "ns/record")
		})
	}
}
