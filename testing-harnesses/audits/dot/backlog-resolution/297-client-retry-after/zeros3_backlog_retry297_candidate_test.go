package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogRetry297Hint(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		v  string
		d  time.Duration
		ok bool
	}{{"2", 2 * time.Second, true}, {now.Add(3 * time.Second).Format(http.TimeFormat), 3 * time.Second, true}, {now.Add(-1 * time.Second).Format(http.TimeFormat), 0, true}, {"0", 0, true}, {"60", 0, false}, {"", 0, true}, {"not a date", 0, true}} {
		r := &http.Response{StatusCode: 503, Header: http.Header{"Retry-After": []string{x.v}}}
		d, ok := peerRetryMinimum(r, now)
		if d != x.d || ok != x.ok {
			t.Fatal(x, d, ok)
		}
	}
	// A valid hint outside the automatic budget is returned intact rather
	// than silently retrying early; no increase to attempts or unsafe retry.
	for _, stream := range []bool{false, true} {
		var calls atomic.Int64
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(503)
			w.Write([]byte("busy"))
		}))
		cfg := retry297FixtureConfig(ts.URL)
		var r *http.Response
		var data []byte
		var e error
		if stream {
			var wait func()
			r, wait, e = cfg.signAndDoBody(context.Background(), http.MethodGet, "/fixture", nil, nil)
			if e == nil {
				data, e = io.ReadAll(r.Body)
				r.Body.Close()
			}
			wait()
		} else {
			r, data, e = cfg.signAndDoLimit(context.Background(), http.MethodGet, "/fixture", nil, nil, 1024)
		}
		ts.Close()
		if e != nil || r.StatusCode != 503 || string(data) != "busy" || calls.Load() != 1 {
			t.Fatal("valid long hint", stream, e, calls.Load())
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if peerBackoff(ctx, 1, time.Second) {
		t.Fatal("cancellation")
	}
	var calls atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(503)
		w.Write([]byte("busy"))
	}))
	defer ts.Close()
	cfg := retry297FixtureConfig(ts.URL)
	resp, _, e := cfg.signAndDoLimit(context.Background(), http.MethodPost, "/ordinary-mutation", nil, nil, 1024)
	if e != nil || resp.StatusCode != 503 || calls.Load() != 1 {
		t.Fatal("mutation must not retry", e, calls.Load())
	}
}
