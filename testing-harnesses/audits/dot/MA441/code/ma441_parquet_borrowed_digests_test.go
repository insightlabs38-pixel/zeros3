package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func ma441Fixture(t testing.TB) (*repCall, repPQGetter, []byte) {
	t.Helper()
	const slots = 32768
	p := &repPQRecipe{Ver: repPQrecipeVersionStream}
	data := bytes.Repeat([]byte{2, 13, 49, 51, 76, 81, 83, 17}, 16)
	h := sha256.Sum256(data)
	for i := range slots {
		p.Digests = append(p.Digests, h)
		p.Segs = append(p.Segs, repPQSeg{Kind: repPQSegFrameComp, Len: int64(len(data)), Off: int64(i * len(data)), Total: int64(len(data)), Member: i})
	}
	p.Size = int64(slots * len(data))
	wire, _ := p.Marshal()
	r := &repObject{Kind: repKindParquet, Size: p.Size, Recipe: wire[:len(wire)-slots*32]}
	for range slots {
		r.Members = append(r.Members, repMember{Role: repStored, SHA: h, Size: int64(len(data))})
	}
	return &repCall{Rep: r}, func(id repPQID) ([]byte, error) {
		if id != h {
			return nil, fmt.Errorf("unlisted component")
		}
		return data, nil
	}, bytes.Repeat(data, slots)
}
func TestMA441ParquetBorrowedMembers(t *testing.T) {
	for _, f := range ma434Cases(t) {
		c := ma434Call(t, f)
		if c.Rep.Kind != repKindParquet {
			continue
		}
		wire, _, e := repSCparquetParse(c)
		now, g := repSCparquetReadRecipe(c)
		if e != nil || g != nil || len(now.borrowedMembers) != len(c.Rep.Members) {
			t.Fatal(e, g)
		}
		newWire, _ := now.Marshal()
		if !bytes.Equal(wire, newWire) {
			t.Fatal("native wire drift", f.Name)
		}
	}
	c, get, raw := ma441Fixture(t)
	wire, a, e := repSCparquetParse(c)
	p, f := repSCparquetReadRecipe(c)
	if e != nil || f != nil || len(p.Digests) != 0 || p.digestCount() != len(a.Digests) {
		t.Fatal(e, f)
	}
	packed, _ := p.Marshal()
	if !bytes.Equal(packed, wire) {
		t.Fatal("wire differs")
	}
	for i := range 300 {
		off := int64(i) * 22937 % p.Size
		n := min(4096, p.Size-off)
		var prior repPQRangeStats
		for j, x := range []*repPQRecipe{a, p} {
			var g bytes.Buffer
			result, e := repPQdecodeRange(&g, x, get, off, n, repStructuredParquetLimits())
			if e != nil || !bytes.Equal(g.Bytes(), raw[off:off+n]) || j > 0 && result != prior {
				t.Fatal(i, off, n, e)
			}
			prior = result
		}
	}
	alt := *c.Rep
	alt.Recipe = append(bytes.Clone(c.Rep.Recipe), alt.Members[0].SHA[:]...)
	alt.Members = alt.Members[1:]
	p, e = repSCparquetReadRecipe(&repCall{Rep: &alt})
	if e != nil || p.borrowedMembers != nil {
		t.Fatal("noncanonical split", e)
	}
	t.Logf("MA441 %d ordered diagnostic components, 600 exact ranges and matching work; authentic streams matched existing recipe wire", len(c.Rep.Members))
}
func BenchmarkMA441ParquetBorrowedMembers(b *testing.B) {
	c, get, _ := ma441Fixture(b)
	for _, l := range []struct {
		name   string
		borrow bool
	}{{"wire", false}, {"borrow", true}} {
		b.Run(l.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var p *repPQRecipe
				var e error
				if l.borrow {
					p, e = repSCparquetReadRecipe(c)
				} else {
					_, p, e = repSCparquetParse(c)
				}
				if e != nil {
					b.Fatal(e)
				}
				if _, e = repPQdecodeRange(io.Discard, p, get, 0, 4096, repStructuredParquetLimits()); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
