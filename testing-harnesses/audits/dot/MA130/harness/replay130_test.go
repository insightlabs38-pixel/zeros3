package main

import (
	"bytes"
	"fmt"
	"testing"
)

func BenchmarkMA130ReplaySpan(b *testing.B) {
	adapt := remoteAdaptive
	remoteAdaptive = false
	b.Cleanup(func() { remoteAdaptive = adapt })
	const pages = 128
	for _, prefix := range []int{0, 1, 8, 32, 127} {
		b.Run(fmt.Sprintf("published-%d", prefix), func(b *testing.B) {
			page := int(remotePageBytes)
			size := page * pages
			r, m := ma130Fixture(size)
			m.cutoff = page*prefix + 13
			out := make([]byte, size)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				r.invalidate("k", 0, int64(size))
				m.cuts.Store(0)
				if err := r.readAt("k", int64(size), out, 0, true); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			if !bytes.Equal(out, m.data) || r.snapshot().Retries != int64(b.N) {
				b.Fatal("retry assumption or data mismatch")
			}
		})
	}
}
