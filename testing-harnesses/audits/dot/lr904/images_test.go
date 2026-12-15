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

func TestLR904SignedImageControls(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Fatal("needs two processors to observe pipeline")
	}
	defer ma3320Mode.Store(0)
	for _, name := range []string{"ext4.raw", "ext4.gz", "squashfs.raw", "squashfs.gz"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(os.Getenv("LR904_IMG"), name)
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
			ma3320Mode.Store(0)
			want := make([][32]byte, 0)
			for rest := body; len(rest) > 0; {
				n := findCDCBoundary(rest)
				want = append(want, sha256.Sum256(rest[:n]))
				rest = rest[n:]
			}
			put := func(key string) (time.Duration, int64) {
				url := front.URL + "/b/" + key
				req := mustSignedRequest(t, sign, "PUT", url, body)
				p0 := ma3320PipeStarts.Load()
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
				return dt, ma3320PipeStarts.Load() - p0
			}
			_, _ = put("warmup")
			rounds := 3
			if os.Getenv("LR904_CHECK_ONLY") == "1" {
				rounds = 1
			}
			for r := range rounds {
				for arm := range 4 {
					ma3320Mode.Store([]int64{0, 2, 4, 0}[arm])
					runtime.GC()
					key := fmt.Sprintf("image-%d-%d", r, arm)
					g0 := ma3320Selected.Load()
					dur, pipe := put(key)
					gated := ma3320Selected.Load() - g0
					req := mustSignedRequest(t, sign, "GET", front.URL+"/b/"+key, nil)
					ans, e := front.Client().Do(req)
					mustOK(t, e)
					checker:=&lr904ExactWrite{remaining:body}
                    _, e = io.Copy(checker,ans.Body)
                    ans.Body.Close()
                    mustOK(t,e)
                    if ans.StatusCode!=http.StatusOK || len(checker.remaining)!=0 {
                        t.Fatal("wrong signed GET",ans.StatusCode,len(checker.remaining))
                    }
                    if pipe!=1{t.Fatal("missing real ingest pipeline",pipe)}
					t.Logf("LR904 exact name=%s bytes=%d round=%d arm=%d chunks=%d ns=%d pipe=%d gated=%d", name, len(body), r, arm, len(want), dur.Nanoseconds(), pipe, gated)
				}
			}
		})
	}
}

type lr904ExactWrite struct{remaining []byte}
func (v *lr904ExactWrite) Write(b []byte)(int,error){
    if len(b)>len(v.remaining)||!bytes.Equal(b,v.remaining[:len(b)]){
        return 0,fmt.Errorf("signed image bytes differ")
    }
    v.remaining=v.remaining[len(b):]
    return len(b),nil
}
