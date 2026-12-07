package main

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestLR163DirectoryRoundFreeze(t *testing.T) {
	for _, fail := range []bool{false, true} {
		var e dirSyncEntry
		a, b := make(chan struct{}), make(chan struct{})
		aRelease, bRelease := make(chan struct{}), make(chan struct{})
		ar, br := make(chan error, 1), make(chan error, 1)
		errNext := errors.New("second round failed")
		defer func() {
			select {
			case <-aRelease:
			default:
				close(aRelease)
			}
			select {
			case <-bRelease:
			default:
				close(bRelease)
			}
		}()
		go func() { ar <- e.sync(func() error { close(a); <-aRelease; return nil }) }()
		<-a
		e.mu.Lock()
		active := e.last
		e.mu.Unlock()
		go func() {
			br <- e.sync(func() error {
				close(b)
				<-bRelease
				if fail {
					return errNext
				}
				return nil
			})
		}()
		limit := time.Now().Add(time.Second)
		for {
			e.mu.Lock()
			next := e.cur
			e.mu.Unlock()
			if next != nil && next != active {
				break
			}
			if time.Now().After(limit) {
				t.Fatal("late caller did not form a successor while current sync was in progress")
			}
			runtime.Gosched()
		}
		select {
		case <-b:
			t.Fatal("overlapping directory operations")
		default:
		}
		close(aRelease)
		if err := <-ar; err != nil {
			t.Fatal(err)
		}
		select {
		case <-b:
		case <-time.After(time.Second):
			t.Fatal("successor failed to start")
		}
		select {
		case <-br:
			t.Fatal("successor completed before own barrier")
		default:
		}
		close(bRelease)
		if er := <-br; fail && !errors.Is(er, errNext) || !fail && er != nil {
			t.Fatal(er)
		}
	}
}
