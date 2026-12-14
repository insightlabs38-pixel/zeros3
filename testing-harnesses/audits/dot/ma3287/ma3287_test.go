package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

type ma3287Event struct{ wait, hold time.Duration }

func ma3287P95(x []time.Duration) time.Duration {
	a := append([]time.Duration{}, x...)
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	return a[(95*len(a)+99)/100-1]
}

func TestMA3287SignedWriterContention(t *testing.T) {
	for _, every := range []int{7, 1} {
		for _, arm := range []int{0, 1, 2, 3} {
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
				var writers, captures []ma3287Event
				onSocket := func(current *Store, kind string, wait, hold time.Duration) {
					if current != s {
						return
					}
					lock.Lock()
					defer lock.Unlock()
					if kind == "writer" {
						writers = append(writers, ma3287Event{wait, hold})
					} else {
						captures = append(captures, ma3287Event{wait, hold})
					}
				}
				ma3287Socket.Store(&onSocket)
				defer ma3287Socket.Store(nil)
				const scans = 5
				due := time.Now().Add(4 * time.Millisecond)
				marks := make(chan error, 1)
				go func() {
					time.Sleep(time.Until(due))
					for range scans {
						got, e := s.reachabilityScanOpts(reachOpts{snapRoots: true, dependencies: true})
						if e != nil {
							marks <- e
							return
						}
						if !got.OK() || got.MultipartRootCount < roots || got.MultipartRootCount > roots+1 {
							marks <- fmt.Errorf("scan observed wrong roots %d %v", got.MultipartRootCount, got.Issues)
							return
						}
					}
					marks <- nil
				}()
				var all []time.Duration
				var failure error
				for i := range 40 {
					planned := due.Add(time.Duration(i) * 2 * time.Millisecond)
					if n := time.Until(planned); n > 0 {
						time.Sleep(n)
					}
					path := fmt.Sprintf("/b/writer?partNumber=1&uploadId=%s", up)
					body := []byte(fmt.Sprintf("writer-body-%03d", i))
					want := fmt.Sprintf("%x", md5.Sum(body))
					req := mustSignedRequest(t, sign, "PUT", front.URL+path, body)
					res, e := c.Do(req)
					if e != nil {
						failure = e
						break
					}
					_, e = io.ReadAll(res.Body)
					res.Body.Close()
					if e != nil || res.StatusCode != 200 || strings.Trim(res.Header.Get("ETag"), "\"") != want {
						failure = fmt.Errorf("writer status=%d wanted ETag %s err %v", res.StatusCode, want, e)
						break
					}
					all = append(all, time.Since(planned))
				}
				mustOK(t, <-marks)
				mustOK(t, failure)
				lock.Lock()
				wh, ch := append([]ma3287Event{}, writers...), append([]ma3287Event{}, captures...)
				lock.Unlock()
				if len(wh) != 40 || len(ch) != scans {
					t.Fatalf("events writers=%d captures=%d", len(wh), len(ch))
				}
				var waits, holds []time.Duration
				for _, v := range wh {
					waits = append(waits, v.wait)
				}
				for _, v := range ch {
					holds = append(holds, v.hold)
				}
				t.Logf("MA3287 exact density=%d arm=%d writes=%d captures=%d scheduled_writer_p95=%d writer_mu_p95=%d capture_hold_p95=%d",
					every, arm, len(wh), len(ch), ma3287P95(all).Nanoseconds(), ma3287P95(waits).Nanoseconds(), ma3287P95(holds).Nanoseconds())
			})
		}
	}
}
