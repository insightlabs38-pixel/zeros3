package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http/httptest"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type ma3295Event struct{ wait, hold time.Duration }

func ma3295P95(x []time.Duration) time.Duration {
	a := append([]time.Duration{}, x...)
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	return a[(95*len(a)+99)/100-1]
}

func TestMA3295AdmissionAttribution(t *testing.T) {
	for _, every := range []int{7, 1} {
		for _, arm := range []int{0, 1, 2, 3, 4} {
			t.Run(fmt.Sprintf("density%d/arm%d", every, arm), func(t *testing.T) {
				ma3278Detach.Store(arm == 1 || arm == 2)
				ma3285ExactReserve.Store(arm == 2)
				defer ma3278Detach.Store(false)
				defer ma3285ExactReserve.Store(false)
				s := ma3247Shape(t, 1, 1, 0, false)
				s.mu.Lock()
				var seed *multipartPart
				roots := 0
				for _, u := range s.uploads {
					roots += len(u.parts)
					if u.parts[1] != nil {
						seed = u.parts[1]
					}
				}
				if seed == nil {
					s.mu.Unlock()
					t.Fatal("missing verified part")
				}
				for i := range 32768 {
					k := fmt.Sprintf("ma3287/%08d", i)
					row := &multipartUpload{bucket: "b", key: k, uploadID: k, parts: map[int]*multipartPart{}}
					if i%every == 0 {
						row.parts[1] = seed
						roots++
					}
					s.uploads[k] = row
				}
				s.mu.Unlock()
				api, sign := newTestServerAndSignerFor(t, s)
				front := httptest.NewServer(api)
				defer front.Close()
				c := front.Client()
				c.Timeout = 5 * time.Second
				up := doCreateMultipartUpload(t, c, front.URL, sign, "b", "writer")
				var lock sync.Mutex
				var admission, writers, captures []ma3295Event
				onSocket := func(current *Store, kind string, wait, hold time.Duration) {
					if current != s {
						return
					}
					lock.Lock()
					defer lock.Unlock()
					if kind == "writer" {
						writers = append(writers, ma3295Event{wait, hold})
					} else if kind == "preflight" {
						admission = append(admission, ma3295Event{wait, hold})
					} else {
						captures = append(captures, ma3295Event{wait, hold})
					}
				}
				ma3287Socket.Store(&onSocket)
				defer ma3287Socket.Store(nil)

				scans := 5
				if arm == 4 {
					scans = 0
				}
				var gc0, gc1 runtime.MemStats
				runtime.ReadMemStats(&gc0)
				due := time.Now().Add(6 * time.Millisecond)
				marks := make(chan error, 1)
				go func() {
					if scans > 0 {
						time.Sleep(time.Until(due))
					}
					for range scans {
						got, e := s.reachabilityScanOpts(reachOpts{snapRoots: true, dependencies: true})
						if e != nil {
							marks <- e
							return
						}
						if !got.OK() || got.MultipartRootCount < roots || got.MultipartRootCount > roots+40 {
							marks <- fmt.Errorf("scan observed wrong roots %d %v", got.MultipartRootCount, got.Issues)
							return
						}
					}
					marks <- nil
				}()
				type result struct {
					latency, padded time.Duration
					err             error
				}
				done := make(chan result, 40)
				slots := make(chan struct{}, 4)
				wantTags := make(map[int]string, 40)
				for i := range 40 {
					part := i + 1
					planned := due.Add(time.Duration(i) * 2 * time.Millisecond)
					path := fmt.Sprintf("/b/writer?partNumber=%d&uploadId=%s", part, up)
					body := []byte(fmt.Sprintf("writer-body-%03d", i))
					want := fmt.Sprintf("%x", md5.Sum(body))
					wantTags[part] = want
					req := mustSignedRequest(t, sign, "PUT", front.URL+path, body)
					go func() {
						if n := time.Until(planned); n > 0 {
							time.Sleep(n)
						}
						slots <- struct{}{}
						defer func() { <-slots }()
						padded := time.Since(planned)
						res, e := c.Do(req)
						if e != nil {
							done <- result{err: e}
							return
						}
						_, e = io.Copy(io.Discard, res.Body)
						res.Body.Close()
						if e != nil || res.StatusCode != 200 || strings.Trim(res.Header.Get("ETag"), "\"") != want {
							done <- result{err: fmt.Errorf("writer status=%d expected %s err %v", res.StatusCode, want, e)}
							return
						}
						done <- result{latency: time.Since(planned), padded: padded}
					}()
				}
				var tail, backlog []time.Duration
				var failure error
				for range 40 {
					x := <-done
					if x.err != nil {
						failure = x.err
					}
					tail = append(tail, x.latency)
					backlog = append(backlog, x.padded)
				}
				mustOK(t, <-marks)
				runtime.ReadMemStats(&gc1)
				mustOK(t, failure)
				ps, e := s.ListParts("b", "writer", up)
				mustOK(t, e)
				if len(ps) != 40 {
					t.Fatal("part count", len(ps))
				}
				for _, p := range ps {
					if wantTags[p.partNumber] != p.etag {
						t.Fatal("wrong committed ETag", p.partNumber)
					}
				}
				lock.Lock()
				defer lock.Unlock()
				if len(admission) != 40 || len(writers) != 40 || len(captures) != scans {
					t.Fatalf("events admission=%d writer=%d capture=%d", len(admission), len(writers), len(captures))
				}
				var ad, wr, cap []time.Duration
				for _, v := range admission {
					ad = append(ad, v.wait)
				}
				for _, v := range writers {
					wr = append(wr, v.wait)
				}
				for _, v := range captures {
					cap = append(cap, v.hold)
				}
				held := time.Duration(0)
				if len(cap) > 0 {
					held = ma3295P95(cap)
				}
				t.Logf("MA3295 exact density=%d arm=%d writes=%d captures=%d scheduled_p95=%d padded_p95=%d admission_p95=%d commit_p95=%d capture_p95=%d gc=%d gc_stw_ns=%d",
					every, arm, len(ps), scans, ma3295P95(tail).Nanoseconds(), ma3295P95(backlog).Nanoseconds(), ma3295P95(ad).Nanoseconds(),
					ma3295P95(wr).Nanoseconds(), held.Nanoseconds(), gc1.NumGC-gc0.NumGC, gc1.PauseTotalNs-gc0.PauseTotalNs)

			})
		}
	}
}
