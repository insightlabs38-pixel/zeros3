package main

import (
	"errors"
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
		s.uploads[id] = &multipartUpload{uploadID: id, bucket: "foreign", key: "hold"}
	}
	s.mu.Unlock()
	t.Cleanup(func() { s.mu.Lock(); clear(s.uploads); s.mu.Unlock() })
}

func TestMA3518PointReadAndCommitLock(t *testing.T) {
	useProductionLayout(t)
	defer ma3518Detach.Store(false)
	defer func() { ma3518BucketScanHook = nil }()
	for _, detach := range []bool{false, true} {
		t.Run(fmt.Sprint(detach), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			t.Cleanup(func() { mustOK(t, s.Close()) })
			ma3518Foreign(t, s, 16384)
			mustOK(t, s.CreateBucket("target"))
			ma3518Detach.Store(detach)
			reached, release := make(chan struct{}), make(chan struct{})
			var releaseOnce sync.Once
			defer releaseOnce.Do(func() { close(release) })
			ma3518BucketScanHook = func() { close(reached); <-release }
			deleted := make(chan error, 1)
			go func() { deleted <- s.DeleteBucket("target") }()
			select {
			case <-reached:
			case <-time.After(3 * time.Second):
				t.Fatal("did not reach locked scan")
			}
			head := make(chan error, 1)
			create := make(chan error, 1)
			go func() { head <- s.HeadBucket("foreign") }()
			go func() {
				_, e := s.CreateMultipartUpload("target", "would-be-late", "application/octet-stream", nil)
				create <- e
			}()
			if detach {
				select {
				case e := <-head:
					mustOK(t, e)
				case <-time.After(2 * time.Second):
					t.Fatal("wide detached scan retained namespace lock")
				}
			} else {
				select {
				case <-head:
					t.Fatal("stock unexpectedly let HEAD pass the stopped scan")
				case <-time.After(15 * time.Millisecond):
				}
			}
			select {
			case e := <-create:
				t.Fatalf("multipart creation escaped the commit lock: %v", e)
			case <-time.After(15 * time.Millisecond):
			}
			releaseOnce.Do(func() { close(release) })
			mustOK(t, <-deleted)
			if !detach {
				mustOK(t, <-head)
			}
			if e := <-create; !errors.Is(e, errNoSuchBucket) {
				t.Fatalf("late create should see deleted bucket: %v", e)
			}
			ma3518BucketScanHook = nil
		})
	}
	t.Log("MA3518 exact: point read passed only detached scan while mutation order stayed protected")
}

func TestMA3518SignedWideDeleteMix(t *testing.T) {
	useProductionLayout(t)
	defer ma3518Detach.Store(false)
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	for _, n := range []int{4096, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			t.Cleanup(func() { mustOK(t, s.Close()) })
			ma3518Foreign(t, s, n)
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			rounds, heads, deletes := 4, 64, 8
			if os.Getenv("MA3518_RACE") == "1" {
				rounds, heads, deletes = 1, 16, 4
			}
			for r := 0; r < rounds; r++ {
				for _, m := range []int{r % 2, 1 - r%2} {
					ma3518Detach.Store(m != 0)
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
					t.Logf("MA3518 price uploads=%d r=%d mode=%d ns=%d headP95=%d deleteP95=%d heads=%d deletes=%d", n, r, m, elapsed, times[deletes+(heads-1)*95/100], times[(deletes-1)*95/100], heads, deletes)
				}
			}
		})
	}
	t.Log("MA3518 exact: signed same-work point reads and durable empty deletes")
}
