package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA1507SignedOffloadedRanges(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	objs := map[string][]byte{"release-a": b5Text(15073, 3<<20), "release-b": b5Text(15077, 1<<20)}
	origin := newDF22Remote(t)
	dir := df23Native(t, objs)
	s := df23Offload(t, dir, origin, "")
	defer s.Close()
	found := 0
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 {
			found++
		}
	}
	if found == 0 {
		t.Fatal("test did not offload a native indexed pack")
	}
	r, e := remoteStoreFor(s.root)
	mustOK(t, e)
	srv, signer := newTestServerAndSignerFor(t, s)
	reqs := make([]*http.Request, 64)
	want := make([][]byte, 64)
	keys := []string{"release-a", "release-b"}
	for i := range reqs {
		k := keys[i%2]
		data := objs[k]
		width := 4096
		if i%7 == 1 {
			width = 16384
		}
		at := (i * 60103) % (len(data) - width)
		uri := "/b/" + k
		req := httptest.NewRequest("GET", uri, nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+width-1))
		signTestRequest(t, req, signer, uri, "", nil, time.Now(), nil)
		reqs[i], want[i] = req, data[at:at+width]
	}
	before := r.stats.Gets.Load()
	for pair := range 3 {
		var failed atomic.Bool
		var done sync.WaitGroup
		const workers = 8
		for w := range workers {
			done.Add(1)
			go func() {
				defer done.Done()
				for i := w; i < len(reqs); i += workers {
					got := httptest.NewRecorder()
					req := reqs[i]
					srv.ServeHTTP(got, req.Clone(req.Context()))
					if got.Code != http.StatusPartialContent || !bytes.Equal(got.Body.Bytes(), want[i]) {
						failed.Store(true)
					}
				}
			}()
		}
		done.Wait()
		if failed.Load() {
			t.Fatal("signed native remote response differs", pair)
		}
		after := r.stats.Gets.Load()
		t.Logf("MA1507 exact offloaded_packs=%d signed=%d pair=%d payload_GETs=%d", found, len(reqs), pair, after-before)
		before = after
	}
}
