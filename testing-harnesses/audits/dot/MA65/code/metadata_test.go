package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

var ma65MetaSHA = sha256.Sum256([]byte("generated material"))

func ma65OldMetadataLen(g *rgGraph, size int64, bases []int32, ps []authPiece) (int64, error) {
	r := authRecord{SHA: ma65MetaSHA, Size: size, Gen: 1, Form: authFormDelta, Depth: 1, Sketch: make([]uint64, 16), Pieces: ps}
	for _, b := range bases {
		r.Bases = append(r.Bases, xdBaseRef{g.nodes[b].sha, g.nodes[b].size})
	}
	data, err := r.marshal()
	return int64(len(data)), err
}
func TestMA65DeltaMetadataLen(t *testing.T) {
	rng := rand.New(rand.NewPCG(65, 321))
	g := &rgGraph{}
	for _, n := range []int64{1, 127, 128, 16383, 16384, 2097151, 2097152, 1 << 32, math.MaxInt64} {
		g.nodes = append(g.nodes, &rgNode{size: n})
	}
	compare := func(size int64, b []int32, p []authPiece) {
		t.Helper()
		s, se := ma65OldMetadataLen(g, size, b, p)
		x, xe := g.deltaMetadataLen(size, b, p)
		if s != x || se != xe {
			t.Fatalf("size=%d bases=%d parts=%d got=(%d,%v) want=(%d,%v)", size, len(b), len(p), x, xe, s, se)
		}
	}
	for _, cnt := range []int{0, 1, 3, 7, 127, 128, 129, 1024, authMaxPieces, authMaxPieces + 1} {
		ps := make([]authPiece, cnt)
		for k := range ps {
			ps[k].Len = g.nodes[k%len(g.nodes)].size
		}
		compare(1, []int32{1, 3}, ps)
	}
	for i := 0; i < 3000; i++ {
		b := make([]int32, rng.IntN(xdMaxBases+2))
		p := make([]authPiece, rng.IntN(32))
		for k := range b {
			b[k] = int32(rng.IntN(len(g.nodes)))
		}
		for k := range p {
			p[k].Len = int64(rng.Uint64N(1 << 55))
		}
		compare(g.nodes[rng.IntN(len(g.nodes))].size, b, p)
	}
	compare(0, nil, nil)
}

var ma65MetaN int64

func BenchmarkMA65DeltaMetadata(b *testing.B) {
	g := &rgGraph{nodes: []*rgNode{{size: 94047}, {size: 1 << 22}, {size: 1 << 36}, {size: 127}}}
	for _, n := range []int{1, 3, 8, 32, 128} {
		ps := make([]authPiece, n)
		for k := range ps {
			ps[k] = authPiece{sha256.Sum256([]byte(fmt.Sprint(k))), 96 + int64(k*511)}
		}
		for _, m := range []string{"marshal", "size"} {
			b.Run(fmt.Sprintf("%d/%s", n, m), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var e error
					if m == "marshal" {
						ma65MetaN, e = ma65OldMetadataLen(g, 10<<20, []int32{0, 1, 2}, ps)
					} else {
						ma65MetaN, e = g.deltaMetadataLen(10<<20, []int32{0, 1, 2}, ps)
					}
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
