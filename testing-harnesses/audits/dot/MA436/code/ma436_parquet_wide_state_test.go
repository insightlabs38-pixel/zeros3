package main

import (
	"bytes"
	"io"
	"slices"
	"testing"
)

func TestMA436ParquetWideSparseState(t *testing.T) {
	for _, f := range ma434Cases(t) {
		c := ma434Call(t, f)
		if c.Rep.Kind != repKindParquet {
			continue
		}
		t.Run(f.Name, func(t *testing.T) {
			_, p, e := repSCparquetParse(c)
			if e != nil {
				t.Fatal(e)
			}
			p.Cols = slices.Grow(p.Cols, 1024-len(p.Cols))
			p.Cols = p.Cols[:1024]
			for i := range 52 {
				off := int64(i*8233) % (p.Size + 1)
				n := min(4096, p.Size-off)
				if i == 0 {
					off = 0
					n = p.Size
				}
				var stats repPQRangeStats
				for _, dense := range []bool{true, false} {
					var out bytes.Buffer
					op := *c
					st, e := repPQdecodeRangeMode(&out, p, func(h repPQID) ([]byte, error) { return op.structuredGet(h) }, off, n, repStructuredParquetLimits(), dense)
					if e != nil || !bytes.Equal(out.Bytes(), f.Input[off:off+n]) {
						t.Fatal(i, off, n, dense, e)
					}
					if dense {
						stats = st
					} else if st != stats {
						t.Fatal("component work changed", stats, st)
					}
				}
			}
			t.Logf("MA436 authentic %s frames with 1024-column diagnostic shape: 52 exact paired ranges, unchanged component work", f.Name)
		})
	}
}
func BenchmarkMA436ParquetWideSparseState(b *testing.B) {
	for _, f := range ma434Cases(b) {
		if f.Name != "pa_zstd_v1.parquet" {
			continue
		}
		c := ma434Call(b, f)
		_, p, e := repSCparquetParse(c)
		if e != nil {
			b.Fatal(e)
		}
		p.Cols = slices.Grow(p.Cols, 1024-len(p.Cols))
		p.Cols = p.Cols[:1024]
		for _, l := range []struct {
			name  string
			dense bool
		}{{"dense", true}, {"sparse", false}} {
			for _, where := range []struct {
				name   string
				off, n int64
			}{{"header", 0, 4}, {"range4k", p.Size / 2, 4096}, {"whole", 0, p.Size}} {
				b.Run(where.name+"/"+l.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						op := *c
						if _, e := repPQdecodeRangeMode(io.Discard, p, func(h repPQID) ([]byte, error) { return op.structuredGet(h) }, where.off, where.n, repStructuredParquetLimits(), l.dense); e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
