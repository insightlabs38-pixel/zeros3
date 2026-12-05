package main

import (
	"bytes"
	"io"
	"testing"
)

func BenchmarkLR30SelectionParse(b *testing.B) {
	for _, name := range []string{"lua", "nginx", "zstd-src-fragment"} {
		raw := lr29Load(b, name+".tar.zst")
		for _, choice := range []struct {
			tag string
			f   func(int, int) bool
		}{
			{"stock", nil}, {"select1in7", func(fi, bi int) bool { return (fi+bi)%7 == 0 }},
		} {
			b.Run(name+"/"+choice.tag, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(raw)))
				var size int
				for b.Loop() {
					result, err := repZSParse(bytes.NewReader(raw), io.Discard, io.Discard, repZSOptions{chooseExplicit: choice.f})
					if err != nil {
						b.Fatal(err)
					}
					size = result.Stats.UnitBytes
				}
				b.ReportMetric(float64(size), "unit-B")
			})
		}
	}
}
