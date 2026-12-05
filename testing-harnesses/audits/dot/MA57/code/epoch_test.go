package main

import (
	"math"
	"slices"
	"testing"
)

func TestMA57EpochWrap(t *testing.T) {
	g, s := ma57Graph(257, false)
	e := newRGEval(g, s)
	e.dirty = e.dirty[:0]
	clear(e.queued)
	for i := range e.users {
		e.users[i] = []int32{int32((i + 1) % len(e.users)), int32((i + 2) % len(e.users))}
		e.depOK[i] = true
	}
	e.invalidationTags = make([]uint32, len(s))
	for i := range e.invalidationTags {
		e.invalidationTags[i] = 1
	}
	e.invalidationEpoch = math.MaxUint32
	order := ma57OracleInvalid(e, 0)
	e.invalidate(0)
	if e.invalidationEpoch != 1 || !slices.Equal(order, e.dirty) {
		t.Fatal("epoch rollover reused a stale visit")
	}
	for _, x := range order {
		if e.depOK[x] {
			t.Fatal("missed depth on rollover")
		}
	}
	t.Logf("MA57EPOCH wrap revisited all %d shared/cyclic dependency nodes", len(order))
}
