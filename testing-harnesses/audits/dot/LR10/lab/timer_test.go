package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

type lr10Fire struct {
	time   time.Time
	oldest time.Time
	digest [32]byte
	count  int
	whole  bool
}

func lr10TimerPlay(events []lr10Event, mode uint8) ([]lr10Fire, int, int) {
	now := time.Unix(1700113000, 0)
	q := newOptSched(OptimizePolicy{}, 4*time.Millisecond, 140*time.Millisecond, 0)
	q.now = func() time.Time { return now }
	q.lr10Mode = mode
	var agenda time.Time
	scheduled := false
	var out []lr10Fire
	falseTimers, fired := 0, 0
	arm := func() {
		agenda, scheduled = q.lr10Due(now)
		if scheduled && agenda.Before(now) {
			agenda = now
		}
	}
	fire := func() {
		now = agenda
		fired++
		scopes, whole, oldest, ok := q.take()
		if ok {
			out = append(out, lr10Fire{now, oldest, lr10ScopeSHA(scopes), len(scopes), whole})
			q.finish(scopes, whole, optConverged, 0, &OptSliceReport{})
		} else {
			falseTimers++
		}
		arm()
	}
	maxFires := len(events)*4 + 1
	at := now
	for _, e := range events {
		at = at.Add(e.step)
		for scheduled && agenda.Before(at) {
			fire()
			if fired > maxFires {
				panic("timer loop did not advance")
			}
		}
		now = at
		q.note(e.name, e.size)
		select {
		case <-q.poke:
			arm()
		default:
		}
	}
	for scheduled {
		fire()
		if fired > maxFires {
			panic("timer did not drain")
		}
	}
	return out, falseTimers, fired
}
func TestLR10Timers(t *testing.T) {
	for _, name := range []string{"dev-2", "go-1", "kube-1", "python-1", "hot", "wide", "overflow", "note-heavy"} {
		events := lr10Events(t, name)
		base, early, _ := lr10TimerPlay(events, 0)
		for m := uint8(1); m <= 3; m++ {
			n, again, fired := lr10TimerPlay(events, m)
			if !slices.Equal(base, n) {
				t.Fatal("timer-driven ordered drains changed", name, m, len(base), len(n))
			}
			fmt.Printf("TIMERS,%s,%d,%d,%d,%d,%d\n", name, m, len(base), early, again, fired)
		}
	}
}
