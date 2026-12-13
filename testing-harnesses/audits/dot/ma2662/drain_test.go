package main

import (
	"runtime"
	"testing"
	"time"
)

func TestMA2575RootLeaseWaitsOnlyForOwnDrain(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	one, two := takeRemoteRootLease(root), takeRemoteRootLease(root)
	r := newRemoteStore(remoteConfig{})
	remoteStores.Store(root, r)
	two.release()
	two.release()
	if found, _ := remoteStores.Load(root); found != r {
		t.Fatal("nonfinal or duplicate close retired still-shared client")
	}
	e, ok := r.fills.startBG()
	if !ok {
		t.Fatal("could not establish admitted owner fill")
	}
	defer func() {
		r.fills.mu.Lock()
		pending := r.fills.active[e] > 0
		r.fills.mu.Unlock()
		if pending {
			r.fills.doneBG(e)
		}
	}()
	ended := make(chan struct{})
	go func() { one.release(); close(ended) }()
	end := time.Now().Add(3 * time.Second)
	for {
		r.fills.mu.Lock()
		closing := r.fills.closed
		r.fills.mu.Unlock()
		if closing {
			break
		}
		if time.Now().After(end) {
			t.Fatal("last close did not latch")
		}
		runtime.Gosched()
	}
	started, ready := make(chan struct{}), make(chan *remoteRootLease, 1)
	go func() { close(started); ready <- takeRemoteRootLease(root) }()
	<-started
	different := make(chan *remoteRootLease, 1)
	go func() { different <- takeRemoteRootLease(other) }()
	select {
	case lease := <-different:
		lease.release()
	case <-time.After(3 * time.Second):
		t.Fatal("unrelated path stalled")
	}
	select {
	case unexpected := <-ready:
		go unexpected.release()
		t.Fatal("same root reopened before previous drain")
	default:
	}
	r.fills.doneBG(e)
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Fatal("last close did not complete")
	}
	select {
	case renewed := <-ready:
		renewed.release()
	case <-time.After(3 * time.Second):
		t.Fatal("same root failed to reopen after close")
	}
}
