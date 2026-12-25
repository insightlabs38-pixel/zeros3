package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

func TestBacklogZstd299Chains(t *testing.T) {
	var p zs279Pool
	p.mode = 3
	// Same size repeated, alternating original frame offsets including the
	// native position sentinel; force one generation epoch wrap separately.
	data := bytes.Repeat([]byte("abcdefgh-abcdefgh:01234567890123456789/"), 4096)
	data = data[:128<<10]
	const window = 64 << 10
	var rounds = 0
	for k, start := range []int64{0, 6543, 1<<32 - 50, 1<<32 + 37, 0, 1<<32 - 100, 1<<34 + 23} {
		if k == 5 {
			p.next = 1<<32 - 10
		}
		m := p.acquire(window, int64(len(data)), start)
		native := repZSnewMatchModelSpan(window, int64(len(data)))
		if m == nil || m.epoch == 0 {
			t.Fatal("epoch reservation")
		}
		v := repZSblockView{buf: data, base: start, start: start, end: start + int64(len(data))}
		for q := start + 1; q < v.end-4; q += 97 {
			m.advance(&v, q)
			native.advance(&v, q)
			var a, b []int64
			native.walk(&v, q, func(i int64) bool { a = append(a, i); return false })
			m.walk(&v, q, func(i int64) bool { b = append(b, i); return false })
			if !slices.Equal(a, b) {
				t.Fatal(fmt.Sprint("native chain ", k, q, a, b))
			}
			rounds++
		}
	}
	if p.hits != 6 || p.clears != 1 {
		t.Fatal("epoch accounting", p.hits, p.clears)
	}
	t.Logf("chain equivalence checks=%d wrap-clears=%d reused=%d", rounds, p.clears, p.hits)
}
