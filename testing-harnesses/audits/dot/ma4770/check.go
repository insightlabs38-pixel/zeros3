package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"
)

type peerTransportMA4770 func(*http.Request) (*http.Response, error)

func (f peerTransportMA4770) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMA4770ReplayPayloadHash(t *testing.T) {
	old := peerRetryDelay
	peerRetryDelay = 1 * time.Nanosecond
	defer func() { peerRetryDelay = old; peerHashMemoMA4770 = false }()
	for _, n := range []int{0, 64 << 10, 8 << 20} {
		body := make([]byte, n)
		for i := range body {
			body[i] = byte(i ^ (i >> 8))
		}
		sum := sha256.Sum256(body)
		want := hex.EncodeToString(sum[:])
		for _, stream := range []bool{false, true} {
			for _, retry := range []bool{false, true} {
				for round := range 6 {
					for k := range 3 {
						arm := (round + k) % 3
						peerHashMemoMA4770 = arm == 1
						peerHashWorkMA4770.Store(0)
						tries := 0
						current := 0
						cfg := syncClientConfig{Endpoint: "http://local.invalid", Region: "us-east-1", Creds: Credentials{AccessKeyID: "AKIAMA4770LOCALFIXTURE", SecretAccessKey: "MA4770SignedFixture0123456789012345"}}
						server := &Server{creds: cfg.Creds, region: cfg.Region}
						cfg.HTTPClient = &http.Client{Transport: peerTransportMA4770(func(r *http.Request) (*http.Response, error) {
							tries++
							current++
							if _, e := server.authenticateHeader(r, r.URL.EscapedPath(), r.URL.RawQuery); e != nil {
								return nil, e
							}
							if r.Header.Get("X-Amz-Content-Sha256") != want || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256") || r.ContentLength != int64(n) {
								return nil, fmt.Errorf("unexpected exact digest/signature framing: %s %d", r.Header.Get("X-Amz-Content-Sha256"), r.ContentLength)
							}
							if r.Body != nil {
								// Check first and last bytes of the reader, and preserve the
								// transport's obligation to close it before the caller reuses body.
								var b [1]byte
								if n > 0 {
									if _, e := io.ReadFull(r.Body, b[:]); e != nil || b[0] != body[0] {
										return nil, fmt.Errorf("bad request head %v", e)
									}
									if _, e := io.CopyN(io.Discard, r.Body, int64(n-2)); e != nil {
										return nil, e
									}
									if _, e := io.ReadFull(r.Body, b[:]); e != nil || b[0] != body[n-1] {
										return nil, fmt.Errorf("bad request tail %v", e)
									}
								}
								if e := r.Body.Close(); e != nil {
									return nil, e
								}
							}
							status := http.StatusOK
							if retry && current == 1 {
								status = http.StatusServiceUnavailable
							}
							return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("OK")), ContentLength: 2, Header: make(http.Header)}, nil
						})}
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						ts := time.Now()
						for range 6 {
							current = 0
							if stream {
								resp, wait, e := cfg.signAndDoBody(context.Background(), http.MethodPost, zeros3BulkUploadPath, body, nil)
								if e != nil || resp == nil || resp.StatusCode != 200 {
									t.Fatal("stream response", resp, e)
								}
								got, e := io.ReadAll(resp.Body)
								resp.Body.Close()
								wait()
								if e != nil || !bytes.Equal(got, []byte("OK")) {
									t.Fatal("stream response body", e)
								}
							} else {
								resp, got, e := cfg.signAndDoLimit(context.Background(), http.MethodPost, zeros3BulkUploadPath, body, nil, 512)
								if e != nil || resp == nil || resp.StatusCode != 200 || !bytes.Equal(got, []byte("OK")) {
									t.Fatal("buffered response", resp, e)
								}
							}
						}
						ns := time.Since(ts).Nanoseconds()
						runtime.ReadMemStats(&after)
						wantTries := 6
						if retry {
							wantTries = 12
						}
						wantWork := int64(n * wantTries)
						if arm == 1 {
							wantWork = int64(n * 6)
						}
						if tries != wantTries || peerHashWorkMA4770.Load() != wantWork {
							t.Fatalf("attempts %d/%d; hash %d/%d", tries, wantTries, peerHashWorkMA4770.Load(), wantWork)
						}
						fmt.Printf("MA4770 length=%d stream=%t retry=%t round=%d arm=%d attempts=%d hashed=%d ns=%d alloc=%d\n", n, stream, retry, round, arm, tries, wantWork, ns, after.TotalAlloc-before.TotalAlloc)
					}
				}
			}
		}
	}
}
