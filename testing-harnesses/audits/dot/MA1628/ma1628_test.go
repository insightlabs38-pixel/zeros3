package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestMA1628SegmentBatchAccounting(t *testing.T) {
	for _, jobs := range []int{1, 8} {
		for _, share := range []bool{false, true} {
			for round := range 4 {
				t.Run(fmt.Sprintf("clients=%d/shared=%v/%d", jobs, share, round), func(t *testing.T) {
					df56Writer(t, true)
					dir := t.TempDir()
					s, e := OpenStore(dir)
					mustOK(t, e)
					mustOK(t, s.CreateBucket("b"))
					if !s.txnOn() {
						t.Fatal("transaction mode not active")
					}
					srv, signer := newTestServerAndSignerFor(t, s)
					type req struct {
						q    *http.Request
						body []byte
						key  string
					}
					const n = 24
					reqs := make([]req, n)
					for i := range reqs {
						seed := 56102 + i
						if share {
							seed = 56102 + i%3
						}
						body := b4Body(seed, 640<<10)
						key := fmt.Sprintf("objects/%03d", i)
						uri := "/b/" + key
						r := httptest.NewRequest(http.MethodPut, uri, bytes.NewReader(body))
						r.Header.Set("Content-Type", "application/octet-stream")
						signTestRequest(t, r, signer, uri, "", body, time.Now(), nil)
						reqs[i] = req{r, body, key}
					}
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					wall, cp := time.Now(), ma1624CPU(t)
					var g sync.WaitGroup
					g.Add(jobs)
					for worker := range jobs {
						go func(i int) {
							defer g.Done()
							for j := i; j < len(reqs); j += jobs {
								w := httptest.NewRecorder()
								srv.ServeHTTP(w, reqs[j].q)
								if w.Code != http.StatusOK {
									t.Errorf("signed upload %d: %d", j, w.Code)
								}
							}
						}(worker)
					}
					g.Wait()
					c, w := ma1624CPU(t)-cp, time.Since(wall).Nanoseconds()
					runtime.ReadMemStats(&b)
					if t.Failed() {
						t.FailNow()
					}
					t.Logf("MA1628 row clients=%d shared=%v round=%d writes=%d batches=%d members=%d records=%d bytes=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d", jobs, share, round, n, s.segs.nBatches.Load(), s.segs.nMembers.Load(), s.segs.nRecords.Load(), s.segs.nBytes.Load(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, c, w)
					mustOK(t, s.Close())
					s, e = OpenStore(dir)
					mustOK(t, e)
					defer s.Close()
					for _, j := range []int{0, 10, 23} {
						ma1625Verify(t, s, reqs[j].key, reqs[j].body)
					}
				})
			}
		}
	}
}
