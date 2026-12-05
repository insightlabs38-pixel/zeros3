package main

import (
	"fmt"
	"io"
	"testing"
)

// A separate natural prefix workload, retaining the two middle/late controls.
func BenchmarkLR29FirstBlocks(b *testing.B) {
	for _, family := range []string{"lua", "nginx", "zstd-src-fragment"} {
		f := lr29Prepare(b, family, "model")
		for _, i := range []int{1, 2, 4} {
			sg := f.sk.segs[i]
			n := min(int64(4096), int64(len(f.raw))-sg.off)
			b.Run(fmt.Sprintf("%s/%d", family, i), func(b *testing.B) {
				var tr repCodecTrace
				b.ReportAllocs()
				for b.Loop() {
					var e error
					tr, e = f.run(io.Discard, sg.off, n)
					if e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(tr.PlainBytes), "plain-B/op")
				b.ReportMetric(float64(tr.UnitBytes), "unit-B/op")
				b.ReportMetric(float64(tr.OutBytes), "rebuilt-B/op")
			})
		}
	}
}
