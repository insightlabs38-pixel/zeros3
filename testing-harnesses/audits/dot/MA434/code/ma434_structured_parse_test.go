package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

func ma434Cases(t testing.TB) []repLabCodecFixture {
	t.Helper()
	data, e := os.ReadFile("testing-harnesses/z4/testdata/a3-structured/lab-structured.json")
	if e != nil {
		t.Fatal(e)
	}
	var fs []repLabCodecFixture
	if e = json.Unmarshal(data, &fs); e != nil {
		t.Fatal(e)
	}
	return fs
}
func ma434Call(t testing.TB, f repLabCodecFixture) *repCall {
	t.Helper()
	src := newRepMem()
	for _, data := range f.Objects {
		src.put(data)
	}
	id := src.put(f.Root)
	env := &repEnv{Src: src, Limits: repProdLimits}
	c, e := env.open(id)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func ma434Legacy(c *repCall, w io.Writer, off, n int64) error {
	switch c.Rep.Kind {
	case repKindParquet:
		r, e := repSCparquetRecipe(c)
		if e != nil {
			return e
		}
		_, e = repPQDecodeRange(w, r, func(h repPQID) ([]byte, error) { return c.structuredGet(h) }, off, n, repStructuredParquetLimits())
		return e
	case repKindSST:
		r, e := repSCsstRecipe(c)
		if e != nil {
			return e
		}
		_, e = repSSDecodeRange(w, r, func(h repSSID) ([]byte, error) { return c.structuredGet(h) }, off, n, repStructuredSSTLimits())
		return e
	}
	return fmt.Errorf("unsupported test kind")
}
func ma434New(c *repCall, w io.Writer, off, n int64) error {
	if c.Rep.Kind == repKindParquet {
		_, e := repSCParquetRangeTo(c, w, off, n)
		return e
	}
	_, rec, e := repSCsstParse(c)
	if e != nil {
		return e
	}
	_, e = repSSdecodeParsedRange(w, rec, func(h repSSID) ([]byte, error) { return c.structuredGet(h) }, off, n, repStructuredSSTLimits().norm())
	return e
}
func TestMA434StructuredParseOnce(t *testing.T) {
	for _, f := range ma434Cases(t) {
		t.Run(f.Name, func(t *testing.T) {
			c := ma434Call(t, f)
			if c.Rep.Kind != repKindParquet && c.Rep.Kind != repKindSST {
				return
			}
			pick := func(off, n int64) {
				t.Helper()
				for _, read := range []func(*repCall, io.Writer, int64, int64) error{ma434Legacy, ma434New} {
					var y bytes.Buffer
					call := *c
					if e := read(&call, &y, off, n); e != nil || !bytes.Equal(y.Bytes(), f.Input[off:off+n]) {
						t.Fatal(off, n, e)
					}
				}
			}
			pick(0, c.Rep.Size)
			for i := range 26 {
				off := int64(i) * 9029 % (c.Rep.Size + 1)
				pick(off, min(4096, c.Rep.Size-off))
			}
			broken := *c.Rep
			broken.Size++
			c.Rep = &broken
			for _, read := range []func(*repCall, io.Writer, int64, int64) error{ma434Legacy, ma434New} {
				if e := read(c, io.Discard, 0, 1); e == nil {
					t.Fatal("wrong metadata size accepted")
				}
			}
			t.Logf("MA434 %s exact native ranges and size refusal; bytes %d members %d", f.Name, len(f.Input), len(c.Rep.Members))
		})
	}
}
func BenchmarkMA434StructuredParseOnce(b *testing.B) {
	for _, f := range ma434Cases(b) {
		c := ma434Call(b, f)
		if c.Rep.Kind != repKindParquet && c.Rep.Kind != repKindSST {
			continue
		}
		off := c.Rep.Size / 2
		n := min(4096, c.Rep.Size-off)
		for _, l := range []struct {
			name string
			fn   func(*repCall, io.Writer, int64, int64) error
		}{{"twice", ma434Legacy}, {"once", ma434New}} {
			b.Run(f.Name+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					k := *c
					if e := l.fn(&k, io.Discard, off, n); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
