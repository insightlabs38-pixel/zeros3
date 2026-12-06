package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var lr62Modes = []string{"fixed", "fixed-join", "delta", "tagged", "tagged-fast"}

func init() {
	mode := os.Getenv("LR62_MODE")
	for i, s := range lr62Modes {
		if s == mode {
			lr62Mode = uint8(i)
		}
	}
}

type lr62Tape struct{ raw []byte }

func (t *lr62Tape) next() (out repIXSpoolRef) {
	h := t.raw[:14]
	n := int(binary.LittleEndian.Uint32(h[10:]))
	out = repIXSpoolRef{int64(binary.LittleEndian.Uint64(h)), h[8], h[9], t.raw[14 : 14+n]}
	t.raw = t.raw[14+n:]
	return out
}
func lr62Tapes(t testing.TB) []string {
	t.Helper()
	var out []string
	for _, p := range strings.Split(os.Getenv("LR62_TAPES"), ":") {
		if p == "" {
			continue
		}
		v, e := filepath.Glob(p)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, v...)
	}
	if len(out) == 0 {
		t.Skip("set LR62_TAPES to one or more tape paths")
	}
	return out
}
func lr62WriteTape(t testing.TB, data []byte, folder string, mode uint8) *repIXRefSpool {
	t.Helper()
	lr62Mode = mode
	s, e := repIXNewRefSpool(folder, int64(len(data)))
	if e != nil {
		t.Fatal(e)
	}
	pos := lr62Tape{data}
	for len(pos.raw) != 0 {
		ref := pos.next()
		if e := s.Append(ref.Pos, ref.Stream, ref.Class, ref.Bytes); e != nil {
			s.Close()
			t.Fatal(e)
		}
	}
	return s
}

func TestLR62NativeSpools(t *testing.T) {
	dir := t.TempDir()
	for _, path := range lr62Tapes(t) {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		for i, name := range lr62Modes {
			s := lr62WriteTape(t, raw, dir, uint8(i))
			if s.size != int64(len(raw)) {
				t.Fatalf("logical price %s", name)
			}
			if s.count > 0 && s.Append(s.last, 0, 0, nil) == nil {
				t.Fatal("accepted beyond original logical budget")
			}
			if _, e := s.Next(); e == nil {
				t.Fatal("read before rewind")
			}
			for round := 0; round < 2; round++ {
				if e := s.Rewind(); e != nil {
					t.Fatal(e)
				}
				expected := lr62Tape{raw}
				count := 0
				for len(expected.raw) != 0 {
					want := expected.next()
					got, e := s.Next()
					if e != nil || got.Pos != want.Pos || got.Stream != want.Stream || got.Class != want.Class || !bytes.Equal(got.Bytes, want.Bytes) {
						t.Fatalf("%s %s replay %d %d %v", path, name, round, count, e)
					}
					count++
				}
				if _, e := s.Next(); !errors.Is(e, io.EOF) {
					t.Fatalf("end %s %v", name, e)
				}
			}
			st, e := s.f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("price62\t%s\t%s\t%d\t%d\t%d\t%x", filepath.Base(path), name, s.count, s.size, st.Size(), sha256.Sum256(raw))
			if e := s.Close(); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func TestLR62SpoolContract(t *testing.T) {
	record := []struct {
		p             int64
		stream, class byte
		n             int
	}{
		{0, 0, 0, 0}, {0, 7, 0, 15}, {127, 6, 0, 1}, {128, 8, 0, 127}, {130, 7, 15, 16}, {1 << 20, 0, 0, 4096}, {1 << 40, 255, 255, 16384}, {1 << 60, 0, 0, 12},
	}
	for i, name := range lr62Modes {
		t.Run(name, func(t *testing.T) {
			lr62Mode = uint8(i)
			dir := t.TempDir()
			s, e := repIXNewRefSpool(dir, 1<<18)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if s.Append(-1, 0, 0, nil) == nil {
				t.Fatal("negative source accepted")
			}
			for _, v := range record {
				if e = s.Append(v.p, v.stream, v.class, bytes.Repeat([]byte{byte(v.n)}, v.n)); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Append(1<<50, 0, 0, nil); e == nil {
				t.Fatal("backward source accepted")
			}
			if e = s.Rewind(); e != nil {
				t.Fatal(e)
			}
			if e = s.Append(s.last, 0, 0, nil); e == nil {
				t.Fatal("append after rewind")
			}
			for j, v := range record {
				r, e := s.Next()
				if e != nil || r.Pos != v.p || r.Stream != v.stream || r.Class != v.class || !bytes.Equal(r.Bytes, bytes.Repeat([]byte{byte(v.n)}, v.n)) {
					t.Fatal(j, r.Pos, e)
				}
			}
			if _, e = s.Next(); !errors.Is(e, io.EOF) {
				t.Fatal("end", e)
			}
			st, e := s.f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			if e = s.f.Truncate(st.Size() - 1); e != nil {
				t.Fatal(e)
			}
			if e = s.Rewind(); e != nil {
				t.Fatal(e)
			}
			for j := 0; j < len(record)-1; j++ {
				if _, e = s.Next(); e != nil {
					t.Fatal("early error", j, e)
				}
			}
			if _, e = s.Next(); !errors.Is(e, io.ErrUnexpectedEOF) {
				t.Fatal("partial final record", e)
			}
		})
	}
}

var lr62Sink int64

func BenchmarkLR62NativeSpool(b *testing.B) {
	for _, path := range lr62Tapes(b) {
		raw, e := os.ReadFile(path)
		if e != nil {
			b.Fatal(e)
		}
		for i, mode := range lr62Modes {
			b.Run("write/"+filepath.Base(path)+"/"+mode, func(b *testing.B) {
				b.ReportAllocs()
				dir := b.TempDir()
				var records int
				var physical int64
				for b.Loop() {
					s := lr62WriteTape(b, raw, dir, uint8(i))
					if e := s.Rewind(); e != nil {
						b.Fatal(e)
					}
					st, e := s.f.Stat()
					if e != nil {
						b.Fatal(e)
					}
					records, physical = s.count, st.Size()
					if e = s.Close(); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(physical), "physical-B/op")
				b.ReportMetric(float64(records), "records/op")
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*max(records, 1)), "ns/record")
			})
			b.Run("replay2/"+filepath.Base(path)+"/"+mode, func(b *testing.B) {
				dir := b.TempDir()
				s := lr62WriteTape(b, raw, dir, uint8(i))
				defer s.Close()
				b.ReportAllocs()
				for b.Loop() {
					var sum int64
					for k := 0; k < 2; k++ {
						if e := s.Rewind(); e != nil {
							b.Fatal(e)
						}
						for j := 0; j < s.count; j++ {
							r, e := s.Next()
							if e != nil {
								b.Fatal(e)
							}
							sum += r.Pos + int64(len(r.Bytes))
						}
					}
					lr62Sink = sum
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*max(2*s.count, 1)), "ns/record")
			})
		}
	}
}
