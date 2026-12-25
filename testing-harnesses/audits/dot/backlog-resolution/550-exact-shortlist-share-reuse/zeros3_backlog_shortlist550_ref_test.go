package main

import (
	"sync"
	"testing"
	"time"
)

type short550Stats struct {
	calls, candidates, reused, values, bytes int64
	stock, repeat                            time.Duration
	maxCandidates, maxValues                 int
}

var short550Mu sync.Mutex
var short550 short550Stats

func (g *rgGraph) shortlistKey550Reuse(v int32, cands []rsCand) ([32]byte, int, int, int) {
	nd := g.nodes[v]
	w := rgPW{b: rgSizeKey(nd.sha, nd.size)}
	var previous []int32
	var lo, hi int
	reused, values := 0, 0
	for _, c := range cands {
		un := g.nodes[c.u]
		w.sha(un.sha)
		w.i(un.size)
		w.i(c.cov)
		w.i(c.w)
		w.u(uint64(c.lvl))
		w.u(uint64(len(c.bits)))
		for _, x := range c.bits {
			w.u(x)
		}
		if len(c.share) > 0 && len(c.share) == len(previous) && &c.share[0] == &previous[0] {
			w.b = append(w.b, w.b[lo:hi]...)
			reused++
		} else {
			lo = len(w.b)
			w.u(uint64(len(c.share)))
			for _, x := range c.share {
				w.i(int64(x))
			}
			hi = len(w.b)
			previous = c.share
			values += len(c.share)
		}
	}
	return g.pc.key('D', w.b), reused, values, len(w.b)
}

func backlogShortlist550(g *rgGraph, v int32, cands []rsCand) [32]byte {
	short550Mu.Lock()
	flip := short550.calls%2 != 0
	short550Mu.Unlock()
	var stock, trial [32]byte
	var old, new time.Duration
	var reuse, vals, n int
	if flip {
		t := time.Now()
		trial, reuse, vals, n = g.shortlistKey550Reuse(v, cands)
		new = time.Since(t)
		t = time.Now()
		stock = g.shortlistKey550Stock(v, cands)
		old = time.Since(t)
	} else {
		t := time.Now()
		stock = g.shortlistKey550Stock(v, cands)
		old = time.Since(t)
		t = time.Now()
		trial, reuse, vals, n = g.shortlistKey550Reuse(v, cands)
		new = time.Since(t)
	}
	if stock != trial {
		panic("exact cache key reference mismatch")
	}
	short550Mu.Lock()
	short550.calls++
	short550.candidates += int64(len(cands))
	short550.values += int64(vals)
	short550.reused += int64(reuse)
	short550.bytes += int64(n)
	short550.stock += old
	short550.repeat += new
	short550.maxCandidates = max(short550.maxCandidates, len(cands))
	short550.maxValues = max(short550.maxValues, vals)
	short550Mu.Unlock()
	return stock
}
func short550Report(t *testing.T, rep int) {
	short550Mu.Lock()
	s := short550
	short550 = short550Stats{}
	short550Mu.Unlock()
	t.Logf("rep=%d calls=%d candidates=%d reused=%d distinct_values=%d hashed_bytes=%d max_candidates=%d max_values=%d stock_ns=%d reuse_ns=%d", rep, s.calls, s.candidates, s.reused, s.values, s.bytes, s.maxCandidates, s.maxValues, s.stock.Nanoseconds(), s.repeat.Nanoseconds())
}
