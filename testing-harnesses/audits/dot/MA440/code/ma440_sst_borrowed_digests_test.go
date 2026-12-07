package main

import (
	"bytes"
	"io"
	"testing"
)

func ma440Call(t testing.TB) (*repCall, repSSGetter, []byte) {
	t.Helper()
	p, g, raw := ma437Fixture(t)
	wire, _ := p.Marshal()
	r := &repObject{Kind: repKindSST, Size: p.Size, Recipe: wire[:len(wire)-len(p.Digests)*32]}
	for _, h := range p.Digests {
		b, e := g(h)
		if e != nil {
			t.Fatal(e)
		}
		r.Members = append(r.Members, repMember{SHA: h, Role: repStored, Size: int64(len(b))})
	}
	return &repCall{Rep: r}, g, raw
}
func TestMA440BorrowedSSTMembers(t *testing.T) {
	c, get, raw := ma440Call(t)
	wire, a, e := repSCsstParse(c)
	b, f := repSCsstReadRecipe(c)
	if e != nil || f != nil || len(b.Digests) != 0 || len(b.borrowedMembers) != len(a.Digests) {
		t.Fatal(e, f)
	}
	now, _ := b.Marshal()
	if !bytes.Equal(now, wire) {
		t.Fatal("different canonical serialization")
	}
	for i := range 400 {
		off := int64(i) * 25939 % b.Size
		n := min(4096, b.Size-off)
		for _, p := range []*repSSRecipe{a, b} {
			var out bytes.Buffer
			if _, e := repSSdecodeParsedRange(&out, p, get, off, n, repStructuredSSTLimits().norm()); e != nil || !bytes.Equal(out.Bytes(), raw[off:off+n]) {
				t.Fatal(i, e)
			}
		}
	}
	// Move one digest into the legacy embedded suffix; the old adapter accepted
	// this split, so the candidate must carry it through the noncanonical fallback.
	alt := *c.Rep
	alt.Recipe = append(bytes.Clone(c.Rep.Recipe), c.Rep.Members[0].SHA[:]...)
	alt.Members = alt.Members[1:]
	p, e := repSCsstReadRecipe(&repCall{Rep: &alt})
	if e != nil || p.borrowedMembers != nil {
		t.Fatal("legacy fallback", e)
	}
	if old, _ := p.Marshal(); !bytes.Equal(old, wire) {
		t.Fatal("fallback wire")
	}
	t.Logf("MA440 authentic SST recipe grammar with %d diagnostic members: 800 paired ranges exact, and accepted legacy split retained", len(c.Rep.Members))
}
func BenchmarkMA440BorrowedSSTMembers(b *testing.B) {
	c, get, raw := ma440Call(b)
	for _, l := range []struct {
		name   string
		borrow bool
	}{{"wire", false}, {"borrow", true}} {
		b.Run(l.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var p *repSSRecipe
				var e error
				if l.borrow {
					p, e = repSCsstReadRecipe(c)
				} else {
					_, p, e = repSCsstParse(c)
				}
				if e != nil {
					b.Fatal(e)
				}
				if _, e = repSSdecodeParsedRange(io.Discard, p, get, 0, min(4096, int64(len(raw))), repStructuredSSTLimits().norm()); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
