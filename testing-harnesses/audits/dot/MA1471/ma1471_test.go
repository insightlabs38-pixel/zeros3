package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1471ParallelValidPresetMisses(t *testing.T) {
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "16")
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("preset"))
	objs := df47SmallObjects(512)
	for i := 0; i < len(objs); i++ {
		k := fmt.Sprintf("o%03d", i)
		_, e = s.PutObject("preset", k, objs[k], "application/json", nil)
		mustOK(t, e)
	}
	s.sealSegments()
	mustOK(t, s.Close())
	_, e = repackStore(root, repackOptions{Compress: true, Recompress: true, MaxLivePercent: 100, TargetBytes: 64 << 20})
	mustOK(t, e)
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	srv, signer := newTestServerAndSignerFor(t, s)
	paths := map[string]bool{}
	for _, p := range s.packSnap().packs {
		if p.presetDict {
			paths[p.path] = true
		}
	}
	if len(paths) != 1 {
		t.Fatal("require one shared native preset", len(paths))
	}
	purge := func() {
		packDicts.Lock()
		for p := range packDicts.m {
			if paths[p.path] {
				delete(packDicts.m, p)
			}
		}
		packDicts.order = slices.DeleteFunc(packDicts.order, func(p packDictKey) bool { return paths[p.path] })
		packDicts.Unlock()
	}
	defer purge()
	defer func() { ma1471Shared = false; ma1471Load = nil; ma1471DictRead = nil; ma1471ParsedManifest = nil }()
	request := func(k string) *http.Request {
		uri := "/preset/" + k
		req := httptest.NewRequest("GET", uri, nil)
		signTestRequest(t, req, signer, uri, "", nil, time.Now(), nil)
		return req
	}
	serve := func(req *http.Request, want []byte) bool {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, req.Clone(req.Context()))
		return w.Code == http.StatusOK && bytes.Equal(w.Body.Bytes(), want)
	}
	var keys []string
	for _, id := range []int{0, 19, 39, 64, 101, 123, 166, 199, 255, 377, 420, 511} {
		k := fmt.Sprintf("o%03d", id)
		req := request(k)
		if !serve(req, objs[k]) {
			t.Fatal("valid warmup returned wrong bytes")
		}
		purge()
		calls := 0
		ma1471Load = func() { calls++ }
		if !serve(req, objs[k]) {
			t.Fatal("valid cold GET returned wrong bytes")
		}
		ma1471Load = nil
		if calls == 1 {
			keys = append(keys, k)
		}
	}
	if len(keys) < 8 {
		t.Fatal("too few stock charged GETs", len(keys))
	}
	for _, n := range []int{1, 4, 8, 16} {
		for _, delay := range []time.Duration{0, 1 * time.Millisecond} {
			for p := 0; p < 5; p++ {
				for j := 0; j < 2; j++ {
					arm := (p + j) % 2
					ma1471Shared = arm == 1
					var reqs []*http.Request
					var bodies [][]byte
					for i := range n {
						k := keys[i%len(keys)]
						reqs = append(reqs, request(k))
						bodies = append(bodies, objs[k])
					}
					var reads, indexBytes, dictBytes, parses atomic.Int64
					ma1471Load = func() {
						reads.Add(1)
						if delay != 0 {
							time.Sleep(delay)
						}
					}
					ma1471DictRead = func(part, n int) {
						if part == 0 {
							indexBytes.Add(int64(n))
						} else {
							dictBytes.Add(int64(n))
						}
					}
					ma1471ParsedManifest = func() { parses.Add(1) }
					purge()
					var ready, done sync.WaitGroup
					ready.Add(n)
					done.Add(n)
					gate := make(chan struct{})
					var failed atomic.Bool
					for i := range n {
						go func(id int) {
							defer done.Done()
							ready.Done()
							<-gate
							if !serve(reqs[id], bodies[id]) {
								failed.Store(true)
							}
						}(i)
					}
					ready.Wait()
					start := time.Now()
					close(gate)
					done.Wait()
					elapsed := time.Since(start)
					ma1471Load = nil
					ma1471DictRead = nil
					ma1471ParsedManifest = nil
					if failed.Load() || parses.Load() != 0 || reads.Load() < 1 || arm == 1 && reads.Load() != 1 {
						t.Fatalf("read control failed arm=%d clients=%d loads=%d parse=%d", arm, n, reads.Load(), parses.Load())
					}
					t.Logf("MA1471 pair=%d arm=%d n=%d delay=%d reads=%d index_bytes=%d dict_bytes=%d ns=%d",
						p, arm, n, delay.Nanoseconds(), reads.Load(), indexBytes.Load(), dictBytes.Load(), elapsed.Nanoseconds())
				}
			}
		}
	}
}
