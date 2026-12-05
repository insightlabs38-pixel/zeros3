package main

import (
	"crypto/sha256"
	"runtime/debug"
	"testing"
)

var ma43Sink []xdOp

func BenchmarkMA43DemoteKernel(b *testing.B) {
	for _, name := range []string{"diagonal", "detours", "lua", "engine"} {
		x := ma43Fixture(b, name)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma43Sink = xdDemote(x.ops, x.t, 0)
			}
		})
	}
}

// With one P and no GC during fixed small samples, pooled compression setup
// cannot dominate allocation comparisons. Disabling GC is a lab control only.
func BenchmarkMA43WarmEnvelope(b *testing.B) {
	for _, name := range []string{"diagonal", "lua", "engine"} {
		q := ma43Fixture(b, name)
		sum := sha256.Sum256(q.t)
		for _, mode := range []string{"off", "dict", "window"} {
			o := ma43Options(mode)
			b.Run(name+"/"+mode, func(b *testing.B) {
				old := debug.SetGCPercent(-1)
				defer debug.SetGCPercent(old)
				if _, _, err := xdEncodeOpsPol(q.s, q.ops, q.t, sum, o); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				for b.Loop() {
					if _, _, e := xdEncodeOpsPol(q.s, q.ops, q.t, sum, o); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
