package main

import (
	"errors"
	"testing"
	"time"
)

type result266 struct {
	m   *servedManifest
	err error
}

func recv266[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("cache flight did not reach expected stage")
		var z T
		return z
	}
}
func TestMA266PurgeSeparatesManifestFlightGenerations(t *testing.T) {
	for _, oldFirst := range []bool{true, false} {
		for _, newFails := range []bool{true, false} {
			c := newManifestCache(1 << 20)
			sha := [32]byte{14}
			id := "manifest-id"
			old := &servedManifest{man: manifestV1{ManifestUUID: id, ETag: "old"}, sha: sha, cost: 128}
			fresh := &servedManifest{man: manifestV1{ManifestUUID: id, ETag: "fresh"}, sha: sha, cost: 128}
			freshErr := errors.New("fresh backend result unavailable")
			oldStarted := make(chan struct{})
			newStarted := make(chan struct{})
			oldRelease := make(chan struct{}, 1)
			newRelease := make(chan struct{}, 1)
			oldDone := make(chan result266, 1)
			newDone := make(chan result266, 1)
			go func() {
				m, e := c.get(sha, id, func() (*servedManifest, error) { close(oldStarted); <-oldRelease; return old, nil })
				oldDone <- result266{m, e}
			}()
			recv266(t, oldStarted)
			c.purge()
			go func() {
				m, e := c.get(sha, id, func() (*servedManifest, error) {
					close(newStarted)
					<-newRelease
					if newFails {
						return nil, freshErr
					}
					return fresh, nil
				})
				newDone <- result266{m, e}
			}()
			t.Cleanup(func() {
				select {
				case oldRelease <- struct{}{}:
				default:
				}
				select {
				case newRelease <- struct{}{}:
				default:
				}
			})
			recv266(t, newStarted)
			sh := c.shard(sha)
			sh.mu.RLock()
			replacement := sh.flights[sha]
			sh.mu.RUnlock()
			if oldFirst {
				oldRelease <- struct{}{}
				if r := recv266(t, oldDone); r.m != old || r.err != nil {
					t.Fatal("pre-purge caller changed")
				}
				sh.mu.RLock()
				actual := sh.flights[sha]
				sh.mu.RUnlock()
				if actual != replacement || actual == nil {
					t.Fatal("old completion removed the new flight")
				}
				if c.peek(sha, id) != nil {
					t.Fatal("old result cached after purge")
				}
			}
			newRelease <- struct{}{}
			nr := recv266(t, newDone)
			if newFails && (nr.m != nil || !errors.Is(nr.err, freshErr)) {
				t.Fatal("new backend failure was masked")
			}
			if !newFails && (nr.m != fresh || nr.err != nil) {
				t.Fatal("wrong post-purge result")
			}
			if !oldFirst {
				oldRelease <- struct{}{}
				if r := recv266(t, oldDone); r.m != old || r.err != nil {
					t.Fatal("pre-purge caller changed")
				}
			}
			if got := c.peek(sha, id); newFails && got != nil || !newFails && got != fresh {
				t.Fatal("wrong terminal cached generation")
			}
			if st := c.stats(); st.Loads != 2 || st.Rejects != 1 {
				t.Fatal(st)
			}
		}
	}
}
