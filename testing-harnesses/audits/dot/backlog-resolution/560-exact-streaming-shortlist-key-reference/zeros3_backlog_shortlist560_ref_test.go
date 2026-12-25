package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"runtime"
	"sync"
	"testing"
	"time"
)

func short560ULen(v uint64) int        { return (bits.Len64(v|1) + 6) / 7 }
func short560ILen(v int64) int         { return short560ULen(uint64(v)<<1 ^ uint64(v>>63)) }
func short560Shared(a, b []int32) bool { return len(a) > 0 && len(a) == len(b) && &a[0] == &b[0] }
func (g *rgGraph) shortlistKey560Stream(v int32, cands []rsCand) ([32]byte, int) {
	total := 40
	lastShareLen := 0
	var prev []int32
	// Length of the exact existing serialized input is required before hashing.
	for _, c := range cands {
		un := g.nodes[c.u]
		total += 32 + short560ILen(un.size) + short560ILen(c.cov) + short560ILen(c.w) + short560ULen(uint64(c.lvl)) + short560ULen(uint64(len(c.bits)))
		for _, x := range c.bits {
			total += short560ULen(x)
		}
		if !short560Shared(prev, c.share) {
			lastShareLen = short560ULen(uint64(len(c.share)))
			for _, x := range c.share {
				lastShareLen += short560ILen(int64(x))
			}
			prev = c.share
		}
		total += lastShareLen
	}
	h := sha256.New()
	h.Write(g.pc.params['D'][:])
	h.Write([]byte{'D'})
	var small [binary.MaxVarintLen64]byte
	h.Write(small[:binary.PutUvarint(small[:], uint64(total))])
	nd := g.nodes[v]
	var first [40]byte
	copy(first[:32], nd.sha[:])
	binary.LittleEndian.PutUint64(first[32:], uint64(nd.size))
	h.Write(first[:])
	var header [512]byte
	var share [512]byte
	w, sw := rgPW{b: header[:0]}, rgPW{b: share[:0]}
	prev = nil
	for _, c := range cands {
		w.b = w.b[:0]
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
		h.Write(w.b)
		if !short560Shared(prev, c.share) {
			sw.b = sw.b[:0]
			sw.u(uint64(len(c.share)))
			for _, x := range c.share {
				sw.i(int64(x))
			}
			prev = c.share
		}
		h.Write(sw.b)
	}
	var k [32]byte
	copy(k[:], h.Sum(nil))
	return k, total
}

type short560Stats struct {
	calls, candidates, bytes, stockAlloc, streamAlloc, stockMalloc, streamMalloc int64
	stock, stream                                                                time.Duration
}

var short560Mu sync.Mutex
var short560 short560Stats

func backlogShortlist560(g *rgGraph, v int32, cands []rsCand) [32]byte {
	short560Mu.Lock()
	flip := short560.calls%2 != 0
	short560Mu.Unlock()
	var stock, trial [32]byte
	var n int
	var old, new time.Duration
	var so, st, mo, mt uint64
	runStock := func() {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at := time.Now()
		stock = g.shortlistKey560Stock(v, cands)
		old = time.Since(at)
		runtime.ReadMemStats(&b)
		so = b.TotalAlloc - a.TotalAlloc
		mo = b.Mallocs - a.Mallocs
	}
	runStream := func() {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at := time.Now()
		trial, n = g.shortlistKey560Stream(v, cands)
		new = time.Since(at)
		runtime.ReadMemStats(&b)
		st = b.TotalAlloc - a.TotalAlloc
		mt = b.Mallocs - a.Mallocs
	}
	if flip {
		runStream()
		runStock()
	} else {
		runStock()
		runStream()
	}
	if stock != trial {
		panic("exact existing shortlist key mismatch")
	}
	short560Mu.Lock()
	short560.calls++
	short560.candidates += int64(len(cands))
	short560.bytes += int64(n)
	short560.stock += old
	short560.stream += new
	short560.stockAlloc += int64(so)
	short560.streamAlloc += int64(st)
	short560.stockMalloc += int64(mo)
	short560.streamMalloc += int64(mt)
	short560Mu.Unlock()
	return stock
}
func short560Report(t *testing.T, rep int) {
	short560Mu.Lock()
	s := short560
	short560 = short560Stats{}
	short560Mu.Unlock()
	t.Logf("rep=%d calls=%d candidates=%d exact_hashed_bytes=%d stock_ns=%d stream_ns=%d stock_alloc=%d stream_alloc=%d stock_malloc=%d stream_malloc=%d", rep, s.calls, s.candidates, s.bytes, s.stock.Nanoseconds(), s.stream.Nanoseconds(), s.stockAlloc, s.streamAlloc, s.stockMalloc, s.streamMalloc)
}
