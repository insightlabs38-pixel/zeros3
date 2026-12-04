//go:build linux

package main

import (
	"runtime/debug"
	"runtime/metrics"
	"sync/atomic"
	"testing"
	"time"
)

func ma9GOGC() uint64 {
	m := []metrics.Sample{{Name: "/gc/gogc:percent"}}
	metrics.Read(m)
	return m[0].Value.Uint64()
}

func TestMA9OverlappingOpensRestoreGOGC(t *testing.T) {
	const original = 123
	var dirs [2]string
	for i := range dirs {
		dirs[i] = t.TempDir()
		s, e := OpenStore(dirs[i])
		if e != nil {
			t.Fatal(e)
		}
		if e := s.Close(); e != nil {
			t.Fatal(e)
		}
	}
	previous := debug.SetGCPercent(original)
	defer debug.SetGCPercent(previous)
	oldHook := testHook
	defer func() { testHook = oldHook }()
	var step atomic.Int32
	var started, release [2]chan struct{}
	var results [2]chan error
	for i := range started {
		started[i], release[i], results[i] = make(chan struct{}), make(chan struct{}), make(chan error, 1)
	}
	testHook = func(point string) {
		if point != hookJournalReplayed {
			return
		}
		i := int(step.Add(1)) - 1
		if i >= len(started) {
			return
		}
		close(started[i])
		<-release[i]
	}
	start := func(i int) {
		go func() {
			s, e := OpenStoreShared(dirs[i])
			if s != nil {
				e = s.Close()
			}
			results[i] <- e
		}()
	}
	abort := func(n int) {
		for i := range n {
			close(release[i])
		}
		for i := range n {
			<-results[i]
		}
	}
	start(0)
	select {
	case <-started[0]:
	case <-time.After(5 * time.Second):
		abort(1)
		t.Fatal("first open did not reach the replay hook")
	}
	start(1)
	select {
	case <-started[1]:
	case <-time.After(5 * time.Second):
		abort(2)
		t.Fatal("second open did not reach the replay hook")
	}
	firstInside := ma9GOGC()
	close(release[0])
	e0 := <-results[0]
	secondInside := ma9GOGC()
	close(release[1])
	e1 := <-results[1]
	final := ma9GOGC()
	t.Logf("both started=%d second still active=%d after both complete=%d", firstInside, secondInside, final)
	if e0 != nil || e1 != nil {
		t.Fatalf("open: %v %v", e0, e1)
	}
	if firstInside != openGCPercent || secondInside != openGCPercent || final != original {
		t.Fatalf("expected %d/%d/%d, got %d/%d/%d", openGCPercent, openGCPercent, original, firstInside, secondInside, final)
	}
}
