package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func ma437Fixture(t testing.TB) (*repSSRecipe, repSSGetter, []byte) {
	t.Helper()
	const blocks = 32768
	p := &repSSRecipe{Form: repSSFormBlocks}
	block := bytes.Repeat([]byte{1, 4, 9, 16, 25, 36, 49, 64}, 16)
	hash := sha256.Sum256(block)
	tail := []byte("unchanged exact footer control")
	tailHash := sha256.Sum256(tail)
	r := repSSBlockRec{CSize: uint64(len(block)), Decoded: uint64(len(block)), Trailer: [repSStrailerLen]byte{0, 1, 2, 3, 4}}
	for range blocks {
		p.Blocks = append(p.Blocks, r)
		p.Digests = append(p.Digests, hash)
	}
	p.Digests = append(p.Digests, tailHash)
	p.TailLen = int64(len(tail))
	p.Size = int64((len(block)+repSStrailerLen)*blocks) + p.TailLen
	wire, _ := p.Marshal()
	parsed, e := repSSParseRecipe(wire, repStructuredSSTLimits())
	if e != nil {
		t.Fatal(e)
	}
	return parsed, func(h repSSID) ([]byte, error) {
		switch h {
		case hash:
			return block, nil
		case tailHash:
			return tail, nil
		}
		return nil, fmt.Errorf("unlisted")
	}, append(bytes.Repeat(append(bytes.Clone(block), r.Trailer[:]...), blocks), tail...)
}
func TestMA437SSTPrefixPositions(t *testing.T) {
	rec, get, orig := ma437Fixture(t)
	cuts := [][2]int64{{0, rec.Size}, {0, 0}, {rec.Size, 0}, {rec.Size - rec.TailLen - 2, 24}, {128, 16}, {126, 4096}}
	for i := range 160 {
		a := int64(i) * 37733 % rec.Size
		cuts = append(cuts, [2]int64{a, min(4096, rec.Size-a)})
	}
	for _, c := range cuts {
		var rows [2]repSSRangeStats
		for i, read := range []func(io.Writer, *repSSRecipe, repSSGetter, int64, int64, repSSLimits) (repSSRangeStats, error){ma437Reference, repSSdecodeParsedRange} {
			var out bytes.Buffer
			st, e := read(&out, rec, get, c[0], c[1], repStructuredSSTLimits().norm())
			rows[i] = st
			if e != nil || !bytes.Equal(out.Bytes(), orig[c[0]:c[0]+c[1]]) {
				t.Fatal(c, i, e)
			}
		}
		if rows[0] != rows[1] {
			t.Fatal("different component work", c, rows)
		}
	}
	t.Logf("MA437 replays %d parsed blocks, exact whole/seams/tail and component work", len(rec.Blocks))
}
func BenchmarkMA437SSTPrefixPositions(b *testing.B) {
	rec, get, _ := ma437Fixture(b)
	for _, l := range []struct {
		name string
		read func(io.Writer, *repSSRecipe, repSSGetter, int64, int64, repSSLimits) (repSSRangeStats, error)
	}{{"old", ma437Reference}, {"new", repSSdecodeParsedRange}} {
		for _, s := range []struct {
			name string
			off  int64
		}{{"front", 0}, {"middle", rec.Size / 2}, {"late", rec.Size - 8192}} {
			b.Run(s.name+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, e := l.read(io.Discard, rec, get, s.off, 4096, repStructuredSSTLimits().norm()); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
