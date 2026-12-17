package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMA4650IndividualAndBundleRetry(t *testing.T) {
	r := newDF22Remote(t)
	for _, c := range []struct {
		name  string
		kind  byte
		below int64
	}{
		{"individual", 1, 0}, {"bundle", 2, 2 << 20},
	} {
		t.Run(c.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root, _ := df38Setup(t, r, "ma4650/"+c.name, 6, c.below)
			entries, e := imageRemoteInventory(root)
			must(e)
			var target string
			var o *imageObject
			for key, obj := range entries {
				if obj.entry.Kind == c.kind {
					target, o = key, obj
					break
				}
			}
			if o == nil || o.entry.Size < 128 {
				t.Fatal("fixture did not produce expected signed object", c.name)
			}
			var attempts atomic.Int32
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				if q.Method == http.MethodGet && strings.HasSuffix(q.URL.Path, "/"+target) && attempts.Add(1) == 1 {
					df119Relay(w, q, r.url, func(h http.Header, b []byte) []byte {
						// Keep the real declared length; stream must restart after the short first body.
						return b[:len(b)/2]
					})
					return
				}
				df38Forward(w, q, r.url)
			}))
			defer proxy.Close()
			cfg, e := readRemoteConfig(root)
			must(e)
			cfg.Endpoint = proxy.URL
			client := newRemoteStore(cfg)
			defer client.close()
			now := client.snapshot()
			must(verifyRemoteObject(t.Context(), client, target, o))
			after := client.snapshot()
			if attempts.Load() != 2 || after.Retries-now.Retries != 1 || after.Gets-now.Gets != 1 || after.GetBytes-now.GetBytes != o.entry.Size {
				t.Fatal("short response did not run the exact retry/proof path", c.name, attempts.Load(), now, after)
			}
			t.Logf("MA4650 kind=%s full_verified=%d attempts=%d retries=%d", c.name, o.entry.Size, attempts.Load(), after.Retries-now.Retries)
		})
	}
}
