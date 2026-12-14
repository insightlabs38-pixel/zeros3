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

func TestMA3018FailedA(t *testing.T) {
	defer ma3018Cancel.Store(false)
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
				for k := range 2 {
					arm := (p + k) % 2
					ma3018Cancel.Store(arm == 1)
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
					t.Logf("MA3018 lane=%v pair=%d arm=%d elapsed=%d canceled=%v", afterHeader, p, arm, elapsed.Nanoseconds(), release)
				}
			}
		})
	}
	t.Logf("MA3018 exact A errors=%d canceled=%d", exact, canceled)
}

func TestMA3018PositiveOracles(t *testing.T) {
	ma3018Cancel.Store(true)
	defer ma3018Cancel.Store(false)
	t.Run("concurrency", TestDF93DiffFetchesConcurrently)
	t.Run("two_servers", TestObjectDiff_TwoServers)
	t.Run("common_a_error", TestObjectDiff_MissingObjectA)
	t.Run("b_error", TestObjectDiff_MissingObjectB)
	t.Run("credential_separation", TestM8G_CredentialSeparation_Diff)
}
