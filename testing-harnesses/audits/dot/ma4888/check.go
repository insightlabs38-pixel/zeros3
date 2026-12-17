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
	"syscall"
	"testing"
	"time"
)

type ma4888Repeat struct {
	block     []byte
	remaining int64
	at        int
}

func (r *ma4888Repeat) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	n := int(min(int64(len(p)), r.remaining))
	for done := 0; done < n; {
		copied := copy(p[done:n], r.block[r.at:])
		done += copied
		r.at = (r.at + copied) % len(r.block)
	}
	r.remaining -= int64(n)
	return n, nil
}

func ma4888CPU(t *testing.T) int64 {
	t.Helper()
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4888KnownLengthSizing(t *testing.T) {
	previous := digitSizingMA4888.Load()
	defer digitSizingMA4888.Store(previous)
	srv, _, cfg, cleanup := newSnapshotTestServer(t, "b")
	defer cleanup()
	server := httptest.NewUnstartedServer(srv)
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	cfg.Endpoint, cfg.HTTPClient = server.URL, server.Client()
	s := srv.store
	for i, size := range []int64{192 << 20, 704 << 20} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			key := fmt.Sprintf("digits/é<&/%d", i)
			pattern := genRandomBytes(20033+int64(i)*991, (64<<10)+int(size>>10))
			func() {
				defer s.beginOp()()
				p, e := s.ingestStream(&ma4888Repeat{block: pattern, remaining: size}, true, ingestOptions{size: size, overlapFlush: true})
				mustOK(t, e)
				_, e = s.commitIngested("b", key, p, "application/octet-stream", map[string]string{"info": "é\u2028<>\n\t"}, putCondition{})
				mustOK(t, e)
			}()
			path := zeros3SyncObjectPath + "?" + (url.Values{"bucket": {"b"}, "key": {key}}).Encode()
			digitSizingMA4888.Store(false)
			r, body, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
			mustOK(t, e)
			n := len(body)
			want := sha256.Sum256(body)
			var item syncObjectDescriptor
			mustOK(t, json.Unmarshal(body, &item))
			if len(item.Chunks) < 1024 || r.StatusCode != 200 || r.ProtoMajor != 2 || r.ContentLength != int64(n) {
				t.Fatal("wide route not active")
			}
			t.Logf("MA4888 fixture=%d refs=%d wire=%d", size, len(item.Chunks), n)
			for round := range 6 {
				for k := range 3 {
					arm := (k + round) % 3
					digitSizingMA4888.Store(arm == 1)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					base := digitSizingWritesMA4888.Load()
					cpu, start := ma4888CPU(t), time.Now()
					r, data, e := cfg.signAndDo(t.Context(), http.MethodGet, path, nil, nil)
					wall := time.Since(start).Nanoseconds()
					cpu = ma4888CPU(t) - cpu
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if r.StatusCode != 200 || r.ProtoMajor != 2 || r.ContentLength != int64(n) || sha256.Sum256(data) != want {
						t.Fatal("wire changed")
					}
					activate := int64(0)
					if arm == 1 {
						activate = 1
					}
					if digitSizingWritesMA4888.Load()-base != activate {
						t.Fatal("wrong sizing path")
					}
					t.Logf("MA4888 size=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d", size, round, arm, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
