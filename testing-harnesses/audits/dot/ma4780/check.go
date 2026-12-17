package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMA4780ThrottledDiscovery(t *testing.T) {
	defer func() { busyDiscoveryMA4780 = false }()
	for _, status := range []int{404, 429, 503} {
		for _, transient := range []bool{false, true} {
			if transient && status == 404 {
				continue
			}
			for _, candidate := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/transient%t/guard%t", status, transient, candidate), func(t *testing.T) {
					busyDiscoveryMA4780 = candidate
					df124FastRetry(t)
					_, target, creds, region := newSyncTestServer(t)
					if e := target.store.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					before := []byte("identifiable recorded destination")
					if _, e := target.store.PutObject("b", "f.bin", before, "text/plain", nil); e != nil {
						t.Fatal(e)
					}
					payload := genRandomBytes(4780, 1<<20)
					file := writeSyncTempFile(t, t.TempDir(), "f.bin", payload)
					var discovery, objectPut, putBytes atomic.Int64
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.URL.Path == zeros3SyncInfoPath {
							n := discovery.Add(1)
							if _, e := target.authenticateHeader(r, r.URL.EscapedPath(), r.URL.RawQuery); e != nil {
								w.WriteHeader(http.StatusForbidden)
								return
							}
							if !transient || n == 1 {
								w.WriteHeader(status)
								w.Write([]byte("<Error><Code>FixtureStatus</Code></Error>"))
								return
							}
						}
						if r.Method == http.MethodPut && r.URL.Path == "/b/f.bin" {
							objectPut.Add(1)
							putBytes.Add(r.ContentLength)
						}
						target.ServeHTTP(w, r)
					}))
					t.Cleanup(srv.Close)
					cfg := syncClientConfig{LocalPath: file, Endpoint: srv.URL, Bucket: "b", Key: "f.bin", Creds: creds, Region: region, HTTPClient: srv.Client(), Workers: 4}
					stats, e := syncFile(cfg)
					stop := candidate && !transient && status != 404
					attempts := int64(1)
					if transient {
						attempts = 2
					} else if status != 404 {
						attempts = peerAttempts
					}
					if discovery.Load() != attempts {
						t.Fatalf("capability attempts %d expected %d", discovery.Load(), attempts)
					}
					if stop {
						if !errors.Is(e, errDiscoveryBusyMA4780) || stats.FellBackToPlainPut || objectPut.Load() != 0 {
							t.Fatalf("throttled discovery allowed fallback: %+v %v puts=%d", stats, e, objectPut.Load())
						}
						df124Exact(t, target, "f.bin", before, 0)
					} else {
						fall := !transient
						if e != nil || stats.FellBackToPlainPut != fall || objectPut.Load() != map[bool]int64{false: 0, true: 1}[fall] {
							t.Fatalf("compatibility control: %+v %v puts=%d", stats, e, objectPut.Load())
						}
						df124Exact(t, target, "f.bin", payload, 1)
					}
					t.Logf("MA4780 status=%d transient=%t guard=%t discovery=%d full_puts=%d counted_put_bytes=%d outcome_busy=%t", status, transient, candidate, discovery.Load(), objectPut.Load(), putBytes.Load(), stop)
				})
			}
		}
	}
}
