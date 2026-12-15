package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA3472IntegerPriceBound(t *testing.T) {
	for n := 0; n < 128; n++ {
		costs := []float64{math.NaN(), math.Inf(1), math.Inf(-1), -1, 0, 0.5}
		for i := 0; i <= n+1; i++ {
			f := float64(i)
			costs = append(costs, f, math.Nextafter(f, math.Inf(1)), math.Nextafter(f, math.Inf(-1)))
		}
		for _, cost := range costs {
			got := ma3472Below(n, cost)
			for z := 1; z <= n+1; z++ {
				if (z < got) != (z < n && !(float64(n-z) < cost)) {
					t.Fatalf("n=%d z=%d cost=%g bound=%d", n, z, cost, got)
				}
			}
		}
	}
	t.Log("MA3472 exact byte acceptance at ties, adjacent floats and nonfinite rates")
}

func TestMA3472NativeFramePrices(t *testing.T) {
	old, base, target := df16History(29, 1<<20)
	b0, b1 := df25Reloc(29, 600<<10)
	rnd := genRandomBytes(29, 600<<10)
	mp := (OptimizePolicy{Profile: "mixed"}).norm()
	rates := [][2]float64{{0, 0}, {mp.WholeWeight, mp.ReadWeight}, {.05, .2}, {.5, 3}, {12, 12}, {1e9, 0}, {math.NaN(), 0}, {math.Inf(1), 0}, {math.Inf(-1), 0}}
	defer ma3472Bound.Store(false)
	for i, c := range []struct {
		bases  [][]byte
		target []byte
	}{{[][]byte{base, old}, target}, {[][]byte{b0}, b1}, {[][]byte{rnd}, genRandomBytes(30, 300<<10)}} {
		pol := (AuthPolicy{}).norm()
		if i == 0 {
			pol = (AuthPolicy{DeltaDict: true, DeltaCoding: true, noResidual: true}).norm()
		}
		srcs := df16Srcs(c.bases)
		in, _, err := xdEncodeOpsPol(srcs, df16Match(t, c.bases, c.target), c.target, sha256.Sum256(c.target), pol.xdOpts())
		mustOK(t, err)
		for _, rate := range rates {
			t.Run(fmt.Sprintf("%d/%g/%g", i, rate[0], rate[1]), func(t *testing.T) {
				ma3472Bound.Store(false)
				want, e := xdLZRCRecode(in, srcs, rate[0], rate[1])
				mustOK(t, e)
				rounds := 3
				if os.Getenv("MA3472_RACE") == "1" {
					rounds = 1
				}
				for r := 0; r < rounds; r++ {
					for _, mode := range []int{r % 2, 1 - r%2} {
						ma3472Bound.Store(mode == 1)
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						now := time.Now()
						out, e := xdLZRCRecode(in, srcs, rate[0], rate[1])
						ns := time.Since(now).Nanoseconds()
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						if !bytes.Equal(out, want) {
							t.Fatal("publication changed bytes")
						}
						if r == 0 {
							got, e := df16EngineDecode(out, df16HeaderBases(t, out, c.bases))
							mustOK(t, e)
							if !bytes.Equal(got, c.target) {
								t.Fatal("round trip")
							}
						}
						t.Logf("MA3472 price family=%d whole=%g sparse=%g r=%d mode=%d before=%d after=%d ns=%d alloc=%d", i, rate[0], rate[1], r, mode, len(in), len(out), ns, b.TotalAlloc-a.TotalAlloc)
					}
				}
			})
		}
	}
	t.Log("MA3472 exact native recoding, published bytes and decoded contents")
}
