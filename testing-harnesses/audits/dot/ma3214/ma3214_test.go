package main

import (
	"bytes"
	"crypto/md5"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var ma3214Mode atomic.Int32

func ma3214Choose(s *Store, b, k, u string, m, l int) (listPartsPage, error) {
	if ma3214Mode.Load() == 1 {
		return s.ListPartsPage(b, k, u, m, l)
	}
	return s.ma2410StockPage(b, k, u, m, l)
}

func ma3214p95(x []time.Duration) int64 {
	y := slices.Clone(x)
	slices.Sort(y)
	return y[(95*len(y)+99)/100-1].Nanoseconds()
}

type ma3214Sample struct{ elapsed, scheduled time.Duration }

func TestMA3214SignedPartPressure(t *testing.T) {
	srv, signer := newTestServerAndSigner(t)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	client := ts.Client()
	client.Timeout = 8 * time.Second
	mustOK(t, doCreateBucket(t, client, ts.URL, signer, "b"))
	id := doCreateMultipartUpload(t, client, ts.URL, signer, "b", "k")
	_, status, _ := doUploadPart(t, client, ts.URL, signer, "b", "k", id, 1, []byte("stable seed"))
	if status != 200 {
		t.Fatal("part seed", status)
	}
	srv.store.prefixWG.Wait()
	srv.store.mu.Lock()
	parts := srv.store.uploads[id].parts
	seed := parts[1]
	for i := 2; i <= 10000; i++ {
		p := *seed
		p.partNumber = i
		parts[i] = &p
	}
	srv.store.mu.Unlock()
	writePath := "/b/k?partNumber=9000&uploadId=" + id
	readPath := "/b/k?part-number-marker=0&max-parts=32&uploadId=" + id
	for i := 0; i < 3; i++ {
		_, s, _ := doUploadPart(t, client, ts.URL, signer, "b", "k", id, 9000, []byte("warmup"))
		if s != 200 {
			t.Fatal("warm writer", s)
		}
	}
	srv.store.prefixWG.Wait()
	ma3214Mode.Store(0)
	base := doSignedRequest(t, client, ts.URL, signer, http.MethodGet, readPath, nil, nil)
	want, err := io.ReadAll(base.Body)
	base.Body.Close()
	mustOK(t, err)
	var page listPartsResult
	mustOK(t, xml.Unmarshal(want, &page))
	if base.StatusCode != 200 || !page.IsTruncated || page.NextPartNumberMarker != 32 || len(page.Part) != 32 {
		t.Fatal("baseline malformed")
	}
	for i, p := range page.Part {
		if p.PartNumber != i+1 {
			t.Fatal("wrong order")
		}
	}
	reps := 6
	if testing.Short() {
		reps = 2
	}
	take := func(method, path string, body []byte, n int, step time.Duration, start time.Time) ([]ma3214Sample, error) {
		result := make([]ma3214Sample, n)
		for i := range n {
			when := start.Add(time.Duration(i) * step)
			if d := time.Until(when); d > 0 {
				time.Sleep(d)
			}
			before := time.Now()
			actual := body
			if method == http.MethodPut {
				actual = []byte(fmt.Sprintf("%s/%d", body, i%2))
			}
			req := mustSignedRequest(t, signer, method, ts.URL+path, actual)
			resp, e := client.Do(req)
			if e != nil {
				return nil, e
			}
			data, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			finish := time.Now()
			if e != nil || resp.StatusCode != 200 {
				return nil, fmt.Errorf("%s status %d read %v", method, resp.StatusCode, e)
			}
			if method == http.MethodGet && !bytes.Equal(data, want) {
				return nil, fmt.Errorf("non-identical signed LIST body")
			}
			if method == http.MethodPut && strings.Trim(resp.Header.Get("ETag"), "\"") != fmt.Sprintf("%x", md5.Sum(actual)) {
				return nil, fmt.Errorf("signed write ETag differed")
			}
			result[i] = ma3214Sample{finish.Sub(before), finish.Sub(when)}
		}
		return result, nil
	}
	summarize := func(v []ma3214Sample) (int64, int64) {
		elapsed, scheduled := make([]time.Duration, len(v)), make([]time.Duration, len(v))
		for i, s := range v {
			elapsed[i], scheduled[i] = s.elapsed, s.scheduled
		}
		return ma3214p95(elapsed), ma3214p95(scheduled)
	}
	for _, gap := range []time.Duration{9 * time.Millisecond, 3 * time.Millisecond} {
		for r := 0; r < reps; r++ {
			for j := 0; j < 3; j++ {
				arm := (j + r) % 3
				ma3214Mode.Store(int32(arm))
				no := fmt.Sprintf("r%d-%d-%d", r, j, gap)
				type writerResult struct {
					values []ma3214Sample
					err    error
				}
				finished := make(chan writerResult, 1)
				start := time.Now().Add(15 * time.Millisecond)
				go func() {
					w, e := take(http.MethodPut, writePath, []byte(no), 42, 5*time.Millisecond, start.Add(time.Millisecond))
					finished <- writerResult{w, e}
				}()
				rs, re := take(http.MethodGet, readPath, nil, 24, gap, start)
				ws := <-finished
				mustOK(t, re)
				mustOK(t, ws.err)
				srv.store.mu.RLock()
				final := srv.store.uploads[id].parts[9000].etag
				srv.store.mu.RUnlock()
				if final != fmt.Sprintf("%x", md5.Sum([]byte(no+"/1"))) {
					t.Fatal("final part was not replaced")
				}
				rl, rsched := summarize(rs)
				wl, wsched := summarize(ws.values)
				t.Logf("MA3214 interval_ms=%d rep=%d arm=%d lists=%d writes=%d list_client_p95_ns=%d list_scheduled_p95_ns=%d put_client_p95_ns=%d put_scheduled_p95_ns=%d", gap.Milliseconds(), r, arm, len(rs), len(ws.values), rl, rsched, wl, wsched)
			}
		}
	}
}
