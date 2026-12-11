package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1642AbortRetiresPrefixWork(t *testing.T) {
	body := df78Body("novel", 41844, 16<<20)
	for _, optimized := range []bool{false, true} {
		t.Run(fmt.Sprint(optimized), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() { s.Close(); ma1642BeforeRead = nil; ma1642Experiment = false }()
			ma1642Experiment = optimized
			mustOK(t, s.CreateBucket("b"))
			keep := []byte("unchanged object bytes")
			_, e = s.PutObject("b", "keep", keep, "application/octet-stream", nil)
			mustOK(t, e)
			start, allow := make(chan struct{}), make(chan struct{})
			var reads atomic.Int64
			var stop sync.Once
			resume := func() { stop.Do(func() { close(allow) }) }
			defer resume()
			ma1642BeforeRead = func() {
				if reads.Add(1) == 1 {
					close(start)
					<-allow
				}
			}
			h, signer := newTestServerAndSignerFor(t, s)
			ts := httptest.NewServer(h)
			id, e := s.CreateMultipartUpload("b", "upload", "application/octet-stream", nil)
			mustOK(t, e)
			fb10UploadPartHTTP(t, ts, signer, "upload", id, 1, body, nil)
			ts.Close()
			select {
			case <-start:
			case <-time.After(7 * time.Second):
				t.Fatal("background did not reach first read")
			}
			s.mu.Lock()
			up, e := s.lookupUploadLocked("b", "upload", id)
			if e != nil || up.prefix == nil || !up.prefix.running {
				s.mu.Unlock()
				t.Fatal("no live prefix task", e)
			}
			done := up.prefix.done
			expected := len(up.parts[1].chunks)
			s.mu.Unlock()
			uri, args := "/b/upload", url.Values{"uploadId": {id}}.Encode()
			q := httptest.NewRequest(http.MethodDelete, uri+"?"+args, nil)
			signTestRequest(t, q, signer, uri, args, nil, time.Now(), nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, q)
			if w.Code != http.StatusNoContent {
				t.Fatal("signed abort", w.Code, w.Body.String())
			}
			resume()
			select {
			case <-done:
			case <-time.After(7 * time.Second):
				t.Fatal("background did not finish")
			}
			if optimized && reads.Load() != 1 || !optimized && reads.Load() != int64(expected) {
				t.Fatal("unexpected prefix read count", reads.Load(), expected)
			}
			mustOK(t, s.Close())
			s, e = OpenStore(dir)
			mustOK(t, e)
			h, signer = newTestServerAndSignerFor(t, s)
			rq := httptest.NewRequest(http.MethodGet, "/b/keep", nil)
			signTestRequest(t, rq, signer, "/b/keep", "", nil, time.Now(), nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, rq)
			if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), keep) {
				t.Fatal("other object changed")
			}
			t.Logf("MA1642 proof candidate=%v part_refs=%d prefix_reads=%d exact_signed_survivors=1", optimized, expected, reads.Load())
		})
	}
}
