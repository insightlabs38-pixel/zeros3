package main

import (
	"context"
	"sync"
)

type result762 struct {
	b []byte
	e error
}
type request762 struct {
	id     [32]byte
	ctx    context.Context
	result chan result762
}

// Test-only cooperative source queue. No intentional wait to fill a batch.
// One dispatcher owns scalar or batch decode; cancellation does not cancel
// other consumers, and batch-level errors fall back to native per-record checks.
type batcher762 struct {
	src                       *healSource
	mu                        sync.Mutex
	queue                     []*request762
	active                    bool
	wg                        sync.WaitGroup
	batches, grouped, largest int
}

func (q *batcher762) read(ctx context.Context, id [32]byte) ([]byte, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	r := &request762{id: id, ctx: ctx, result: make(chan result762, 1)}
	q.mu.Lock()
	q.queue = append(q.queue, r)
	if !q.active {
		q.active = true
		q.wg.Add(1)
		go q.drain()
	}
	q.mu.Unlock()
	select {
	case x := <-r.result:
		return x.b, x.e
	case <-ctx.Done():
		return nil, ctx.Err()
	}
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
		n := min(len(q.queue), 16)
		var buf [16]*request762
		copy(buf[:], q.queue[:n])
		clear(q.queue[:n])
		q.queue = q.queue[n:]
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
