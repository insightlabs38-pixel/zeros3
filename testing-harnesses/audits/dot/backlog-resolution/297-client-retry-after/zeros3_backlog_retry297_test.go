package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func retry297FixtureConfig(url string) syncClientConfig {
	return syncClientConfig{Endpoint: url, Region: "us-east-1", Creds: Credentials{AccessKeyID: "local297fixture", SecretAccessKey: "local297fixtureSecret"}, HTTPClient: &http.Client{Timeout: 5 * time.Second}}
}
func TestBacklogRetry297Native(t *testing.T) {
	expect := os.Getenv("ZEROS3_BACKLOG_297_EXPECT_HINT") == "1"
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			// Controlled one-worker fixture based on the real native gate; the
			// occupied slot is released at a known instant, not arbitrary load.
			gate := slotGate{n: 1, wait: 10 * time.Millisecond}
			release, e := gate.acquire(context.Background())
			if e != nil {
				t.Fatal(e)
			}
			timer := time.AfterFunc(750*time.Millisecond, release)
			defer timer.Stop()
			var calls atomic.Int64
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				done, e := gate.acquire(r.Context())
				if e != nil {
					w.Header().Set("Retry-After", "1")
					w.WriteHeader(http.StatusServiceUnavailable)
					w.Write([]byte("busy"))
					return
				}
				defer done()
				w.Write([]byte("ok"))
			}))
			defer ts.Close()
			cfg := retry297FixtureConfig(ts.URL)
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			at := time.Now()
			var resp *http.Response
			var body []byte
			if stream {
				var wait func()
				resp, wait, e = cfg.signAndDoBody(ctx, http.MethodGet, "/fixture", nil, nil)
				if e == nil {
					body, e = io.ReadAll(resp.Body)
					resp.Body.Close()
				}
				wait()
			} else {
				resp, body, e = cfg.signAndDoLimit(ctx, http.MethodGet, "/fixture", nil, nil, 1024)
			}
			if e != nil || resp == nil {
				t.Fatal(e)
			}
			elapsed := time.Since(at)
			if expect && (resp.StatusCode != 200 || string(body) != "ok" || calls.Load() != 2 || elapsed < time.Second) {
				t.Fatal("valid hinted retry", resp.StatusCode, string(body), calls.Load(), elapsed)
			}
			if !expect && (resp.StatusCode != 503 || calls.Load() != peerAttempts) {
				t.Fatal("stock falls back to original attempt budget", resp.StatusCode, calls.Load())
			}
			t.Logf("stream=%t status=%d calls=%d elapsed=%s", stream, resp.StatusCode, calls.Load(), elapsed)
		})
	}
}
