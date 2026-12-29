package main

import (
	"fmt"
	"testing"
	"time"
)

func TestBacklogNativeOptimizerWakeEnvelope3749(t *testing.T) {
	base := time.Now()
	now := base
	q := newOptSched(defaultServeOptimizePolicy(), time.Minute, 2*time.Minute, 0)
	q.now = func() time.Time { return now }
	pop := func() bool {
		select {
		case <-q.poke:
			return true
		default:
			return false
		}
	}
	// Observation alone never establishes the presence of a real timer.
	if _, ok := q.nextDue(); ok {
		t.Fatal("empty")
	}
	q.note("a\x00x/1", 1)
	if !pop() {
		t.Fatal("initial wake")
	}
	if _, ok := q.nextDue(); !ok {
		t.Fatal("missing")
	}
	q.note("b\x00x/1", 1)
	if !pop() {
		t.Fatal("status query suppressed wake")
	}
	if _, ok := q.runnerDue(); !ok {
		t.Fatal("runner missing")
	}
	first := q.armedAt
	for i := 0; i < 900; i++ {
		now = now.Add(time.Millisecond)
		q.note(fmt.Sprintf("b\x00new%04d/file", i), 1)
		if pop() {
			t.Fatal("redundant later deadline wake", i)
		}
	}
	if q.armedAt != first {
		t.Fatal("not a cached minimum")
	}
	now = base.Add(10 * time.Second)
	q.note("a\x00x/1", 1)
	if pop() {
		t.Fatal("existing family woke")
	}
	// New pending earlier than a future timer must wake.
	now = base.Add(-time.Minute)
	q.note("z\x00earlier/file", 1)
	if !pop() {
		t.Fatal("earlier deadline lost")
	}
	q.runnerDue()
	q.limit = len(q.fams)
	now = base.Add(time.Second)
	q.note("c\x00collapse/file", 1)
	if !pop() || q.all == nil {
		t.Fatal("collapse wake")
	}
	// Whole-store sweep remains unconditional on first creation.
	q2 := newOptSched(defaultServeOptimizePolicy(), time.Minute, 2*time.Minute, 0)
	q2.now = func() time.Time { return now }
	q2.note("a\x00x/1", 1)
	<-q2.poke
	q2.runnerDue()
	q2.sweepDue()
	select {
	case <-q2.poke:
	default:
		t.Fatal("whole sweep lost")
	}
	// An empty actual arm must wake on first note even if an old timer existed.
	q3 := newOptSched(defaultServeOptimizePolicy(), time.Minute, 2*time.Minute, 0)
	q3.now = func() time.Time { return now }
	q3.note("x\x00p/1", 1)
	<-q3.poke
	q3.runnerDue()
	q3.mu.Lock()
	clear(q3.fams)
	q3.mu.Unlock()
	if _, ok := q3.runnerDue(); ok {
		t.Fatal("empty runner")
	}
	q3.note("y\x00p/1", 1)
	select {
	case <-q3.poke:
	default:
		t.Fatal("empty arm missed wake")
	}
}
