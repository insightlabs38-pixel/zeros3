package main

import (
	"context"
	"fmt"
	"hash/maphash"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type registry interface {
	get(context.Context, string) (func(), error)
	count() int
}
type oldReg struct {
	mu   sync.Mutex
	m    map[string]chan struct{}
	fast bool
}

func (r *oldReg) get(ctx context.Context, id string) (func(), error) {
	r.mu.Lock()
	if r.m == nil {
		r.m = map[string]chan struct{}{}
	}
	c := r.m[id]
	if c == nil {
		c = make(chan struct{}, 1)
		r.m[id] = c
	}
	r.mu.Unlock()
	if r.fast && ctx.Done() == nil {
		c <- struct{}{}
		return func() { <-c }, nil
	}
	select {
	case c <- struct{}{}:
		return func() { <-c }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func (r *oldReg) count() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.m) }

type slot struct {
	id   string
	ch   chan struct{}
	refs atomic.Int64
	sh   *shard
}
type shard struct {
	mu        sync.Mutex
	m         map[string]*slot
	size      atomic.Int64
	peak, cap int
}
type shReg struct {
	ss   []shard
	seed maphash.Seed
}

func newSh(n int) *shReg {
	r := &shReg{ss: make([]shard, n), seed: maphash.MakeSeed()}
	for i := range r.ss {
		r.ss[i].cap = 1024 / n
	}
	return r
}
func (sh *shard) trim() {
	n := len(sh.m)
	if sh.peak > 2*sh.cap && n < sh.peak/4 {
		q := make(map[string]*slot, n)
		for id, s := range sh.m {
			q[id] = s
		}
		sh.m = q
		sh.peak = n
	}
	sh.size.Store(int64(n))
}
func (sh *shard) drop(m *slot) {
	if m.refs.Add(-1) != 0 || sh.size.Load() <= int64(sh.cap) {
		return
	}
	sh.mu.Lock()
	if len(sh.m) > sh.cap && m.refs.Load() == 0 && sh.m[m.id] == m {
		delete(sh.m, m.id)
		sh.trim()
	}
	sh.mu.Unlock()
}
func (m *slot) release() { <-m.ch; m.sh.drop(m) }
func (r *shReg) get(ctx context.Context, id string) (func(), error) {
	done := ctx.Done()
	if done != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	sh := &r.ss[maphash.String(r.seed, id)&uint64(len(r.ss)-1)]
	sh.mu.Lock()
	if sh.m == nil {
		sh.m = map[string]*slot{}
	}
	m := sh.m[id]
	if m == nil {
		if len(sh.m) >= sh.cap {
			n := 0
			for k, v := range sh.m {
				if v.refs.Load() == 0 {
					delete(sh.m, k)
					break
				}
				n++
				if n == 64 {
					break
				}
			}
		}
		m = &slot{id: id, ch: make(chan struct{}, 1), sh: sh}
		sh.m[id] = m
		sh.peak = max(sh.peak, len(sh.m))
		sh.size.Store(int64(len(sh.m)))
	}
	m.refs.Add(1)
	sh.mu.Unlock()
	if done == nil {
		m.ch <- struct{}{}
		return m.release, nil
	}
	select {
	case m.ch <- struct{}{}:
		if e := ctx.Err(); e != nil {
			m.release()
			return nil, e
		}
		return m.release, nil
	case <-done:
		sh.drop(m)
		return nil, ctx.Err()
	}
}
func (r *shReg) count() int {
	n := 0
	for i := range r.ss {
		n += int(r.ss[i].size.Load())
	}
	return n
}

var forms = []struct {
	name string
	make func() registry
}{{"old", func() registry { return &oldReg{} }}, {"old-fast", func() registry { return &oldReg{fast: true} }}, {"shard16", func() registry { return newSh(16) }}, {"shard64", func() registry { return newSh(64) }}}

func TestShardedIdentity5174(t *testing.T) {
	for _, f := range forms {
		t.Run(f.name, func(t *testing.T) {
			r := f.make()
			ctx := context.Background()
			for i := 0; i < 20000; i++ {
				u, e := r.get(ctx, fmt.Sprintf("churn-%d", i))
				if e != nil {
					t.Fatal(e)
				}
				u()
			}
			if f.name[:3] != "old" && r.count() > 1024 {
				t.Fatal("idle budget", r.count())
			}
			held := make([]func(), 8192)
			for i := range held {
				u, e := r.get(ctx, fmt.Sprintf("live-%d", i))
				if e != nil {
					t.Fatal(e)
				}
				held[i] = u
			}
			if r.count() < 8192 {
				t.Fatal("active identity count", r.count())
			}
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Go(func() {
					for j := i; j < len(held); j += 8 {
						held[j]()
					}
				})
			}
			wg.Wait()
			if f.name[:3] != "old" && r.count() > 1024 {
				t.Fatal("burst idle budget", r.count())
			}
			var active [257]atomic.Int64
			for i := 0; i < 8; i++ {
				wg.Go(func() {
					for j := 0; j < 10000; j++ {
						k := (i*23 + j*31) % 257
						u, e := r.get(ctx, fmt.Sprintf("hot-%d", k))
						if e != nil {
							t.Error(e)
							return
						}
						if active[k].Add(1) != 1 {
							t.Error("overlapping holder", k)
						}
						if active[k].Add(-1) != 0 {
							t.Error("active count", k)
						}
						u()
					}
				})
			}
			wg.Wait()
			u, e := r.get(ctx, "blocked")
			if e != nil {
				t.Fatal(e)
			}
			cancelCtx, cancel := context.WithCancel(ctx)
			cancel()
			v, e := r.get(cancelCtx, "blocked")
			if e == nil || v != nil {
				t.Fatal("canceled wait accepted")
			}
			u()
			u, e = r.get(ctx, "blocked")
			if e != nil {
				t.Fatal(e)
			}
			u()
			if f.name[:3] != "old" && r.count() > 1024 {
				t.Fatal("final idle budget", r.count())
			}
			t.Logf("registry=%s idle=%d exact", f.name, r.count())
		})
	}
}
func proc5174() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}
func TestShardedMicro5174(t *testing.T) {
	ctx := context.Background()
	n := 40000
	if os.Getenv("ZS_LOCK_RACE5174") == "1" {
		n = 12000
	}
	keys := make([]string, 256)
	for i := range keys {
		keys[i] = fmt.Sprintf("collection-%03d-5a1234be", i)
	}
	churn := make([]string, 20000)
	for i := range churn {
		churn[i] = fmt.Sprintf("unrelated-%05d-123456789", i)
	}
	for _, w := range []struct {
		name       string
		goroutines int
		mode       string
	}{{"stable-1", 1, "stable"}, {"stable-4", 4, "stable"}, {"dynamic-after-churn-1", 1, "dynamic"}, {"dynamic-after-churn-4", 4, "dynamic"}, {"independent-4", 4, "independent"}, {"mixed-interleaved-4", 4, "mixed"}} {
		for rep := 0; rep < 5; rep++ {
			for vi := range forms {
				j := vi
				if rep%2 != 0 {
					j = len(forms) - 1 - vi
				}
				f := forms[j]
				r := f.make()
				if w.mode == "stable" {
					u, e := r.get(ctx, keys[0])
					if e != nil {
						t.Fatal(e)
					}
					u()
				}
				for _, id := range churn {
					u, e := r.get(ctx, id)
					if e != nil {
						t.Fatal(e)
					}
					u()
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				var wg sync.WaitGroup
				start := time.Now()
				cpu := proc5174()
				for worker := 0; worker < w.goroutines; worker++ {
					wg.Go(func() {
						for i := worker; i < n; i += w.goroutines {
							id := keys[0]
							if w.mode == "dynamic" {
								id = keys[1]
							} else if w.mode == "independent" || w.mode == "mixed" {
								id = keys[(i/4+worker*31)%len(keys)]
							}
							if w.mode == "mixed" && i%17 == 0 {
								id = churn[(i*73)%len(churn)]
							}
							u, e := r.get(ctx, id)
							if e != nil {
								t.Error(e)
								return
							}
							u()
						}
					})
				}
				wg.Wait()
				elapsed := time.Since(start)
				cpu = proc5174() - cpu
				runtime.ReadMemStats(&b)
				t.Logf("work=%s rep=%d arm=%s ops=%d wall_ns=%d cpu_us=%d alloc=%d idle=%d", w.name, rep, f.name, n, elapsed.Nanoseconds(), cpu, b.TotalAlloc-a.TotalAlloc, r.count())
			}
		}
	}
}
