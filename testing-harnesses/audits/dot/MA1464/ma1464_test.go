package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA1464SignedCompactWarmShape(t *testing.T) {
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "16")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("probe-bucket"))
	srv, signer := newTestServerAndSignerFor(t, s)
	defer func() { ma1464Mode = 0; ma1464Miss = nil }()
	cases := []struct {
		name       string
		size       int
		method     string
		start, end int
		rich       bool
	}{
		{"whole-small", 3072, "GET", 0, 0, false},
		{"range-small", 3072, "GET", 512, 2047, false},
		{"head-small", 3072, "HEAD", 0, 0, false},
		{"whole-metadata", 3072, "GET", 0, 0, true},
		{"range-wide", 384 << 10, "GET", 900, 4999, false},
	}
	for k, g := range cases {
		b := df72Text(100+k, g.size)
		var meta map[string]string
		if g.rich {
			meta = map[string]string{}
			for j := 0; j < 16; j++ {
				meta[fmt.Sprintf("field-%02d", j)] = strings.Repeat("text", 7)
			}
		}
		_, e = s.PutObject("probe-bucket", g.name, b, "text/plain", meta)
		mustOK(t, e)
		path := "/probe-bucket/" + g.name
		req := httptest.NewRequest(g.method, path, nil)
		code, want := http.StatusOK, b
		if g.end > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", g.start, g.end))
			code, want = http.StatusPartialContent, b[g.start:g.end+1]
		}
		signTestRequest(t, req, signer, path, "", nil, time.Now(), nil)
		if g.method == "HEAD" {
			want = nil
		}
		for pair := 0; pair < 7; pair++ {
			for j := 0; j < 4; j++ {
				arm := (pair + j) % 4
				ma1464Mode = arm
				misses, ones := 0, 0
				ma1464Miss = func(n int) {
					misses++
					if n == 1 {
						ones++
					}
				}
				s.mcache.purge()
				warm := httptest.NewRecorder()
				srv.ServeHTTP(warm, req.Clone(req.Context()))
				if warm.Code != code || !bytes.Equal(warm.Body.Bytes(), want) || misses != 1 {
					t.Fatal("did not prime exactly one native parsed manifest", g.name, arm, misses, warm.Code)
				}
				misses, ones = 0, 0
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				const n = 120
				for range n {
					w := httptest.NewRecorder()
					srv.ServeHTTP(w, req.Clone(req.Context()))
					if w.Code != code || !bytes.Equal(w.Body.Bytes(), want) || w.Header().Get("Content-Type") != "text/plain" {
						t.Fatalf("valid %s replay differs arm=%d code=%d body bytes=%d", g.name, arm, w.Code, w.Body.Len())
					}
					if g.rich && w.Header().Get("X-Amz-Meta-Field-00") != strings.Repeat("text", 7) {
						t.Fatal("metadata changed")
					}
				}
				if misses != 0 {
					t.Fatal("timed request missed the native cache", g.name, misses)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				t.Logf("MA1464 timed cohort=%s pair=%d arm=%d misses=%d one=%d ns=%d alloc=%d count=%d", g.name, pair, arm, misses, ones, elapsed.Nanoseconds()/n, (post.TotalAlloc-pre.TotalAlloc)/n, (post.Mallocs-pre.Mallocs)/n)
			}
		}
	}
}
