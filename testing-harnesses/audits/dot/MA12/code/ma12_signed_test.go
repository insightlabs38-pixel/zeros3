//go:build linux

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMA12SignedTiming(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	if err := srv.store.CreateBucket("audit"); err != nil {
		t.Fatal(err)
	}
	for grp := 0; grp < 24; grp++ {
		for i := 0; i < 12; i++ {
			k := fmt.Sprintf("src/group-%02d/%02d.json", grp, i)
			mustPutObject(t, srv.store, "audit", k, []byte("one record"), "application/json", nil)
		}
	}
	mustPutObject(t, srv.store, "audit", "src/résumé + note.json", []byte("example"), "application/json", nil)
	for _, c := range []struct{ name, method, target string }{
		{"head-bucket", http.MethodHead, "/audit"},
		{"head-escaped", http.MethodHead, "/audit/src/r%C3%A9sum%C3%A9%20%2B%20note.json"},
		{"folded-list", http.MethodGet, "/audit?max-keys=17&delimiter=%2F&prefix=src%2F&list-type=2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			req, p, q := mustAuthTestRequest(c.method, c.target, nil)
			req.Header.Set("Content-Type", "application/json")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), &signOpts{extraSignedHeaders: []string{"content-type"}})
			first := httptest.NewRecorder()
			srv.ServeHTTP(first, req.Clone(req.Context()))
			if first.Code != http.StatusOK {
				t.Fatalf("valid signed fixture returned %d", first.Code)
			}
			if c.name == "folded-list" && !strings.Contains(first.Body.String(), "<CommonPrefixes>") {
				t.Fatal("expected native folded listing")
			}
			for i := 0; i < 16; i++ {
				srv.ServeHTTP(httptest.NewRecorder(), req.Clone(req.Context()))
			}
			start := time.Now()
			const samples = 768
			for i := 0; i < samples; i++ {
				rr := httptest.NewRecorder()
				srv.ServeHTTP(rr, req.Clone(req.Context()))
				if rr.Code != http.StatusOK {
					t.Fatalf("expected valid signed handler, got %d", rr.Code)
				}
			}
			t.Logf("SIGNED %s n=%d ns=%.1f", c.name, samples, float64(time.Since(start).Nanoseconds())/samples)
		})
	}
}
