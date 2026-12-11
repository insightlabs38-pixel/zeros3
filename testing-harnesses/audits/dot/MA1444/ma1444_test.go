package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestMA1444PackedCoverExact(t *testing.T) {
	// Hold constant the selected records, their order, and training budget.
	var panels []struct {
		name    string
		records [][]byte
		budget  int
	}
	for _, mixed := range []bool{false, true} {
		src := ma1444Corpus(t, mixed)
		for _, sz := range []int{256, 1024} {
			recs := make([][]byte, sz)
			for i := range recs {
				r := src[i*len(src)/sz]
				recs[i] = r[:min(len(r), 4096)]
			}
			b := 16 << 10
			if sz == 1024 {
				b = 96 << 10
			}
			panels = append(panels, struct {
				name    string
				records [][]byte
				budget  int
			}{fmt.Sprintf("release-%t-%d", mixed, sz), recs, b})
		}
	}
	panels = append(panels,
		struct {
			name    string
			records [][]byte
			budget  int
		}{"max-distinct-count", func() [][]byte {
			rows := make([][]byte, 1<<16)
			for i := range rows {
				rows[i] = []byte("constant")
			}
			return rows
		}(), 16 << 10},
		struct {
			name    string
			records [][]byte
			budget  int
		}{"cross-record", [][]byte{bytes.Repeat([]byte("a"), 777), bytes.Repeat([]byte("b"), 257), bytes.Repeat([]byte("ab"), 2500)}, 1900},
		struct {
			name    string
			records [][]byte
			budget  int
		}{"empty", nil, 16 << 10},
	)
	for _, g := range panels {
		want, got := coverPackDict(g.records, g.budget), ma1444PackedCover(g.records, g.budget)
		if !bytes.Equal(got, want) || (want == nil) != (got == nil) {
			t.Fatalf("%s selected different dictionary len %d vs %d", g.name, len(want), len(got))
		}
		t.Logf("MA1444 exact panel=%s rows=%d budget=%d size=%d", g.name, len(g.records), g.budget, len(got))
		if testing.Short() || g.name == "empty" || g.name == "cross-record" || g.name == "max-distinct-count" {
			continue
		}
		for p := 0; p < 7; p++ {
			for j := 0; j < 2; j++ {
				arm := (p + j) % 2
				f := coverPackDict
				if arm == 1 {
					f = ma1444PackedCover
				}
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				for range 2 {
					if !bytes.Equal(f(g.records, g.budget), want) {
						t.Fatal("non-repeatable dictionary")
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				t.Logf("MA1444 timed panel=%s pair=%d arm=%d ns=%d bytes=%d allocs=%d", g.name, p, arm, elapsed.Nanoseconds()/2, (post.TotalAlloc-pre.TotalAlloc)/2, (post.Mallocs-pre.Mallocs)/2)
			}
		}
	}
}
