package main

import (
	"context"
	"sync"
	"sync/atomic"
)

type result762 struct {
	b []byte
	e error
}
type request762 struct {
	id     [32]byte
	ctx    context.Context
	result chan result762
	cost   int64
}
type batcher762 struct {
	src                       *healSource
	mu                        sync.Mutex
	queue                     []*request762
	active                    bool
	pending                   int64
	wg                        sync.WaitGroup
	batches, grouped, largest int
	direct, fallback          atomic.Int64
}

const queue767Bytes = 16 << 20
const batch767Bytes = 8 << 20
const queue767Count = 32

func (q *batcher762) read(ctx context.Context, id [32]byte) ([]byte, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	// The first request uses the native scalar path in its own goroutine. No
	// allocation or scheduling of a dispatcher for an isolated read.
	q.mu.Lock()
	if !q.active {
		q.active = true
		q.mu.Unlock()
		q.direct.Add(1)
		b, e := q.src.record(id)
		q.mu.Lock()
		if len(q.queue) == 0 {
			q.active = false
			q.mu.Unlock()
			return b, e
		}
		q.wg.Add(1)
		go q.drain()
		q.mu.Unlock()
		return b, e
	}
	ent, ok := q.src.entries[id]
	cost := int64(ent.stored) + ent.recHdr() + int64(ent.logical)
	if !ok || cost > batch767Bytes || len(q.queue) >= queue767Count || cost > queue767Bytes-q.pending {
		q.mu.Unlock()
		q.fallback.Add(1)
		return q.src.record(id)
	}
	r := &request762{id: id, ctx: ctx, result: make(chan result762, 1), cost: cost}
	q.queue = append(q.queue, r)
	q.pending += cost
	q.mu.Unlock()
	// Preserve source lifetime: an admitted request remains until its bounded
	// decode or cancellation-before-dequeue completes; no early release while
	// the dispatcher can still read on its behalf.
	x := <-r.result
	return x.b, x.e
}
func (q *batcher762) drain() {
	defer q.wg.Done()
	for {
		q.mu.Lock()
		if len(q.queue) == 0 {
			q.active = false
			q.mu.Unlock()
			return
		}
		n := 0
		var bytes int64
		for n < len(q.queue) && n < 16 && q.queue[n].cost <= batch767Bytes-bytes {
			bytes += q.queue[n].cost
			n++
		}
		// Oversize requests never enter the queue.
		if n == 0 {
			q.mu.Unlock()
			panic("invalid admitted request")
		}
		var buf [16]*request762
		copy(buf[:], q.queue[:n])
		clear(q.queue[:n])
		q.queue = q.queue[n:]
		q.pending -= bytes
		if len(q.queue) == 0 {
			q.queue = nil
		}
		q.mu.Unlock()
		var rs []*request762
		var ids [][32]byte
		for _, r := range buf[:n] {
			if e := r.ctx.Err(); e != nil {
				r.result <- result762{e: e}
				continue
			}
			rs = append(rs, r)
			ids = append(ids, r.id)
		}
		if len(rs) == 0 {
			continue
		}
		q.batches++
		q.largest = max(q.largest, len(rs))
		if len(rs) > 1 {
			out, e := recordCached764(q.src, ids)
			if e == nil {
				q.grouped += len(rs)
				for j, r := range rs {
					r.result <- result762{b: out[j]}
				}
				continue
			}
		}
		for _, r := range rs {
			if e := r.ctx.Err(); e != nil {
				r.result <- result762{e: e}
				continue
			}
			b, e := q.src.record(r.id)
			r.result <- result762{b, e}
		}
	}
}
