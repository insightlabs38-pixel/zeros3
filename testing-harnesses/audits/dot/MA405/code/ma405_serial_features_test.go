package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestMA405FeatureExact(t *testing.T) {
	p := rsDefaultParams()
	for _, n := range []int{0, 15, 16, 31, 32, 97, 4096, 64 << 10, 4 << 20, 4<<20 + 16, 4<<20 + 31, 4<<20 + 32, 9 << 20} {
		q := make([]byte, n)
		r := rand.New(rand.NewPCG(405, 405))
		for i := range q {
			q[i] = byte(r.Uint32())
		}
		for _, raw := range [][]byte{q, bytes.Repeat([]byte{0}, n)} {
			for _, k := range []int{1, 16, 48} {
				a, b := ma405AuthOriginal(raw, k), authFeatures(raw, k)
				if !slices.Equal(a, b) {
					t.Fatal("bottom-k differs", n, k)
				}
			}
			a, al := p.ma405RegionOriginal(raw)
			b, bl := p.features(raw)
			if !slices.Equal(a, b) || al != bl {
				t.Fatal("region differs", n, al, bl)
			}
		}
	}
}

var ma405Sk []uint64
var ma405Fe []rsFeat

func BenchmarkMA405SmallFeatures(b *testing.B) {
	p := rsDefaultParams()
	for _, n := range []int{256, 4096, 64 << 10, 1 << 20, 5 << 20} {
		q := b5Text(405, n)
		for _, lane := range []struct {
			name string
			a    func([]byte, int) []uint64
			f    func([]byte) ([]rsFeat, uint8)
		}{
			{"old", ma405AuthOriginal, p.ma405RegionOriginal}, {"serial", authFeatures, p.features},
		} {
			b.Run(fmt.Sprintf("size%d/%s", n, lane.name), func(b *testing.B) {
				b.SetBytes(int64(len(q)))
				b.ReportAllocs()
				for b.Loop() {
					ma405Sk = lane.a(q, 16)
					ma405Fe, _ = lane.f(q)
				}
			})
		}
	}
}
