package main

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type gate interface {
	enter()
	exit()
	waitIdle(context.Context, *atomic.Bool, time.Duration) bool
	waiting() int64
}

var makers = []struct {
	name string
	new  func() gate
}{
	{"stock", func() gate { return new(stock) }},
	{"hint", func() gate { return new(hint) }},
}

func TestMA2803Wake(t *testing.T) {
	for _, m := range makers {
		t.Run(m.name, func(t *testing.T) {
			g := m.new()
			if !g.waitIdle(context.Background(), nil, 50*time.Millisecond) {
				t.Fatal("idle gate did not report ready")
			}
			for i := 0; i < 750; i++ {
				g.enter()
				done := make(chan bool, 2)
				for j := 0; j < 2; j++ {
					go func() { done <- g.waitIdle(context.Background(), nil, time.Second) }()
				}
				deadline := time.Now().Add(2 * time.Second)
				for g.waiting() != 2 && time.Now().Before(deadline) {
					runtime.Gosched()
				}
				if g.waiting() != 2 {
					t.Fatal("waiters never parked")
				}
				g.exit()
				for j := 0; j < 2; j++ {
					select {
					case idle := <-done:
						if !idle {
							t.Fatal("idle mark missed")
						}
					case <-time.After(500 * time.Millisecond):
						t.Fatal("lost wake, before timer fallback")
					}
				}
			}
			g.enter()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if g.waitIdle(ctx, nil, 50*time.Millisecond) {
				t.Fatal("canceled busy wait reported idle")
			}
			var stop atomic.Bool
			stop.Store(true)
			if g.waitIdle(context.Background(), &stop, 50*time.Millisecond) {
				t.Fatal("stopped busy wait reported idle")
			}
			if g.waitIdle(context.Background(), nil, time.Millisecond) {
				t.Fatal("timeout reported idle")
			}
			g.exit()
		})
	}
}
func TestMA2803Paired(t *testing.T) {
	for _, workers := range []int{1, 2, 8} {
		for p := 0; p < 8; p++ {
			for j := 0; j < 2; j++ {
				m := makers[(p+j)%2]
				g := m.new()
				const calls = 262144
				if workers == 1 {
					t0 := time.Now()
					for i := 0; i < calls; i++ {
						g.enter()
						g.exit()
					}
					t.Logf("MA2803 workers=%d pair=%d arm=%s calls=%d ns=%d", workers, p, m.name, calls, time.Since(t0).Nanoseconds())
					continue
				}
				var wg sync.WaitGroup
				start := make(chan struct{})
				for q := 0; q < workers; q++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						<-start
						for k := 0; k < calls/workers; k++ {
							g.enter()
							g.exit()
						}
					}()
				}
				t0 := time.Now()
				close(start)
				wg.Wait()
				t.Logf("MA2803 workers=%d pair=%d arm=%s calls=%d ns=%d", workers, p, m.name, calls, time.Since(t0).Nanoseconds())
				if !g.waitIdle(context.Background(), nil, 50*time.Millisecond) {
					t.Fatal("gate leaked active requests")
				}
			}
		}
	}
}
