package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func ma89Wide(t testing.TB, n string) ([]byte, *repPQRecipe, repPQGetter) {
	data := ma89Asset(t, n)
	wire, _, get, _, e := ma88Native(t, data, repPQOptions{Limits: repPQLimits{Hard: true}})
	if e != nil {
		t.Fatal(e)
	}
	rec, e := repPQParseRecipe(wire, repPQLimits{Hard: true})
	if e != nil {
		t.Fatal(e)
	}
	if len(rec.Cols) < 256 {
		t.Fatal("expected actual wide recipe", len(rec.Cols))
	}
	return data, rec, get
}
func TestMA89Wide(t *testing.T) {
	for _, n := range []string{"arrow-256w-256rg-1idx-snappy.parquet", "arrow-1024w-256rg-1idx-snappy.parquet"} {
		src, r, g := ma89Wide(t, n)
		h := sha256.New()
		for j := 0; j < 36; j++ {
			o := int64(j) * int64(len(src)) / 36
			z := min(int64(len(src))-o, int64(1+j*j*2))
			var a bytes.Buffer
			st, e := repPQdecodeRange(&a, r, g, o, z, repPQLimits{Hard: true})
			if e != nil || !bytes.Equal(a.Bytes(), src[o:o+z]) {
				t.Fatal(n, j, e)
			}
			fmt.Fprintf(h, "%x %+v;", sha256.Sum256(a.Bytes()), st)
		}
		t.Logf("wide %s cols=%d segments=%d hash=%x", n, len(r.Cols), len(r.Segs), h.Sum(nil))
	}
}
func BenchmarkMA89Wide(b *testing.B) {
	for _, n := range []string{"arrow-256w-256rg-1idx-snappy.parquet", "arrow-1024w-256rg-1idx-snappy.parquet"} {
		src, r, g := ma89Wide(b, n)
		for _, q := range []struct {
			name string
			o, z int64
		}{
			{"data-128", int64(len(src) / 3), 128},
			{"data-4096", int64(len(src) / 3), 4096},
			{"footer-4096", int64(len(src) - 4096), 4096},
		} {
			b.Run(n+"/"+q.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, e := repPQdecodeRange(io.Discard, r, g, q.o, q.z, repPQLimits{Hard: true}); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
