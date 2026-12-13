package main

import (
	"bytes"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestMA2662ReopenWaitsForOwnLastStoreClose(t *testing.T) {
	defer func(prior time.Duration) { remoteCloseGrace = prior }(remoteCloseGrace)
	remoteCloseGrace = 6 * time.Second
	writer, root, bodies, _, old := df55Offloaded(t, 3, 1300000)
	reader, err := OpenStoreShared(root)
	mustOK(t, err)
	mustOK(t, writer.Close())
	rs, err := remoteStoreFor(root)
	mustOK(t, err)
	if rs != old {
		t.Fatal("closing writer retired active reader's client")
	}
	epoch, ok := old.fills.startBG()
	if !ok {
		t.Fatal("could not establish admitted fill")
	}
	var once sync.Once
	release := func() { once.Do(func() { old.fills.doneBG(epoch) }) }
	defer release()
	closing := make(chan error, 1)
	go func() { closing <- reader.Close() }()
	until := time.Now().Add(2 * time.Second)
	for {
		old.fills.mu.Lock()
		closed := old.fills.closed
		old.fills.mu.Unlock()
		if closed {
			break
		}
		if time.Now().After(until) {
			t.Fatal("final Store.Close never entered drain")
		}
		runtime.Gosched()
	}
	type result struct {
		store *Store
		err   error
	}
	open := func(path string, started chan struct{}) <-chan result {
		done := make(chan result)
		canceled := make(chan struct{})
		t.Cleanup(func() { close(canceled) })
		go func() {
			close(started)
			s, e := OpenStoreShared(path)
			select {
			case done <- result{s, e}:
			case <-canceled:
				if s != nil {
					s.Close()
				}
			}
		}()
		return done
	}
	ownStarted := make(chan struct{})
	own := open(root, ownStarted)
	<-ownStarted
	unrelated := t.TempDir()
	owner, err := OpenStore(unrelated)
	mustOK(t, err)
	mustOK(t, owner.Close())
	different := open(unrelated, make(chan struct{}))
	select {
	case v := <-different:
		mustOK(t, v.err)
		mustOK(t, v.store.Close())
	case <-time.After(2 * time.Second):
		t.Fatal("unrelated Store.Open waited for the remote drain")
	}
	select {
	case v := <-own:
		if v.store != nil {
			defer v.store.Close()
		}
		t.Fatalf("own Store.Open crossed active close: %v", v.err)
	case <-time.After(30 * time.Millisecond):
	}
	release()
	select {
	case e := <-closing:
		mustOK(t, e)
	case <-time.After(2 * time.Second):
		t.Fatal("drain did not finish")
	}
	select {
	case v := <-own:
		mustOK(t, v.err)
		defer v.store.Close()
		fresh, err := remoteStoreFor(root)
		mustOK(t, err)
		if fresh == old {
			t.Fatal("reopened Store obtained retired remote client")
		}
		for key, want := range bodies {
			_, got, e := v.store.GetObject("b", key)
			mustOK(t, e)
			if !bytes.Equal(got, want) {
				t.Fatalf("reopened object %s differed", key)
			}
		}
		t.Logf("MA2662 independent_open=true own_waited=true new_client=true exact_objects=%d", len(bodies))
	case <-time.After(2 * time.Second):
		t.Fatal("same-root Store.Open did not finish after release")
	}
}
