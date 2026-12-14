package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMA3020FailedA(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	creds := Credentials{AccessKeyID: "TESTCANCELKEY1", SecretAccessKey: "CancellationFixtureSecretLocalOnly"}
	srv := NewServer(s, creds, "us-east-1")
	const rounds = 6
	var exact, canceled int
	for _, afterHeader := range []bool{false, true} {
		t.Run(fmt.Sprintf("body=%v", afterHeader), func(t *testing.T) {
			for p := range rounds {
				{
					arm := 1
					entered := make(chan struct{})
					finished := make(chan bool, 1)
					b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Header.Get("Authorization") == "" {
							http.Error(w, "expected signed request", 401)
							close(entered)
							finished <- false
							return
						}
						if afterHeader {
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(200)
							_, _ = io.WriteString(w, "{\"protocol\":")
							w.(http.Flusher).Flush()
						}
						close(entered)
						select {
						case <-r.Context().Done():
							finished <- true
						case <-time.After(125 * time.Millisecond):
							if !afterHeader {
								http.Error(w, "fixture delayed failure", 503)
							}
							finished <- false
						}
					}))
					a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						select {
						case <-entered:
						case <-time.After(2 * time.Second):
						}
						srv.ServeHTTP(w, r)
					}))
					ca := syncClientConfig{Endpoint: a.URL, Bucket: "b", Key: "absent", Creds: creds, Region: "us-east-1", HTTPClient: a.Client()}
					cb := syncClientConfig{Endpoint: b.URL, Bucket: "b", Key: "slow-control", Creds: creds, Region: "us-east-1", HTTPClient: b.Client()}
					start := time.Now()
					_, err := diffObjects(ca, cb)
					elapsed := time.Since(start)
					var release bool
					select {
					case release = <-finished:
					case <-time.After(3 * time.Second):
						t.Error("peer request did not release")
					}
					a.Close()
					b.Close()
					if !errors.Is(err, errSyncDescriptorMissing) || !strings.Contains(err.Error(), "object A (s3://b/absent)") {
						t.Fatal("error attribution changed", err)
					}
					if release != (arm == 1) {
						t.Fatal("wrong peer release", arm, release)
					}
					if release {
						canceled++
					}
					exact++
					t.Logf("MA3020 lane=%v pair=%d arm=%d elapsed=%d canceled=%v", afterHeader, p, arm, elapsed.Nanoseconds(), release)
				}
			}
		})
	}
	t.Logf("MA3020 exact A errors=%d canceled=%d", exact, canceled)
}
