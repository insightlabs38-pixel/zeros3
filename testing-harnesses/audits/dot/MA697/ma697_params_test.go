package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"
)

// This reference matches the pinned source's exact formatting including NUL delimiters.
func ma697StockParams(exe [32]byte, build string, js, sw []byte, trusted bool) (out [256][32]byte) {
	for k := range out {
		ident := fmt.Sprintf("exe %x", exe)
		if sum := rgProducerSums[byte(k)]; sum != "" && trusted {
			ident = "producer " + sum
		}
		h := sha256.New()
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00%s\x00", rgPlanCacheVersion, ident, build, js, sw)
		copy(out[k][:], h.Sum(nil))
	}
	return out
}
func TestMA697PlanParamsByteExact(t *testing.T) {
	rng := rand.New(rand.NewPCG(697, 1))
	get := func(n int) []byte {
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(rng.Uint64())
		}
		return p
	}
	for i := 0; i < 128; i++ {
		exe := [32]byte(get(32))
		build := string(get(i % 27))
		js := get((i * i) % 337)
		sw := get(i % 39)
		for _, trusted := range []bool{false, true} {
			a := ma697StockParams(exe, build, js, sw, trusted)
			b := rgPlanParamSet(exe, build, js, sw, trusted)
			if a != b {
				for k := range a {
					if a[k] != b[k] {
						t.Fatalf("stored key params changed case=%d trusted=%v kind=%02x", i, trusted, k)
					}
				}
			}
		}
	}
}

var ma697Sink [256][32]byte

func BenchmarkMA697Params(b *testing.B) {
	exe := sha256.Sum256([]byte("test binary"))
	js := bytes.Repeat([]byte("policy{...}"), 28)
	sw := []byte("56 config bits")
	for _, trusted := range []bool{false, true} {
		for _, e := range []struct {
			name string
			fn   func([32]byte, string, []byte, []byte, bool) [256][32]byte
		}{
			{"old", ma697StockParams}, {"one", rgPlanParamSet},
		} {
			b.Run(fmt.Sprintf("%t/%s", trusted, e.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma697Sink = e.fn(exe, "go1.27.0 linux/amd64", js, sw, trusted)
				}
			})
		}
	}
}
