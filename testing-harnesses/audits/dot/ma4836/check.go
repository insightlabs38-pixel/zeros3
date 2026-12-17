package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"testing"
	"time"
)

var ma4824BodySink []byte

func TestMA4836SignedShowBody(t *testing.T) {
	old := serveCanonicalRowsMA4836
	defer func() { serveCanonicalRowsMA4836 = old; ma4824BodySink = nil }()
	for _, pages := range []bool{false, true} {
		t.Run(fmt.Sprintf("pages=%v", pages), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			s := srv.store
			if pages {
				mustOK(t, s.enableSnapshotPages())
			}
			_, err := s.PutObject("b", "seed", []byte("fixture sample"), "text/plain", nil)
			mustOK(t, err)
			seed, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			if len(seed) != 1 {
				t.Fatal("missing seed")
			}
			for _, n := range []int{0, 64, 24000} {
				es := make([]snapshotEntryV1, n)
				for i := range es {
					es[i] = seed[0]
					es[i].Key = fmt.Sprintf("p/%09d-é<&\\\"q", i)
				}
				id := newUUIDv7()
				mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
					CreatedAt: time.Unix(1712340000, 4).UTC(), SourceBucket: "b", SourcePrefix: "p", Entries: es}))
				path := zeros3SnapshotShowPath + "?" + (url.Values{"id": {id}, "entries": {"1"}}).Encode()
				var expected [32]byte
				var canonBytes int
				for round := range 3 {
					for j := range 3 {
						arm := (round + j) % 3
						serveCanonicalRowsMA4836 = arm == 1
						ma4824BodySink = nil
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						rsp, body, err := cfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
						timeNS := time.Since(start).Nanoseconds()
						if err != nil || rsp.StatusCode != 200 || rsp.Header.Get("Content-Type") != "application/json" {
							t.Fatalf("signed response %v %v", rsp, err)
						}
						ma4824BodySink = body
						runtime.ReadMemStats(&b)
						sig := sha256.Sum256(body)
						if expected == [32]byte{} {
							expected, canonBytes = sig, len(body)
							var decoded snapshotShowResponse
							mustOK(t, json.Unmarshal(body, &decoded))
							if decoded.SnapshotID != id || len(decoded.Entries) != n {
								t.Fatalf("bad baseline snapshot %s / %d", decoded.SnapshotID, len(decoded.Entries))
							}
						}
						if len(body) != canonBytes || sig != expected {
							t.Fatalf("signed body changed bytes n=%d arm=%d", n, arm)
						}
						if n >= snapshotShowBoundedRows {
							want := int64(-1)
							if arm == 1 && pages {
								want = int64(len(body))
							}
							if rsp.ContentLength != want {
								t.Fatalf("wrong wire length n=%d arm=%d: got=%d want=%d", n, arm, rsp.ContentLength, want)
							}
						}
						t.Logf("MA4836 paged=%t n=%d round=%d arm=%d wire=%d declared=%d process_alloc=%d ns=%d sha=%x",
							pages, n, round, arm, len(body), rsp.ContentLength, b.TotalAlloc-a.TotalAlloc, timeNS, sig)
					}
				}
				if n == 24000 {
					serveCanonicalRowsMA4836 = true
					partial, err := cfg.signAndDoStream(t.Context(), http.MethodGet, path, nil, nil)
					if err != nil || partial.StatusCode != http.StatusOK {
						t.Fatalf("could not start partial read: %v", err)
					}
					var prefix [333]byte
					_, err = io.ReadFull(partial.Body, prefix[:])
					_ = partial.Body.Close()
					mustOK(t, err)
					tls := httptest.NewTLSServer(srv)
					defer tls.Close()
					tlsCfg := cfg
					tlsCfg.Endpoint, tlsCfg.HTTPClient = tls.URL, tls.Client()
					for _, choice := range []bool{false, true} {
						serveCanonicalRowsMA4836 = choice
						rsp, body, err := tlsCfg.signAndDoLimit(t.Context(), http.MethodGet, path, nil, nil, 4*maxSnapshotPayload)
						if err != nil || rsp.StatusCode != http.StatusOK || sha256.Sum256(body) != expected {
							t.Fatalf("signed TLS inventory after early close: choice=%v err=%v", choice, err)
						}
					}
				}
			}
		})
	}
}
