package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA3314SignedCurrentIngest(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Fatal("needs two processors to observe pipeline")
	}
	defer ma3314Trial.Store(false)
	for _, name := range []string{"amd64", "i386", "arm64", "curl"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(os.Getenv("MA3314_IMG"), name+".img")
			if name == "curl" {
				path = os.Getenv("MA3314_CURL")
			}
			body, e := os.ReadFile(path)
			mustOK(t, e)
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			api, sign := newTestServerAndSignerFor(t, s)
			front := httptest.NewServer(api)
			defer front.Close()
			etag := fmt.Sprintf("%x", md5.Sum(body))
			ma3314Trial.Store(false)
			want := make([][32]byte, 0)
			for rest := body; len(rest) > 0; {
				n := findCDCBoundary(rest)
				want = append(want, sha256.Sum256(rest[:n]))
				rest = rest[n:]
			}
			put := func(key string) (time.Duration, int64) {
				url := front.URL + "/b/" + key
				req := mustSignedRequest(t, sign, "PUT", url, body)
				p0 := ma3314PipeStarts.Load()
				now := time.Now()
				res, e := front.Client().Do(req)
				mustOK(t, e)
				_, e = io.Copy(io.Discard, res.Body)
				res.Body.Close()
				mustOK(t, e)
				dt := time.Since(now)
				if res.StatusCode != http.StatusOK || strings.Trim(res.Header.Get("ETag"), "\"") != etag {
					t.Fatal("wrong signed PUT", res.StatusCode, res.Header.Get("ETag"))
				}
				_, m, e := s.headServed("b", key)
				mustOK(t, e)
				if m.chunkCount() != len(want) {
					t.Fatal("unexpected chunk count", m.chunkCount(), len(want))
				}
				for i, w := range want {
					if m.sum(i) != w {
						t.Fatal("identities differ", i)
					}
				}
				return dt, ma3314PipeStarts.Load() - p0
			}
			_, _ = put("warmup")
			rounds := 3
			if os.Getenv("MA3314_CHECK_ONLY") == "1" {
				rounds = 1
			}
			for r := range rounds {
				for arm := range 3 {
					ma3314Trial.Store(arm == 1)
					runtime.GC()
					key := fmt.Sprintf("image-%d-%d", r, arm)
					dur, pipe := put(key)
					req := mustSignedRequest(t, sign, "GET", front.URL+"/b/"+key, nil)
					ans, e := front.Client().Do(req)
					mustOK(t, e)
					read, e := io.ReadAll(ans.Body)
					ans.Body.Close()
					mustOK(t, e)
					if ans.StatusCode != http.StatusOK || !bytes.Equal(read, body) {
						t.Fatal("wrong signed GET", ans.StatusCode, len(read))
					}
					t.Logf("MA3314 exact name=%s bytes=%d round=%d arm=%d chunks=%d ns=%d pipe=%d", name, len(body), r, arm, len(want), dur.Nanoseconds(), pipe)
				}
			}
		})
	}
}
