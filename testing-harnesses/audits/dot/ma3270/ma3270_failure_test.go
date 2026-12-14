package main

import (
	"bytes"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA3270FailedPieceFlightDoesNotRetainOrShareError(t *testing.T) {
	ma3270Joined.Store(0)
	p := newAuthPiecePool(1024)
	key := authPiece{SHA: [32]byte{1}, Len: 4}
	fail := errors.New("injected storage failure")
	start, release := make(chan struct{}), make(chan struct{})
	lead, follower := make(chan error, 1), make(chan error, 1)
	var calls atomic.Int64
	go func() {
		_, e := p.ma3270Piece(key, func() ([]byte, error) { calls.Add(1); close(start); <-release; return nil, fail })
		lead <- e
	}()
	<-start
	go func() {
		d, e := p.ma3270Piece(key, func() ([]byte, error) { calls.Add(1); return []byte("good"), nil })
		if e == nil && !bytes.Equal(d, []byte("good")) {
			e = errors.New("bad follower bytes")
		}
		follower <- e
	}()
	for until := time.Now().Add(5 * time.Second); ma3270Joined.Load() == 0 && time.Now().Before(until); time.Sleep(time.Millisecond) {
	}
	close(release)
	e1, e2 := <-lead, <-follower
	if ma3270Joined.Load() != 1 || !errors.Is(e1, fail) || e2 != nil || calls.Load() != 2 || !bytes.Equal(p.get(&key.SHA, key.Len), []byte("good")) {
		t.Fatal("failed flight was retained or shared", e1, e2, calls.Load())
	}
	t.Log("MA3270 exact failure retried by follower and only success kept")
}

func TestMA3270PriorDF97ProofContract(t *testing.T) {
	ma3270Share.Store(true)
	defer ma3270Share.Store(false)
	TestDF97BodiesSharedFramesEqualIncumbent(t)
}
