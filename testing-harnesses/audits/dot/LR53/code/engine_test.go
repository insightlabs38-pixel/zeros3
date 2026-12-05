package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkLR53Engine(b *testing.B) {
	for _, name := range []string{"go-delta-none.parquet", "sqlite-delta-snappy.parquet", "archive-delta-none.parquet"} {
		src, e := os.ReadFile(filepath.Join(os.Getenv("LR53_ASSETS"), name))
		if e != nil {
			b.Fatal(e)
		}
		raw, _, g, _, e := ma88Native(b, src, repPQOptions{Limits: repPQLimits{Hard: true}})
		if e != nil {
			b.Fatal(e)
		}
		parsed, e := repPQParseRecipe(raw, repPQLimits{Hard: true})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(name+"/encode", func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				if _, _, _, _, e := ma88Native(b, src, repPQOptions{Limits: repPQLimits{Hard: true}}); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(name+"/whole", func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				if e := repPQDecode(io.Discard, raw, g, repPQLimits{Hard: true}); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(name+"/4KiB", func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				if _, e := repPQdecodeRange(io.Discard, parsed, g, int64(len(src)/2), 4096, repPQLimits{Hard: true}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
