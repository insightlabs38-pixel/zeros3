package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

type ma131Row struct {
	h            string
	off, n, size int64
}

func ma131Panel(n int, mode string) []ma131Row {
	rng := rand.New(rand.NewPCG(4193, 131))
	out := make([]ma131Row, 0, n)
	for i := range n {
		size := int64(1) + rng.Int64N(1<<52)
		off := rng.Int64N(size)
		width := 1 + rng.Int64N(min(8<<20, size-off))
		if i%101 == 0 {
			size = 1<<63 - 1
			off = size - 16385
			width = 16385
		}
		last := off + width - 1
		h := fmt.Sprintf("bytes %d-%d/%d", off, last, size)
		if mode == "deviations" && i%3 == 0 {
			h = fmt.Sprintf("bytes %d-%d/%d", off, last+1, size)
		}
		if mode == "deviations" && i%3 == 1 {
			h = fmt.Sprintf("bytes  %d-%d/%d", off, last, size)
		}
		out = append(out, ma131Row{h, off, width, size})
	}
	return out
}
func ma131Error(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}
func TestMA131ReplyParity(t *testing.T) {
	for _, mode := range []string{"exact", "deviations"} {
		for _, r := range ma131Panel(16384, mode) {
			got := ma131Error(checkContentRange(r.h, r.off, r.n, r.size))
			want := ma131Error(legacyRange131(r.h, r.off, r.n, r.size))
			if got != want {
				t.Fatal(r, got, want)
			}
		}
	}
}

var ma131Discard error

func BenchmarkMA131Reply(b *testing.B) {
	for _, mode := range []string{"exact", "deviations"} {
		a := ma131Panel(128, mode)
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for i := range b.N {
				r := a[i%len(a)]
				ma131Discard = checkContentRange(r.h, r.off, r.n, r.size)
			}
		})
	}
}
