package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"reflect"
	"testing"
)

func ma66ShareFixture(n, verts int) *rgGraph {
	var ch []chunkRef
	refs := map[[32]byte]int32{}
	for k := range n {
		h := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(k)))
		z := int64(145 + (k*83)%7980)
		ch = append(ch, chunkRef{SHA256: fmt.Sprintf("%x", h), Length: z})
		refs[h] = int32(k%7 + 1)
	}
	pts := make([]rsFeat, verts)
	for i := range pts {
		pts[i].pos = uint32((3253 * i) % max(2, 240*n))
	}
	g := &rgGraph{nodes: []*rgNode{{obj: &authObj{man: manifestV1{Chunks: ch}}}}, chunkRefs: refs}
	g.rs = &rsIndex{feats: [][]rsFeat{pts}}
	return g
}
func TestMA66ExactShare(t *testing.T) {
	for _, n := range []int{0, 1, 2, 4, 8, 9, 42, 1086} {
		g := ma66ShareFixture(n, 512)
		got := g.rsShare(0)
		want := make([]int32, len(g.rs.feats[0]))
		for j, f := range g.rs.feats[0] {
			off := int64(f.pos) << rsPosShift
			for k, chunk := range g.nodes[0].obj.man.Chunks {
				if off < chunk.Length {
					want[j] = int32(k%7 + 1)
					break
				}
				off -= chunk.Length
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("different reference counts for %d chunks", n)
		}
	}
}
func TestMA66UniformCoverage(t *testing.T) {
	x, share := ma66RankGrid(false, 1024)
	for _, d := range []int32{0, 1, 3, 7, 32} {
		for k := range share {
			share[k] = d
		}
		c := x.rank(0, 1<<20, func(int32) bool { return true }, nil, share)
		for _, a := range c {
			got := a.marginal(make([]uint64, len(a.bits)))
			if got != a.cov {
				t.Fatalf("rounding changed: marginal %d want %d with share %d", got, a.cov, d)
			}
		}
	}
}
func BenchmarkMA66ShareDensity(b *testing.B) {
	for _, n := range []int{0, 1, 2, 8, 9, 128, 4096} {
		g := ma66ShareFixture(n, 730)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			var z []int32
			for b.Loop() {
				z = g.rsShare(0)
			}
			ma66sinkN = len(z)
		})
	}
}
func BenchmarkMA66UniformMarginal(b *testing.B) {
	for _, n := range []int{512, 8192} {
		for _, d := range []int32{1, 3, 64} {
			x, s := ma66RankGrid(true, 1024)
			for k := range s {
				s[k] = d
			}
			cs := x.rank(0, 1<<20, func(int32) bool { return true }, nil, s)
			u := make([]int32, n)
			for i := range u {
				u[i] = d
			}
			for k := range cs {
				cs[k].share = u
				cs[k].bits = make([]uint64, (n+63)/64)
				for j := range cs[k].bits {
					cs[k].bits[j] = bits.RotateLeft64(0x7cff00aa11003419^uint64(j*41279), k*7+j)
				}
			}
			b.Run(fmt.Sprintf("%d/%d", n, d), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma66sinkN = len(rsGreedy(cs, 0, 4, 1))
				}
			})
		}
	}
}
