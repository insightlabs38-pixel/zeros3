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
	"strings"
	"sync"
	"testing"
	"time"
)

type ma2793Want struct {
	Key string
	N   int
	SHA [32]byte
}
type ma2793Row struct {
	Pack            int32
	Offset          int64
	Stored, Logical uint32
	Codec           byte
	Key             string
}
type ma2793Req struct {
	Num         int
	Lane        string
	BodyBytes   int
	Reads, Runs int64
	Recs        []ma2793Row
}

func TestMA2793RealArchivePlacement(t *testing.T) {
	dir, src := os.Getenv("MA2793_RELEASE"), os.Getenv("MA2777_ARCHIVES")
	if dir == "" || src == "" {
		t.Skip("native archive history fixture only")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "expected.json"))
	mustOK(t, e)
	var want []ma2793Want
	mustOK(t, json.Unmarshal(raw, &want))
	if len(want) < 216 {
		t.Fatal("need the actual 3-version cohort")
	}
	// Reuse the identical untouched archive member decoder from MA2755.
	versions := make([]map[string][]byte, 3)
	for i, v := range []string{"7", "8", "9"} {
		for k, b := range ma2755Archive(t, filepath.Join(src, "libarchive-3.8."+v+".tar.gz")) {
			if versions[i] == nil {
				versions[i] = map[string][]byte{}
			}
			versions[i][k] = b
		}
	}
	old := authPrefetch
	authPrefetch = false
	defer func() { authPrefetch = old }()
	s, e := OpenStoreShared(filepath.Join(dir, "store"))
	mustOK(t, e)
	defer s.Close()
	s.SetAuthorityCache(0)
	if s.ccache.enabled() {
		t.Fatal("disable shared body cache for physical trace")
	}
	srv, signer := newTestServerAndSignerFor(t, s)
	tr := new(packTrace)
	s.packTrace = tr
	var mu sync.Mutex
	var rows []ma2793Row
	tr.OnRecord = func(sum *[32]byte, p int32, o int64, stored, logical uint32, codec byte, _, _ int64) {
		mu.Lock()
		defer mu.Unlock()
		rows = append(rows, ma2793Row{p, o, stored, logical, codec, fmt.Sprintf("%x", sum)})
	}
	out := make([]ma2793Req, 0, 2*len(want))
	for i, row := range want {
		k, v, ok := strings.Cut(row.Key, "#")
		if !ok || len(v) != 1 || v[0] < '0' || v[0] > '2' {
			t.Fatal("unexpected archive input key", row.Key)
		}
		data := versions[v[0]-'0'][k]
		if len(data) != row.N || sha256.Sum256(data) != row.SHA {
			t.Fatal("mismatched original release member", row.Key)
		}
		for _, lane := range []string{"range", "whole"} {
			req, a, b := mustAuthTestRequest("GET", "/b/"+strings.ReplaceAll(row.Key, "#", "%23"), nil)
			expected, status := data, http.StatusOK
			if lane == "range" {
				at := len(data) / 3
				end := min(at+4096, len(data))
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, end-1))
				expected, status = data[at:end], http.StatusPartialContent
			}
			signTestRequest(t, req, signer, a, b, nil, time.Now(), nil)
			r0, n0 := tr.ReadAts.Load(), tr.Runs.Load()
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != status || !bytes.Equal(rec.Body.Bytes(), expected) {
				t.Fatalf("archive signed %d %s %d != %d", i, lane, rec.Code, status)
			}
			mu.Lock()
			out = append(out, ma2793Req{i, lane, len(expected), tr.ReadAts.Load() - r0, tr.Runs.Load() - n0, rows})
			rows = nil
			mu.Unlock()
		}
	}
	b, e := json.Marshal(out)
	mustOK(t, e)
	p := os.Getenv("MA2793_TRACE")
	if p == "" {
		t.Fatal("trace destination is required")
	}
	mustOK(t, os.WriteFile(p, b, 0600))
	t.Logf("MA2793 exact native signed archive reads=%d", len(out))
}
