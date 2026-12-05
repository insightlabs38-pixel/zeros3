package main

import (
	"math/rand"
	"testing"
)

// Separate CPU-cache pressure lane. One independently sampled piece sequence
// per object. The caller's original arrays and every auxiliary index are
// resident, with no rebuild, I/O, or explicit cache flush in the timed loop.
func BenchmarkLR31Pressure(b *testing.B) {
	source := lrCDC(b, "nginx.tar")
	const nobj, n = 160, 16384
	r := rand.New(rand.NewSource(311006))
	data := make([][]authPiece, nobj)
	for i := range data {
		p := make([]authPiece, n)
		for j := range p {
			p[j] = source[r.Intn(len(source))]
		}
		data[i] = p
	}
	type query struct {
		x     int64
		index int
	}
	for _, mode := range []string{"stock64", "flat32", "sample8", "relative", "model"} {
		b.Run(mode, func(b *testing.B) {
			a := make([]lrOffsets, nobj)
			for i, p := range data {
				a[i] = lrBuild(p, mode)
			}
			rr := rand.New(rand.NewSource(311007))
			asks := make([]query, 65536)
			for i := range asks {
				j := rr.Intn(len(a))
				asks[i] = query{rr.Int63n(a[j].size), j}
			}
			b.ReportAllocs()
			var v int64
			i := 0
			for b.Loop() {
				q := asks[i&65535]
				j, at := a[q.index].find(q.x)
				v += int64(j) + at
				i++
			}
			lrOffsetSink = v
		})
	}
}
