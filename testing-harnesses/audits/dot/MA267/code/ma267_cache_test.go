package main

import (
	"errors"
	"testing"
	"time"
)

type rec267 struct {
	val *xdProg
	err error
}

func wait267[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(time.Second):
		t.Fatal("distinct post-purge decode was not started")
		var z T
		return z
	}
}
func TestMA267XDRepopulationAndGeneration(t *testing.T) {
	for _, mode := range []int{1, 0, 2, 3} {
		c := newXDProgCache(1 << 20)
		key := xdProgKey{prog: [32]byte{17}, frame: 9}
		stale, fresh := &xdProg{span: 8}, &xdProg{span: 17}
		started, release := make(chan struct{}), make(chan struct{}, 1)
		done := make(chan rec267, 1)
		t.Cleanup(func() {
			select {
			case release <- struct{}{}:
			default:
			}
		})
		go func() {
			p, e := c.load(key, true, func() (*xdProg, error) { close(started); <-release; return stale, nil })
			done <- rec267{p, e}
		}()
		wait267(t, started)
		c.purge()
		if mode <= 1 {
			if mode == 0 {
				p, e := c.load(key, false, func() (*xdProg, error) { return nil, errors.New("first post-purge sighting must not compile") })
				if p != nil || e != nil {
					t.Fatal("ordinary post-purge first sighting changed", p, e)
				}
			}
			release <- struct{}{}
			old := wait267(t, done)
			if old.val != stale || old.err != nil {
				t.Fatal("old caller changed", old)
			}
			if c.has(key) {
				t.Fatal("old program repopulated cache after purge")
			}
			p, e := c.load(key, mode == 1, func() (*xdProg, error) { return fresh, nil })
			if p != fresh || e != nil || !c.has(key) {
				t.Fatal("fresh admission lost", p, e)
			}
			continue
		}
		ns, nr := make(chan struct{}), make(chan struct{}, 1)
		done2 := make(chan rec267, 1)
		t.Cleanup(func() {
			select {
			case nr <- struct{}{}:
			default:
			}
		})
		go func() {
			p, e := c.load(key, true, func() (*xdProg, error) { close(ns); <-nr; return fresh, nil })
			done2 <- rec267{p, e}
		}()
		wait267(t, ns)
		if mode == 2 {
			release <- struct{}{}
			if wait267(t, done).val != stale {
				t.Fatal("old result")
			}
			c.mu.Lock()
			f := c.flight[key]
			c.mu.Unlock()
			if f == nil || c.has(key) {
				t.Fatal("old completion removed/admitted new flight")
			}
		}
		nr <- struct{}{}
		if wait267(t, done2).val != fresh {
			t.Fatal("new result")
		}
		if mode == 3 {
			release <- struct{}{}
			if wait267(t, done).val != stale {
				t.Fatal("old later result")
			}
		}
		x, e := c.load(key, true, func() (*xdProg, error) { return nil, errors.New("expected current cache hit") })
		if x != fresh || e != nil {
			t.Fatal("fresh cached result got replaced", x, e)
		}
	}
}
