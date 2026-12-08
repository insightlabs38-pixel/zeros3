package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA635WarmRange(t *testing.T) {
	useProductionLayout(t)
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("bench"))
	body := genRandomBytes(635, 512<<10)
	entry := mustPutObject(t, s, "bench", "payload", body, "application/octet-stream", nil)
	s.sealSegments()
	sm, err := s.servedManifest(entry.manifestUUID, entry.manifestSHA256)
	mustOK(t, err)
	if sm.chunkCount() < 2 {
		t.Fatal("multichunk fixture required")
	}
	first := sm.sum(0)
	loc, found := packPrimary(s, s.packSnap(), nil, first, sm.length(0))
	if !found || loc.codec != packCodecRaw || s.packSnap().spanReadable(loc) {
		t.Fatal("fixture first chunk must be packed local raw")
	}
	trace := &packTrace{}
	s.packTrace = trace
	rg := byteRange{71, 262}
	native := func(rg byteRange) (*manifestReader, []byte) {
		r := s.newServedReader(sm, rg)
		got, err := r.next()
		mustOK(t, err)
		if !bytes.Equal(got, body[rg.start:rg.start+int64(len(got))]) {
			t.Fatal("native range bytes differ")
		}
		return r, got
	}
	r, firstMiss := native(rg)
	if r.pr == nil || trace.Runs.Load() != 1 || len(firstMiss) != 192 {
		t.Fatal("cold native range did not verify a real packed run")
	}
	r.close()
	for range 16 {
		r, _ := native(rg)
		r.close()
	}
	beforeRuns := trace.Runs.Load()
	r, _ = native(rg)
	wantLazy := os.Getenv("MA635_LAZY") == "1"
	if (r.pr == nil) != wantLazy || trace.Runs.Load() != beforeRuns {
		t.Fatal("warm native hit used wrong range path")
	}
	r.close()
	boundary := sm.length(0)
	r, _ = native(byteRange{boundary - 29, boundary + 161})
	if r.pr == nil {
		t.Fatal("multi-chunk read lost pack snapshot")
	}
	second, err := r.next()
	mustOK(t, err)
	if !bytes.Equal(second, body[boundary:boundary+162]) {
		t.Fatal("second chunk differs")
	}
	r.close()

	srv, signer := newTestServerAndSignerFor(t, s)
	const path = "/bench/payload"
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Range", "bytes=71-262")
	signTestRequest(t, req, signer, path, "", nil, time.Now(), nil)
	wantRange := fmt.Sprintf("bytes 71-262/%d", len(body))
	serve := func() {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, req)
		if w.Code != 206 || w.Header().Get("Content-Range") != wantRange || !bytes.Equal(w.Body.Bytes(), body[71:263]) {
			t.Fatalf("signed range mismatch: %d %s", w.Code, w.Body.String())
		}
	}
	for range 12 {
		serve()
	}
	remote := httptest.NewServer(srv)
	defer remote.Close()
	rr := doSignedRequest(t, remote.Client(), remote.URL, signer, http.MethodGet, path, nil, map[string]string{"Range": "bytes=71-262"})
	httpBody, err := io.ReadAll(rr.Body)
	mustOK(t, err)
	mustOK(t, rr.Body.Close())
	if rr.StatusCode != 206 || !bytes.Equal(httpBody, body[71:263]) {
		t.Fatal("actual loopback signed range mismatch")
	}

	if os.Getenv("MA635_BENCH") != "1" {
		return
	}
	for _, sample := range []struct {
		name string
		n    int
		fn   func()
	}{
		{"native", 200000, func() { r, _ := native(rg); r.close() }},
		{"signed-handler", 30000, serve},
	} {
		var ns, alloc, objects []int64
		for range 5 {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			for range sample.n {
				sample.fn()
			}
			d := time.Since(start)
			runtime.ReadMemStats(&b)
			ns = append(ns, d.Nanoseconds()/int64(sample.n))
			alloc = append(alloc, int64(b.TotalAlloc-a.TotalAlloc)/int64(sample.n))
			objects = append(objects, int64(b.Mallocs-a.Mallocs)/int64(sample.n))
		}
		slices.Sort(ns)
		slices.Sort(alloc)
		slices.Sort(objects)
		t.Logf("MA635 %s n=%d ns=%v bytes=%v objects=%v", sample.name, sample.n, ns, alloc, objects)
	}
}
