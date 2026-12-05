package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestMA75QueuedCancellation(t *testing.T) {
	for range cap(ncNumcoreDecodeTokens) {
		ncNumcoreDecodeTokens <- struct{}{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan error, 1)
	noOp := func() error { return nil }
	go func() { ch <- ncNumcore_runJobs(ctx, []func() error{noOp, noOp}, 2) }()
	time.Sleep(45 * time.Millisecond)
	cancel()
	prompt := false
	select {
	case e := <-ch:
		if e != context.Canceled {
			t.Errorf("wanted cancellation got %v", e)
		}
		prompt = true
	case <-time.After(350 * time.Millisecond):
	}
	for range cap(ncNumcoreDecodeTokens) {
		<-ncNumcoreDecodeTokens
	}
	if !prompt {
		select {
		case <-ch:
		case <-time.After(2 * time.Second):
			t.Fatal("cancellation lost")
		}
	}
	t.Logf("returned before opening occupied gate: %t", prompt)
	if os.Getenv("MA75_REQUIRE_QUEUE") == "1" && !prompt {
		t.Fatal("canceled request waits for unrelated readers")
	}
}

func TestMA75MixedWorkerErrors(t *testing.T) {
	if os.Getenv("MA75_REQUIRE_QUEUE") != "1" {
		t.Skip("require selected homogeneous error slot")
	}
	for range 24 {
		l := make(chan struct{}, 2)
		a, b := errors.New("temporary read"), fmt.Errorf("wrapped reader: %w", io.ErrUnexpectedEOF)
		wait := func(e error) func() error {
			return func() error {
				l <- struct{}{}
				for len(l) < 2 {
					time.Sleep(time.Microsecond)
				}
				return e
			}
		}
		e := ncNumcore_runJobs(context.Background(), []func() error{wait(a), wait(b)}, 2)
		if e != a && e != b {
			t.Fatalf("wrong first error: %v", e)
		}
	}
}
