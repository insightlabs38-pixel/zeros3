package main

import (
	"bytes"
	"fmt"
	"sync/atomic"
	"testing"
)

func BenchmarkMA70NativeHot(b *testing.B) {
	for _, family := range []string{"exe", "zip-stored"} {
		b.Run(family, func(b *testing.B) {
			x := l43Open(b, family)
			for _, same := range []bool{true, false} {
				b.Run(fmt.Sprintf("same-shard=%t", same), func(b *testing.B) {
					w := newWinCache(4 << 20)
					hot := make([]int64, 0, 4)
					first := w.shard(winKey{x.call.ID, 2})
					for k := int64(2); (k+1)*winSize <= int64(len(x.raw)) && len(hot) < 4; k++ {
						if !same || w.shard(winKey{x.call.ID, k}) == first {
							hot = append(hot, k*winSize+128)
						}
					}
					if len(hot) != 4 {
						b.Fatalf("fixture only has %d spans", len(hot))
					}
					for _, a := range hot {
						for range 3 {
							x.read(b, l43Query{a, 128}, w, 1)
						}
					}
					var worker atomic.Uint64
					b.ReportAllocs()
					b.ResetTimer()
					b.RunParallel(func(p *testing.PB) {
						id := worker.Add(1) - 1
						off := hot[id%uint64(len(hot))]
						c := *x.call
						c.work = nil
						var out bytes.Buffer
						out.Grow(128)
						produce := winRangeReader(w, &c, off, 128)
						for p.Next() {
							out.Reset()
							if err := produce(&out); err != nil || !bytes.Equal(out.Bytes(), x.raw[off:off+128]) {
								panic(fmt.Sprint("exact range failed: ", err))
							}
						}
					})
					b.StopTimer()
					if w.st.misses.Load() != 4 {
						b.Fatalf("short read filled unexpectedly: %d", w.st.misses.Load())
					}
				})
			}
		})
	}
}
