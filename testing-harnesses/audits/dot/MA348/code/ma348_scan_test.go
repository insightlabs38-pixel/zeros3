package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

type ma348Cut struct {
	d                 []byte
	start, end, until int64
	fault             error
}

func (c ma348Cut) ReadAt(p []byte, off int64) (int, error) {
	if off >= c.start && off < c.end {
		if off >= c.until {
			return 0, c.fault
		}
		if off+int64(len(p)) > c.until {
			n := copy(p, c.d[off:c.until])
			return n, c.fault
		}
	}
	return bytes.NewReader(c.d).ReadAt(p, off)
}
func TestMA348BatchScanExact(t *testing.T) {
	for _, n := range []int{0, 1, 8, 257, 8193} {
		path, want, sha := ma347Pack(t, n, -1)
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		size := int64(len(raw))
		id, e := readPackIndexIdentity(bytes.NewReader(raw), size)
		if e != nil {
			t.Fatal(e)
		}
		for _, buffer := range []int{0, 16, 51, 52, 97, 4096, 262144} {
			b := func() *bufio.Reader {
				if buffer == 0 {
					return nil
				}
				return bufio.NewReaderSize(bytes.NewReader(nil), buffer)
			}
			var out []packEntry
			sum, e := scanPackLayout(bytes.NewReader(raw), size, b(), nil, func(i uint64, p *packEntry) error {
				if int(i) != len(out) {
					t.Fatal("wrong order")
				}
				out = append(out, *p)
				return nil
			})
			if e != nil || sum != sha || !slices.Equal(out, want) {
				t.Fatal(n, buffer, e)
			}
			for _, cut := range []int{0, 1, 7, 19, n - 1, n / 2} {
				if cut < 0 || cut >= n {
					continue
				}
				for _, part := range []int64{0, 1, 51} {
					for _, kind := range []error{io.EOF, errors.New("generated short reader")} {
						stop := int64(id.offset) + int64(cut*packIndexEntrySize) + part
						r := ma348Cut{raw, int64(id.offset), int64(id.offset + id.length), stop, kind}
						out = nil
						sum, e := scanPackLayout(r, size, b(), nil, func(i uint64, p *packEntry) error { out = append(out, *p); return nil })
						target := kind
						if kind == io.EOF && part != 0 {
							target = io.ErrUnexpectedEOF
						}
						if !errors.Is(e, target) || sum != sha || !slices.Equal(out, want[:cut]) || e.Error() != fmt.Sprintf("pack: reading index entry %d: %v", cut, target) {
							t.Fatalf("n=%d buffer=%d cut=%d partial=%d expected=%v got=%v rows=%d", n, buffer, cut, part, target, e, len(out))
						}
					}
				}
			}
		}
	}
}

var ma348Checksum [32]byte

func BenchmarkMA348ScannedRows(b *testing.B) {
	for _, n := range []int{64, 512, 4096, 65536} {
		path, _, _ := ma347Pack(b, n, -1)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			f, e := os.Open(path)
			if e != nil {
				b.Fatal(e)
			}
			defer f.Close()
			st, e := f.Stat()
			if e != nil {
				b.Fatal(e)
			}
			br := bufio.NewReaderSize(bytes.NewReader(nil), 256<<10)
			b.ReportAllocs()
			for b.Loop() {
				ma348Checksum, e = scanPackLayout(f, st.Size(), br, nil, func(uint64, *packEntry) error { return nil })
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
