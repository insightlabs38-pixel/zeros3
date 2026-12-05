package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func lr53Packed(width, n, variant int) []byte {
	p := binary.AppendUvarint(nil, 128)
	p = binary.AppendUvarint(p, 4)
	p = binary.AppendUvarint(p, uint64(n))
	if n == 0 {
		return p
	}
	p = binary.AppendVarint(p, 65536)
	rem := n - 1
	mask := uint64(1)<<uint(width) - 1
	uints := uint64(31)
	for rem > 0 {
		var low int64
		var base uint64
		switch {
		case width == 32:
			low = -(1 << 31)
			base = 1 << 31
		case width >= 5 && variant == 1:
			base = (uint64(1) << uint(width-2))
			low = -int64(base)
		case width != 0:
			low = -1
		}
		p = binary.AppendVarint(p, low)
		p = append(p, byte(width), byte(width), byte(width), byte(width))
		for k := 0; k < 4; k++ {
			b := make([]byte, 4*width)
			for j := 0; j < 32; j++ {
				uints = uints*0x98953 + 5467
				v := (base + uints%7) & mask
				if j >= rem {
					v = uints & mask
				} // valid uninterpreted padding
				for e := 0; e < width; e++ {
					q := j*width + e
					b[q/8] |= byte(v>>uint(e)&1) << uint(q%8)
				}
			}
			p = append(p, b...)
			rem -= 32
		}
	}
	return p
}
func lr53ValuesOf[T ~int | ~int32](vals []T) []int64 {
	r := make([]int64, len(vals))
	for i, v := range vals {
		r[i] = int64(v)
	}
	return r
}
func TestLR53Widths(t *testing.T) {
	h := sha256.New()
	checks := 0
	for w := 0; w <= 32; w++ {
		for _, n := range []int{0, 1, 2, 31, 32, 33, 127, 128, 129, 1027} {
			for shape := 0; shape < 2; shape++ {
				b := lr53Packed(w, n, shape)
				for _, cut := range []int{len(b), len(b) / 2, max(0, len(b)-1)} {
					input := b[:cut]
					ref, ru, re := lr53Slow(input, n)
					x, u, e := repPQdeltaLengths(input, n)
					if u != ru || fmt.Sprint(e) != fmt.Sprint(re) || !slices.Equal(lr53ValuesOf(x), lr53ValuesOf(ref)) {
						t.Fatalf("width=%d n=%d shape=%d cut=%d: u=%d/%d errors=%v and %v", w, n, shape, cut, u, ru, e, re)
					}
					fmt.Fprintf(h, "%d:%d:%d:%d:%d:%v\n", w, n, shape, cut, u, e)
					checks++
				}
			}
		}
	}
	t.Logf("width grid checked=%d digest=%x", checks, h.Sum(nil))
}

type lr53Page struct {
	raw   []byte
	count int
}

func lr53Files(t testing.TB) []string {
	t.Helper()
	fs, e := filepath.Glob(filepath.Join(os.Getenv("LR53_ASSETS"), "*.parquet"))
	if e != nil || len(fs) < 6 {
		t.Fatal("delta asset inventory", len(fs), e)
	}
	return fs
}
func lr53Pages(t testing.TB, file []byte) []lr53Page {
	t.Helper()
	in := bytes.NewReader(file)
	f, e := repPQOpen(in, int64(len(file)), repPQLimits{})
	if e != nil {
		t.Fatal(e)
	}
	a := repPQNewAnalyzer(in, f, repPQLimits{})
	var all []lr53Page
	for gi := range f.RowGroups {
		for j := range f.RowGroups[gi].Chunks {
			c := &f.RowGroups[gi].Chunks[j]
			e = f.Pages(in, c, func(p *repPQPage, h []byte) error {
				if p.Type != repPQPageDataV2 || p.Enc != repPQEncDeltaLenBA {
					return nil
				}
				_, v, _, e := a.readPage(c, p, a.spec(c.Col))
				if e != nil {
					return e
				}
				all = append(all, lr53Page{v, int(p.NumValues - p.NumNulls)})
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	return all
}
func TestLR53Native(t *testing.T) {
	for _, p := range lr53Files(t) {
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		pages := lr53Pages(t, data)
		if len(pages) == 0 {
			t.Fatal("missing real DELTA_LENGTH pages", p)
		}
		h := sha256.New()
		rows := 0
		for _, page := range pages {
			vals, u, e := repPQdeltaLengths(page.raw, page.count)
			ref, ru, re := lr53Slow(page.raw, page.count)
			if e != nil || re != nil || u != ru || !slices.Equal(lr53ValuesOf(vals), lr53ValuesOf(ref)) {
				t.Fatal("physical producer prefix differs", p, e, re)
			}
			r, code, e := repPQdecodeDeltaLength(page.raw, page.count, repPQLimits{})
			if e != nil {
				t.Fatal(e)
			}
			b, ok := repPQencodeDeltaLength(&r, code)
			if !ok || !bytes.Equal(b, page.raw) {
				t.Fatal("physical page reencode differs", p)
			}
			fmt.Fprintf(h, "%x:%x;", sha256.Sum256(r.buf), sha256.Sum256(code))
			rows += page.count
		}
		key := filepath.Base(p)
		wire, st, get, reads, e := ma88Native(t, data, repPQOptions{Limits: repPQLimits{Hard: true}})
		if e != nil || st.LogicalChunks == 0 {
			t.Fatal(key, e, st.OpaqueWhy)
		}
		var out bytes.Buffer
		if e = repPQDecode(&out, wire, get, repPQLimits{Hard: true}); e != nil || !bytes.Equal(out.Bytes(), data) {
			t.Fatal("whole differs", key, e)
		}
		for _, o := range []int64{0, 4, int64(len(data) / 4), int64(len(data) / 2), int64(len(data) - 4096)} {
			out.Reset()
			st, e := repPQDecodeRange(&out, wire, get, o, 4096, repPQLimits{Hard: true})
			if e != nil || !bytes.Equal(out.Bytes(), data[o:o+4096]) {
				t.Fatal("slice differs", key, o, e)
			}
			fmt.Fprintf(h, "%x %+v;", sha256.Sum256(out.Bytes()), st)
		}
		js, e := json.Marshal(st)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("native %s physical=%d values=%d recipe=%x stats=%x receipts=%x calls=%d bytes=%d", key, len(pages), rows, sha256.Sum256(wire), sha256.Sum256(js), h.Sum(nil), reads.calls, reads.n)
	}
}
func BenchmarkLR53Widths(b *testing.B) {
	for _, w := range []int{0, 1, 2, 4, 7, 8, 12, 16, 23, 24, 31, 32} {
		p := lr53Packed(w, 5025, 1)
		b.Run(fmt.Sprintf("w%02d", w), func(b *testing.B) {
			b.ReportAllocs()
			b.ReportMetric(5025, "values/op")
			for j := 0; j < b.N; j++ {
				if _, _, e := repPQdeltaLengths(p, 5025); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func BenchmarkLR53Native(b *testing.B) {
	for _, p := range lr53Files(b) {
		data, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		pages := lr53Pages(b, data)
		if len(pages) == 0 {
			b.Fatal("no DELTA pages")
		}
		b.Run(filepath.Base(p)+"/unpack", func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				p := pages[j%len(pages)]
				if _, _, e := repPQdeltaLengths(p.raw, p.count); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(filepath.Base(p)+"/round", func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				p := pages[j%len(pages)]
				r, pre, e := repPQdecodeDeltaLength(p.raw, p.count, repPQLimits{})
				if e != nil {
					b.Fatal(e)
				}
				got, ok := repPQencodeDeltaLength(&r, pre)
				if !ok || len(got) != len(p.raw) {
					b.Fatal("round")
				}
			}
		})
	}
}
