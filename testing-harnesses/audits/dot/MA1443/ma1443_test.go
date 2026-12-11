package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA1443ExactContextSample(t *testing.T) {
	var rejected, admitted int
	for _, mixed := range []bool{false, true} {
		source := ma1443Corpus(t, mixed)
		for _, style := range []string{"small", "mostly-large", "large", "compressible", "read-fallback"} {
			t.Run(fmt.Sprintf("%t/%s", mixed, style), func(t *testing.T) {
				var batch []compactCandidate
				data := make(map[[32]byte][]byte)
				input := source
				if style == "compressible" {
					others := df47SmallObjects(1800)
					input = make([][]byte, len(others))
					for i := range input {
						input[i] = others[fmt.Sprintf("o%03d", i)]
					}
				}
				for i, b := range input {
					switch style {
					case "small", "read-fallback":
						if len(b) > 4096 {
							continue
						}
					case "mostly-large":
						if len(b) <= 4096 && i%64 != 0 {
							continue
						}
					case "large":
						if len(b) <= 4096 {
							continue
						}
					case "compressible":
						if len(b) < 1 || len(b) > 4096 {
							t.Fatal("positive control does not fit prepared limit")
						}
					}
					h := sha256.Sum256(b)
					if _, ok := data[h]; ok {
						continue
					}
					batch = append(batch, compactCandidate{sum: h, size: int64(len(b))})
					data[h] = b
				}
				if len(batch) < 64 {
					t.Fatal("insufficient source cohort")
				}
				for _, n := range []int{63, min(258, len(batch)), len(batch)} {
					pkg := batch[:n]
					a, b := newPackCompressor(), newPackCompressor()
					record := func(log *[][32]byte) func([32]byte) ([]byte, error) {
						return func(k [32]byte) ([]byte, error) {
							if log != nil {
								*log = append(*log, k)
							}
							if style == "read-fallback" && k[0]%12 == 0 {
								return nil, errors.New("fixture skipped record")
							}
							return data[k], nil
						}
					}
					var left, right [][32]byte
					x := ma1443StockContext(pkg, record(&left), a)
					y := ma1443IndexContext(pkg, record(&right), b)
					if !slices.Equal(left, right) || (x == nil) != (y == nil) || a.blk != nil || b.blk != nil {
						t.Fatal("different reader sequence or context decision")
					}
					if x != nil && (x.sha != y.sha || x.copySHA != y.copySHA || !bytes.Equal(x.data, y.data)) {
						t.Fatal("different context bytes")
					}
					if x != nil {
						admitted++
					} else {
						rejected++
					}
					t.Logf("MA1443 exact mixed=%t lane=%s n=%d reads=%d took=%t", mixed, style, n, len(left), x != nil)
					if n != len(batch) || testing.Short() {
						continue
					}
					for p := 0; p < 5; p++ {
						for j := 0; j < 2; j++ {
							arm := (j + p) % 2
							f, c := ma1443StockContext, a
							if arm == 1 {
								f, c = ma1443IndexContext, b
							}
							read := record(nil)
							var pre, post runtime.MemStats
							runtime.ReadMemStats(&pre)
							start := time.Now()
							const reps = 4
							for range reps {
								f(pkg, read, c)
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&post)
							t.Logf("MA1443 timed mixed=%t lane=%s pair=%d arm=%d ns=%d bytes=%d allocs=%d", mixed, style, p, arm, elapsed.Nanoseconds()/reps, (post.TotalAlloc-pre.TotalAlloc)/reps, (post.Mallocs-pre.Mallocs)/reps)
						}
					}
				}
			})
		}
	}
	if admitted == 0 || rejected == 0 {
		t.Fatal("need positive and negative context choices", admitted, rejected)
	}
}
