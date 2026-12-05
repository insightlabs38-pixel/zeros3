package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func ma89Large(t testing.TB, name string) ([]byte, *repPQRecipe, repPQGetter) {
	t.Helper()
	data, e := os.ReadFile(filepath.Join(os.Getenv("MA89_LZ4"), name))
	if e != nil {
		t.Fatal(e)
	}
	raw, _, get, _, e := ma88Native(t, data, repPQOptions{Limits: repPQLimits{Hard: true}})
	if e != nil {
		t.Fatal(e)
	}
	r, e := repPQParseRecipe(raw, repPQLimits{Hard: true})
	if e != nil {
		t.Fatal(e)
	}
	return data, r, get
}
func TestMA89Concurrent(t *testing.T) {
	t.Setenv("ZEROS3_PQ_WORKERS", "4")
	for _, n := range []string{"nyc-lz4-small.parquet", "nyc-lz4-large.parquet"} {
		xs, rec, get := ma89Large(t, n)
		var nHard int
		for _, s := range rec.Segs {
			if s.Comp >= repPQcompHard && (s.Kind == repPQSegData || s.Kind == repPQSegDict) {
				nHard++
			}
		}
		if nHard < 3 {
			t.Fatal("not enough hard jobs", n, nHard)
		}
		report := make([][32]byte, 8)
		var wg sync.WaitGroup
		for i := range report {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				a := int64(i * (len(xs) / 16))
				z := a + int64(len(xs)/4)
				var b bytes.Buffer
				_, e := repPQdecodeRange(&b, rec, get, a, z-a, repPQLimits{Hard: true})
				if e != nil || !bytes.Equal(b.Bytes(), xs[a:z]) {
					t.Errorf("%s client %d %v", n, i, e)
					return
				}
				report[i] = sha256.Sum256(b.Bytes())
			}(i)
		}
		wg.Wait()
		t.Logf("multi %s hard=%d clients=%d hash=%x", n, nHard, len(report), sha256.Sum256(bytes.Join(func() [][]byte {
			v := make([][]byte, 0, len(report))
			for i := range report {
				v = append(v, report[i][:])
			}
			return v
		}(), nil)))
	}
}
func BenchmarkMA89Parallel(b *testing.B) {
	for _, n := range []string{"nyc-lz4-small.parquet", "nyc-lz4-large.parquet"} {
		src, rec, get := ma89Large(b, n)
		for _, parallel := range []int{1, 2} {
			b.Run(fmt.Sprintf("%s/parallelism-%d", n, parallel), func(b *testing.B) {
				b.ReportAllocs()
				b.SetParallelism(parallel)
				b.SetBytes(int64(len(src)))
				b.RunParallel(func(p *testing.PB) {
					for p.Next() {
						if _, e := repPQdecodeRange(io.Discard, rec, get, 0, int64(len(src)), repPQLimits{Hard: true}); e != nil {
							b.Error(e)
							return
						}
					}
				})
			})
		}
	}
}
