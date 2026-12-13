package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type ma2798Want struct {
	Key string
	N   int
	SHA [32]byte
}

func TestMA2798Natural(t *testing.T) {
	dir, src := os.Getenv("MA2793_RELEASE"), os.Getenv("MA2777_ARCHIVES")
	if dir == "" || src == "" {
		t.Skip("natural archive history required")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "expected.json"))
	mustOK(t, e)
	var w []ma2798Want
	mustOK(t, json.Unmarshal(raw, &w))
	if len(w) != 216 {
		t.Fatal("incomplete history", len(w))
	}
	versions := make([]map[string][]byte, 3)
	for i, v := range []string{"7", "8", "9"} {
		versions[i] = ma2755Archive(t, filepath.Join(src, "libarchive-3.8."+v+".tar.gz"))
	}
	data := make([][]byte, len(w))
	for i, x := range w {
		k, v, ok := strings.Cut(x.Key, "#")
		if !ok || len(v) != 1 || v[0] < '0' || v[0] > '2' {
			t.Fatal("invalid source member", x.Key)
		}
		data[i] = versions[v[0]-'0'][k]
		if len(data[i]) != x.N || sha256.Sum256(data[i]) != x.SHA {
			t.Fatal("wrong source member", x.Key)
		}
	}
	s, e := OpenStoreShared(filepath.Join(dir, "store"))
	mustOK(t, e)
	defer s.Close()
	s.SetAuthorityCache(0)
	srv, signer := newTestServerAndSignerFor(t, s)
	for phase, lane := range []string{"range", "whole"} {
		var wall, cpu time.Duration
		var size int
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		for i, x := range w {
			req, p, q := mustAuthTestRequest("GET", "/b/"+strings.ReplaceAll(x.Key, "#", "%23"), nil)
			expected, status := data[i], http.StatusOK
			if lane == "range" {
				from := len(expected) / 3
				to := min(from+4096, len(expected))
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, to-1))
				expected, status = expected[from:to], http.StatusPartialContent
			}
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			rec := httptest.NewRecorder()
			c, t0 := df72CPU(), time.Now()
			srv.ServeHTTP(rec, req)
			wall += time.Since(t0)
			cpu += df72CPU() - c
			if rec.Code != status || !bytes.Equal(rec.Body.Bytes(), expected) {
				t.Fatal("authentic signed response differs", x.Key, lane, rec.Code)
			}
			size += len(expected)
		}
		runtime.ReadMemStats(&b)
		t.Logf("MA2798 shape=natural arm=%s budget=%s pair=%s phase=%d requests=%d bytes=%d wall=%d cpu=%d alloc=%d", os.Getenv("MA2798_MODE"), os.Getenv("ZEROS3_CHUNK_CACHE_MIB"), os.Getenv("MA2798_PAIR"), phase, len(w), size, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}
