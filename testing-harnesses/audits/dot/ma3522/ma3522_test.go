package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

func ma3518Foreign(t *testing.T, s *Store, n int) {
	t.Helper()
	mustOK(t, s.CreateBucket("foreign"))
	s.mu.Lock()
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("foreign-fixture-%05d", i)
		s.uploads[id] = &multipartUpload{uploadID: id, bucket: fmt.Sprintf("foreign-shard-%03d", i%512), key: "hold"}
	}
	s.mu.Unlock()
	t.Cleanup(func() { s.mu.Lock(); clear(s.uploads); s.mu.Unlock() })
}

func TestMA3522SignedNoIndexCrossover(t *testing.T) {
	useProductionLayout(t)
	defer ma3518Detach.Store(false)
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	for _, n := range []int{16384, 32768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			t.Cleanup(func() { mustOK(t, s.Close()) })
			ma3518Foreign(t, s, n)
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			rounds, heads, deletes := 6, 64, 8
			if os.Getenv("MA3522_RACE") == "1" {
				rounds, heads, deletes = 1, 16, 4
			}
			orders := [6][3]int{{0, 1, 2}, {1, 0, 2}, {2, 1, 0}, {0, 2, 1}, {1, 2, 0}, {2, 0, 1}}
			for r := 0; r < rounds; r++ {
				for _, m := range orders[r] {
					ma3518Detach.Store(m == 1)
					var reqs []*http.Request
					for i := 0; i < deletes; i++ {
						k := fmt.Sprintf("target-%05d", i)
						mustOK(t, s.CreateBucket(k))
						reqs = append(reqs, mustSignedRequest(t, signer, http.MethodDelete, ts.URL+"/"+k, nil))
					}
					for i := 0; i < heads; i++ {
						reqs = append(reqs, mustSignedRequest(t, signer, http.MethodHead, ts.URL+"/foreign", nil))
					}
					var group sync.WaitGroup
					start := make(chan struct{})
					errors := make(chan error, len(reqs))
					times := make([]int64, len(reqs))
					for w := 0; w < 9; w++ {
						group.Add(1)
						go func() {
							defer group.Done()
							<-start
							first, stop, step := 0, deletes, 1
							if w > 0 {
								first, stop, step = deletes+w-1, len(reqs), 8
							}
							for i := first; i < stop; i += step {
								st := time.Now()
								response, e := ts.Client().Do(reqs[i])
								if e != nil {
									errors <- e
									continue
								}
								_, e = io.Copy(io.Discard, response.Body)
								response.Body.Close()
								times[i] = time.Since(st).Nanoseconds()
								expect := http.StatusNoContent
								if i >= deletes {
									expect = http.StatusOK
								}
								if e != nil || response.StatusCode != expect {
									errors <- fmt.Errorf("op %d status %d error %v", i, response.StatusCode, e)
								}
							}
						}()
					}
					st := time.Now()
					close(start)
					group.Wait()
					elapsed := time.Since(st).Nanoseconds()
					close(errors)
					for e := range errors {
						t.Fatal(e)
					}
					slices.Sort(times[:deletes])
					slices.Sort(times[deletes:])
					t.Logf("MA3522 price uploads=%d r=%d mode=%d ns=%d headP95=%d deleteP95=%d heads=%d deletes=%d", n, r, m, elapsed, times[deletes+(heads-1)*95/100], times[(deletes-1)*95/100], heads, deletes)
				}
			}
		})
	}
	t.Log("MA3522 exact: signed same-work point reads and durable empty deletes")
}
