package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// This tests the waiter's retention contract directly, without relying on any
// journal, store files, service requests or reclamation side effects.
func TestMA17GraceRetention(t *testing.T) {
	var g opGate
	active := &opEpoch{done: make(chan struct{})}
	active.n.Store(1)
	active.draining.Store(true)
	g.pending = active
	current := g.enter()
	g.exit(current)
	if e := g.wait(context.Background(), 0); !errors.Is(e, errMaintWait) {
		t.Fatal("incomplete receipt was not retained", e)
	}
	if g.pending != active || g.cur.Load() != current {
		t.Fatal("waypoint advanced before its predecessor drained")
	}
	g.exit(active)
	if e := g.wait(context.Background(), time.Second); e != nil || g.pending != nil || g.cur.Load() == current {
		t.Fatal("drained grace not released", e)
	}
}
func TestMA17GraceCanceled(t *testing.T) {
	var g opGate
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	held := g.enter()
	if !errors.Is(g.wait(ctx, time.Second), context.Canceled) {
		t.Fatal("canceled grace")
	}
	if g.cur.Load() != held || g.pending != nil {
		t.Fatal("canceled wait changed the active state")
	}
	g.exit(held)
	if e := g.wait(context.Background(), time.Second); e != nil {
		t.Fatal(e)
	}
}
