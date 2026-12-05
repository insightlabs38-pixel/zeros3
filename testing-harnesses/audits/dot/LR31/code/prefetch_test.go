package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"testing"
)

func TestLR31PrefetchWindows(t *testing.T) {
	lab := newAuthLab(t)
	var ps []authPiece
	var starts []int64
	var all []byte
	r := rand.New(rand.NewSource(310032))
	for i := 0; i < 99; i++ {
		p := make([]byte, 24700+(i*13231)%84000)
		r.Read(p)
		sum, e := lab.s.casWrite(p)
		if e != nil || sum != sha256.Sum256(p) {
			t.Fatalf("store CAS %d: %v", i, e)
		}
		starts = append(starts, int64(len(all)))
		ps = append(ps, authPiece{SHA: sum, Len: int64(len(p))})
		all = append(all, p...)
	}
	for _, window := range [][2]int64{
		{0, 1}, {starts[8] - 1, 2}, {starts[8], 4096}, {starts[31] + 20, starts[34] - starts[31]}, {starts[32], 262144},
		{starts[64] - 4096, 8192}, {int64(len(all)) - 19, 90}, {int64(len(all)), 100}, {0, int64(len(all))},
	} {
		off, width := window[0], window[1]
		c := lab.s.newAuthCtx()
		c.prefetch = true
		var mu sync.Mutex
		var hits [][32]byte
		c.trace = func(kind byte, sha [32]byte, _, _ int64) {
			if kind == 'r' {
				mu.Lock()
				hits = append(hits, sha)
				mu.Unlock()
			}
		}
		q := newPieceSeq(c, ps)
		c.prefetchPieces(q, off, width)
		c.pfwg.Wait()
		var want [][32]byte
		var budget int64
		for i, at := range starts {
			if at >= off+width || budget >= authPrefetchBytes {
				break
			}
			if end := at + ps[i].Len; end > off {
				want = append(want, ps[i].SHA)
				budget += min(end, off+width) - max(at, off)
			}
		}
		if off == int64(len(all)) && lr31StockZeroWidthEOF {
			// Baseline schedules the final chunk even though no byte overlaps.
			// Preserve this as its own measured ablation, not an in-range change.
			want = append(want, ps[len(ps)-1].SHA)
		}
		less := func(a [][32]byte) { sort.Slice(a, func(i, j int) bool { return bytes.Compare(a[i][:], a[j][:]) < 0 }) }
		less(hits)
		less(want)
		if fmt.Sprint(hits) != fmt.Sprint(want) {
			t.Fatalf("prefetch off=%d len=%d want %d got %d", off, width, len(want), len(hits))
		}
		c.trace = nil
		if off < int64(len(all)) && width <= 262144 {
			got := make([]byte, width)
			n, _ := q.ReadAt(got, off)
			expected := all[off:min(int64(len(all)), off+width)]
			if n != len(expected) || !bytes.Equal(got[:n], expected) {
				t.Fatalf("post-prefetch read off=%d len=%d", off, width)
			}
		}
		t.Logf("LR31PREFETCH off=%d width=%d scheduled=%d budget=%d", off, width, len(hits), budget)
	}
}
