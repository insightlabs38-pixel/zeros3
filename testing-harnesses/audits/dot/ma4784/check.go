package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type localThrottleMA4784 func(*http.Request) (*http.Response, error)

func (f localThrottleMA4784) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMA4784HintParsing(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	for _, a := range []struct {
		status            int
		values            []string
		d                 time.Duration
		selected, allowed bool
	}{
		{503, []string{"1"}, time.Second, true, true}, {429, []string{"0"}, 0, false, true},
		{429, []string{"0002"}, 2 * time.Second, true, true}, {503, []string{now.Add(time.Second).UTC().Format(http.TimeFormat)}, time.Second, true, true},
		{429, []string{now.Add(-time.Second).UTC().Format(http.TimeFormat)}, 0, false, true},
		{503, []string{"3"}, 0, true, false}, {429, []string{"999999999999999999999999"}, 0, true, false},
		{429, []string{"+1"}, 0, false, true}, {503, []string{"-1"}, 0, false, true}, {503, []string{"1", "2"}, 0, false, true},
		{502, []string{"1"}, 0, false, true}, {503, nil, 0, false, true},
	} {
		r := &http.Response{StatusCode: a.status, Header: http.Header{"Retry-After": a.values}}
		d, got, allow := hintedDelayMA4784(r, now)
		if d != a.d || got != a.selected || allow != a.allowed {
			t.Fatalf("%+v => %v/%t/%t", a, d, got, allow)
		}
	}
}

func TestMA4784SignedRetryControl(t *testing.T) {
	old := peerRetryDelay
	peerRetryDelay = 2 * time.Millisecond
	defer func() { peerRetryDelay = old }()
	for _, x := range []struct {
		label, hint, path string
		limit             time.Duration
		attempts          int
		status            int
		wait              bool
	}{
		{"short", "1", zeros3BulkUploadPath, 80 * time.Millisecond, 1, 503, false},
		{"long", "1", zeros3BulkUploadPath, 1800 * time.Millisecond, 2, 200, true},
		{"over-cap", "20", zeros3BulkUploadPath, time.Second, 1, 503, false},
		{"absent", "", zeros3BulkUploadPath, time.Second, 2, 200, false},
		{"commit", "1", zeros3SyncCommitPath, 1500 * time.Millisecond, 1, 503, false},
	} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream%t", x.label, stream), func(t *testing.T) {
				c := Credentials{AccessKeyID: "AKIAMA4784FIXTURE", SecretAccessKey: "MA4784SignedThrottleFixture1234567890"}
				verifier := &Server{creds: c, region: "us-east-1"}
				var ts []time.Time
				expected := []byte("immutable request body")
				client := &http.Client{Transport: localThrottleMA4784(func(r *http.Request) (*http.Response, error) {
					ts = append(ts, time.Now())
					signed, e := verifier.authenticateHeader(r, r.URL.EscapedPath(), r.URL.RawQuery)
					_ = signed
					if e != nil {
						return nil, e
					}
					data, e := io.ReadAll(r.Body)
					r.Body.Close()
					if e != nil || !bytes.Equal(data, expected) {
						return nil, fmt.Errorf("wrong input %v", e)
					}
					status, b := http.StatusOK, "ok"
					h := make(http.Header)
					if len(ts) == 1 {
						status, b = 503, "overloaded"
						if x.hint != "" {
							h.Set("Retry-After", x.hint)
						}
					}
					return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(b)), ContentLength: int64(len(b)), Header: h}, nil
				})}
				cfg := syncClientConfig{Endpoint: "http://local.invalid", Creds: c, Region: "us-east-1", HTTPClient: client}
				ctx, cancel := context.WithTimeout(context.Background(), x.limit)
				defer cancel()
				var got []byte
				var resp *http.Response
				var e error
				if stream {
					var wait func()
					resp, wait, e = cfg.signAndDoBody(ctx, http.MethodPost, x.path, expected, nil)
					if e == nil && resp != nil {
						got, e = io.ReadAll(resp.Body)
						resp.Body.Close()
					}
					if wait != nil {
						wait()
					}
				} else {
					resp, got, e = cfg.signAndDoLimit(ctx, http.MethodPost, x.path, expected, nil, 512)
				}
				if e != nil || resp == nil || resp.StatusCode != x.status || len(ts) != x.attempts {
					t.Fatalf("status/attempt changed: %v %#v %d", e, resp, len(ts))
				}
				if x.status == 503 && !bytes.Equal(got, []byte("overloaded")) {
					t.Fatal("terminal status body was discarded", string(got))
				}
				if x.status == 200 && !bytes.Equal(got, []byte("ok")) {
					t.Fatal("successful reply changed")
				}
				if x.wait && ts[1].Sub(ts[0]) < time.Second {
					t.Fatal("retry preceded minimum hint", ts[1].Sub(ts[0]))
				}
				t.Logf("MA4784 case=%s stream=%t attempts=%d status=%d", x.label, stream, len(ts), resp.StatusCode)
			})
		}
	}
}
