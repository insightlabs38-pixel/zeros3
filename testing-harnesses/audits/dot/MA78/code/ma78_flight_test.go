// Requires the candidate in-flight coordinator.
package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type ma78FlightResult struct {
	x int
	e error
}

func TestMA78IndependentCancellation(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	leader, waiter := make(chan ma78FlightResult, 1), make(chan ma78FlightResult, 1)
	var f ncNumcore_flight[int, int]
	start, gate := make(chan struct{}), make(chan struct{})
	var n atomic.Int64
	go func() {
		x, e := f.run(ctx, 31, func() (int, error) {
			n.Add(1)
			close(start)
			<-gate
			return 0, ctx.Err()
		})
		leader <- ma78FlightResult{x, e}
	}()
	<-start
	gotWait := make(chan struct{})
	go func() {
		close(gotWait)
		x, e := f.run(context.Background(), 31, func() (int, error) { n.Add(1); return 97, nil })
		waiter <- ma78FlightResult{x, e}
	}()
	<-gotWait
	short, done := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer done()
	if _, e := f.run(short, 31, func() (int, error) { t.Error("expired waiter tried to load"); return 0, nil }); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
	stop()
	close(gate)
	for k, ch := range []chan ma78FlightResult{leader, waiter} {
		select {
		case g := <-ch:
			if (k == 0 && !errors.Is(g.e, context.Canceled)) || (k == 1 && (g.e != nil || g.x != 97)) {
				t.Fatal(k, g)
			}
		case <-time.After(time.Second):
			t.Fatal("leader or live waiter not released", k)
		}
	}
	if n.Load() != 2 {
		t.Fatal(n.Load())
	}
	// A genuine I/O failure is never retained in the flight map either.
	want := errors.New("local test I/O")
	if _, e := f.run(context.Background(), 18, func() (int, error) { return 0, want }); !errors.Is(e, want) {
		t.Fatal(e)
	}
	if n, e := f.run(context.Background(), 18, func() (int, error) { return 5, nil }); e != nil || n != 5 {
		t.Fatal(n, e)
	}
}
