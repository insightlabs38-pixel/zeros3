package main

import (
	"crypto/sha256"
	"testing"
)

func TestBacklogDelta102Size(t *testing.T) {
	sizes := []int64{1, 2, 127, 128, 129, 16383, 16384, 16385, 2097151, 2097152, 1 << 31, 1 << 40}
	g := &rgGraph{}
	for _, size := range sizes {
		g.nodes = append(g.nodes, &rgNode{size: size})
	}
	for _, size := range sizes {
		nd := &rgNode{size: size}
		for n := 0; n <= 4; n++ {
			o := &rgOpt{}
			for j := 0; j < n; j++ {
				o.bases = append(o.bases, int32((int(size%11)+j)%len(g.nodes)))
			}
			for _, count := range []int{0, 1, 127, 128, 129, 16383, 16384} {
				ps := make([]authPiece, count)
				for i := range ps {
					ps[i] = authPiece{SHA: sha256.Sum256([]byte{byte(i), byte(i >> 8)}), Len: sizes[i%len(sizes)]}
				}
				rec := authRecord{Size: nd.size, Gen: 1, Form: authFormDelta, Depth: 1, Sketch: make([]uint64, 16), Pieces: ps}
				for _, id := range o.bases {
					rec.Bases = append(rec.Bases, xdBaseRef{g.nodes[id].sha, g.nodes[id].size})
				}
				b, e := rec.marshal()
				n, e2 := g.deltaShellMetaSize(nd, o, ps)
				if e != nil || e2 != nil || n != int64(len(b)) {
					t.Fatal("raw price differs", size, count, len(b), n, e, e2)
				}
			}
		}
	}
	if _, e := g.deltaShellMetaSize(&rgNode{size: 1}, &rgOpt{}, make([]authPiece, authMaxPieces+1)); e == nil {
		t.Fatal("piece limit")
	}
}
