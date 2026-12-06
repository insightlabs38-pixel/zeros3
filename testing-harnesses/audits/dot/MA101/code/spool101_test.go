package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

type sp101Line struct {
	pos, off, seq int64
	stream, cls   uint8
	payload       []byte
}

func sp101Corpus(n int, scrambled bool) []sp101Line {
	out := make([]sp101Line, n)
	for i := range out {
		pos := i / 3
		if scrambled {
			pos = (i * 17) % 257
		}
		data := sha256.Sum256([]byte(fmt.Sprint(i)))
		out[i] = sp101Line{int64(pos), int64((i * 37) % 109), int64(i), uint8(i % 8), uint8(i % 24), bytes.Clone(data[:i%33])}
	}
	return out
}
func sp101Flat(data []sp101Line) []byte {
	var out []byte
	for _, v := range data {
		out = binary.LittleEndian.AppendUint64(out, uint64(v.pos))
		out = append(out, v.stream, v.cls)
		out = binary.LittleEndian.AppendUint32(out, uint32(len(v.payload)))
		out = append(out, v.payload...)
	}
	return out
}
func sp101Check(t *testing.T, s *repIXRefSpool, want []sp101Line) {
	t.Helper()
	for i, v := range want {
		a, e := s.Next()
		if e != nil || a.Pos != v.pos || a.Stream != v.stream || a.Class != v.cls || !bytes.Equal(a.Bytes, v.payload) {
			t.Fatalf("record %d got %+v/%v want %+v", i, a, e, v)
		}
	}
	a, e := s.Next()
	if e != io.EOF {
		t.Fatalf("EOF %+v %v", a, e)
	}
}
func TestMA101Spools(t *testing.T) {
	const count = 21003
	dir := t.TempDir()
	for _, kind := range []string{"linear", "sorted"} {
		t.Run(kind, func(t *testing.T) {
			ctrl := sp101Corpus(count, kind == "sorted")
			s, e := repIXNewRefSpool(dir, 1<<30)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var temp [32]byte
			var runSHA [][32]byte
			if kind == "sorted" {
				a, e := repIXNewSortedRefSpool(dir, count, 1<<30)
				if e != nil {
					t.Fatal(e)
				}
				defer a.Close()
				for _, v := range ctrl {
					n := copy(temp[:], v.payload)
					if e := a.Append(v.pos, v.off, v.stream, v.cls, temp[:n]); e != nil {
						t.Fatal(e)
					}
					clear(temp[:])
				}
				if e := a.CopySorted(s); e != nil {
					t.Fatal(e)
				}
				for _, file := range a.runs {
					raw, e := os.ReadFile(file)
					if e != nil {
						t.Fatal(e)
					}
					runSHA = append(runSHA, sha256.Sum256(raw))
				}
				slices.SortFunc(ctrl, func(a, b sp101Line) int {
					for _, pair := range [][2]int64{{a.pos, b.pos}, {a.off, b.off}, {a.seq, b.seq}} {
						if pair[0] < pair[1] {
							return -1
						}
						if pair[0] > pair[1] {
							return 1
						}
					}
					return 0
				})
			} else {
				for _, v := range ctrl {
					n := copy(temp[:], v.payload)
					if e := s.Append(v.pos, v.stream, v.cls, temp[:n]); e != nil {
						t.Fatal(e)
					}
					clear(temp[:])
				}
			}
			if e := s.Rewind(); e != nil {
				t.Fatal(e)
			}
			raw, e := os.ReadFile(s.f.Name())
			if e != nil || !bytes.Equal(raw, sp101Flat(ctrl)) {
				t.Fatal("wire", e, len(raw))
			}
			sp101Check(t, s, ctrl)
			if e := s.Rewind(); e != nil {
				t.Fatal(e)
			}
			sp101Check(t, s, ctrl)
			before := s.count
			if e := s.Append(0, 0, 0, nil); e == nil || s.count != before {
				t.Fatal("read-phase append")
			}
			t.Logf("spool\t%s\t%d\t%d\t%x\t%x", kind, len(ctrl), len(raw), sha256.Sum256(raw), runSHA)
		})
	}
}
func TestMA101OrdinaryIOAndLimits(t *testing.T) {
	dir := t.TempDir()
	for _, size := range []int64{0, 13, 14, 15, 32} {
		s, e := repIXNewRefSpool(dir, size)
		if e != nil {
			t.Fatal(e)
		}
		v := s.Append(0, 0, 0, nil)
		if (v == nil) != (size >= 14) {
			t.Fatal(size, v)
		}
		if size >= 14 && s.size != 14 {
			t.Fatal("size changed")
		}
		if size < 14 && s.size != 0 {
			t.Fatal("rejection consumed budget")
		}
		if e := s.Close(); e != nil {
			t.Fatal(e)
		}
	}
	s, e := repIXNewRefSpool(dir, 100)
	if e != nil {
		t.Fatal(e)
	}
	if e := s.Append(5, 1, 2, []byte("test")); e != nil {
		t.Fatal(e)
	}
	if e := s.f.Close(); e != nil {
		t.Fatal(e)
	}
	if e := s.Rewind(); !errors.Is(e, os.ErrClosed) {
		t.Fatal("closed spool error", e)
	}
	_ = s.Close()
}

var sp101Bytes []byte

func BenchmarkMA101Spools(b *testing.B) {
	dir := b.TempDir()
	for _, n := range []int{64, 4096, 65536} {
		ctrl := sp101Corpus(n, false)
		b.Run(fmt.Sprintf("linear/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s, e := repIXNewRefSpool(dir, 1<<30)
				if e != nil {
					b.Fatal(e)
				}
				for _, v := range ctrl {
					if e := s.Append(v.pos, v.stream, v.cls, v.payload); e != nil {
						b.Fatal(e)
					}
				}
				for pass := 0; pass < 2; pass++ {
					if e := s.Rewind(); e != nil {
						b.Fatal(e)
					}
					for range ctrl {
						a, e := s.Next()
						if e != nil {
							b.Fatal(e)
						}
						sp101Bytes = a.Bytes
					}
				}
				if e := s.Close(); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
	ctrl := sp101Corpus(65536, true)
	b.Run("sorted/65536", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s, e := repIXNewRefSpool(dir, 1<<30)
			if e != nil {
				b.Fatal(e)
			}
			a, e := repIXNewSortedRefSpool(dir, len(ctrl), 1<<30)
			if e != nil {
				b.Fatal(e)
			}
			for _, v := range ctrl {
				if e := a.Append(v.pos, v.off, v.stream, v.cls, v.payload); e != nil {
					b.Fatal(e)
				}
			}
			if e := a.CopySorted(s); e != nil {
				b.Fatal(e)
			}
			if e := s.Rewind(); e != nil {
				b.Fatal(e)
			}
			for range ctrl {
				a, e := s.Next()
				if e != nil {
					b.Fatal(e)
				}
				sp101Bytes = a.Bytes
			}
			if e := a.Close(); e != nil {
				b.Fatal(e)
			}
			if e := s.Close(); e != nil {
				b.Fatal(e)
			}
		}
	})
}
