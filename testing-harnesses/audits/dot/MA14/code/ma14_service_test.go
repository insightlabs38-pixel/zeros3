package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Measure the whole native signed list response, with a synthetic in-memory
// multipart namespace injected into a properly initialized scratch store.
func BenchmarkMA14Service(b *testing.B) {
	store, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { store.Close() })
	if err := store.CreateBucket("audit"); err != nil {
		b.Fatal(err)
	}
	uploads := ma14Uploads(12000).uploads
	_, parts := ma14Parts(10000, 7919)
	uploads["upload"] = parts
	store.mu.Lock()
	store.uploads = uploads
	store.mu.Unlock()
	creds := Credentials{AccessKeyID: "MA14LOCALCREDENTIAL", SecretAccessKey: "MA14-scratch-auth-not-a-live-credential"}
	s := NewServer(store, creds, "us-east-1")
	for _, tc := range []struct{ name, url, expected string }{
		{"parts-first", "/audit/object?uploadId=upload&max-parts=40&part-number-marker=128", "<PartNumber>129</PartNumber>"},
		{"parts-late", "/audit/object?uploadId=upload&max-parts=20&part-number-marker=9900", "<PartNumber>9901</PartNumber>"},
		{"groups-first", "/audit?uploads&prefix=prefix%2Fg&delimiter=%2F&max-uploads=100", "<CommonPrefixes>"},
		{"groups-late", "/audit?uploads&prefix=prefix%2Fg&delimiter=%2F&key-marker=prefix%2Fg0280%2Fname%20005610&upload-id-marker=00011222&max-uploads=100", "<CommonPrefixes>"},
	} {
		r := httptest.NewRequest(http.MethodGet, tc.url, nil)
		if err := signSigV4Request(r, creds, "us-east-1", emptySHA256Hex, time.Now()); err != nil {
			b.Fatal(err)
		}
		first := httptest.NewRecorder()
		s.ServeHTTP(first, r)
		if first.Code != 200 || !strings.Contains(first.Body.String(), tc.expected) {
			b.Fatalf("valid signed list %s returned %d without %q", tc.name, first.Code, tc.expected)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := httptest.NewRecorder()
				s.ServeHTTP(w, r)
				ma14Status = w.Code
			}
			if ma14Status != 200 {
				b.Fatal(ma14Status)
			}
		})
	}
}
