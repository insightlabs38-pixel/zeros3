package main

import (
	"bytes"
	"fmt"
	"testing"
)

func BenchmarkLR43Oversized(b *testing.B) {
	for _, kind := range []string{"zip-stored", "exe"} {
		b.Run(kind, func(b *testing.B) {
			x := l43Open(b, kind)
			for _, n := range []int64{128, 8192} {
				b.Run(fmt.Sprint(n), func(b *testing.B) {
					w := newWinCache(256 << 10)
					off := 2*winSize + 128
					var buf bytes.Buffer
					buf.Grow(int(n))
					x.meter.Reset()
					b.ReportAllocs()
					for b.Loop() {
						x.call.work = nil
						buf.Reset()
						if e := winRangeReader(w, x.call, off, n)(&buf); e != nil || !bytes.Equal(buf.Bytes(), x.raw[off:off+n]) {
							b.Fatalf("native proof failed: %v", e)
						}
					}
					b.ReportMetric(float64(x.meter.n.Load())/float64(b.N), "bodyB/op")
					b.ReportMetric(float64(x.meter.c.Load())/float64(b.N), "readAt/op")
					b.ReportMetric(float64(w.st.decoded.Load())/float64(b.N), "windowB/op")
				})
			}
		})
	}
}
