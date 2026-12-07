package main

import (
	"sync"
	"testing"
	"time"
)

// A purge separates old and new decodes of the same immutable frame. The old
// result can finish for its original caller, not erase the newer flight.
func TestDF50AuditNewFlightSurvivesPriorCompletion(t *testing.T) {
	s := newTestStore(t)
	c := s.xdprogs
	if c == nil {
		t.Fatal("expected native program cache")
	}
	var id [32]byte
	id[0] = 47
	key := xdProgKey{prog: id}
	start := func() (<-chan struct{}, func(), <-chan *xdProg) {
		started, release := make(chan struct{}), make(chan struct{})
		out := make(chan *xdProg, 1)
		result := new(xdProg)
		gen := c.generation()
		go func() {
			p, e := c.loadAs(key, true, id, gen, s.auth.gen.Load(), func() (*xdProg, error) {
				close(started)
				<-release
				return result, nil
			})
			if e != nil {
				p = nil
			}
			out <- p
		}()
		return started, sync.OnceFunc(func() { close(release) }), out
	}
	wait := func(ch <-chan struct{}, name string) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not start", name)
		}
	}
	result := func(ch <-chan *xdProg) *xdProg {
		t.Helper()
		select {
		case p := <-ch:
			if p == nil {
				t.Fatal("worker returned no program")
			}
			return p
		case <-time.After(5 * time.Second):
			t.Fatal("worker did not complete")
			return nil
		}
	}
	started, release, old := start()
	defer release()
	wait(started, "old flight")
	c.purge()
	started, releaseFresh, fresh := start()
	defer releaseFresh()
	wait(started, "new flight")
	c.mu.Lock()
	owner := c.flight[key]
	c.mu.Unlock()
	if owner == nil {
		t.Fatal("new flight did not register")
	}
	release()
	oldResult := result(old)
	c.mu.Lock()
	stillOwns := c.flight[key] == owner
	c.mu.Unlock()
	if !stillOwns || c.has(key) {
		t.Fatal("prior completion erased the new flight or admitted stale output")
	}
	releaseFresh()
	newResult := result(fresh)
	cached, e := c.loadAs(key, true, id, c.generation(), s.auth.gen.Load(), func() (*xdProg, error) { t.Fatal("admitted cache entry missing"); return nil, nil })
	if e != nil || cached != newResult || cached == oldResult {
		t.Fatal("wrong program reused after the two completions")
	}
}
