package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ma3528Fixture(t *testing.T, s *Store, now time.Time, n int) (map[string]string, *multipartExpiryRule) {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("outside"))
	ids := map[string]string{}
	put := func(bucket, key string, at time.Time) {
		id, e := s.createMultipartUpload(bucket, key, "application/octet-stream", nil, at)
		mustOK(t, e)
		ids[bucket+"/"+key] = id
	}
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -2)
	for i := 0; i < n; i++ {
		put("b", fmt.Sprintf("tmp/old-%04d", i), cutoff.Add(-time.Minute))
	}
	put("b", "tmp/boundary", cutoff)
	put("b", "tmp/young", cutoff.Add(time.Second))
	put("b", "keep/old", cutoff.Add(-time.Minute))
	put("outside", "tmp/old", cutoff.Add(-time.Minute))
	return ids, &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
}
func ma3528Inspect(t *testing.T, s *Store, ids map[string]string) int {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	missing := 0
	for key, id := range ids {
		_, ok := s.uploads[id]
		if strings.HasPrefix(key, "b/tmp/old-") {
			if !ok {
				missing++
			}
		} else if !ok {
			t.Fatal("outside/boundary session removed")
		}
	}
	return missing
}

func TestMA3530CancelBetweenCommittedGroups(t *testing.T) {
	useProductionLayout(t)
	defer ma3528ExpiryWidth.Store(0)
	ma3528ExpiryWidth.Store(16)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() {
				if s != nil {
					mustOK(t, s.Close())
				}
			}()
			now := time.Unix(1760000000, 0).UTC()
			ids, rule := ma3528Fixture(t, s, now, 33)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			old := testJournalFault
			defer func() { testJournalFault = old }()
			var once sync.Once
			testJournalFault = func(point string, _ int) (int, error) {
				if point == faultJournalSync {
					once.Do(cancel)
				}
				return 0, nil
			}
			n, e := s.expireMultipart(ctx, rule, now)
			testJournalFault = old
			if n != 16 || !errors.Is(e, context.Canceled) || ma3528Inspect(t, s, ids) != 16 {
				t.Fatalf("canceled turn persisted wrong group: %d %v", n, e)
			}
			mustOK(t, s.Close())
			s = nil
			s, e = OpenStore(dir)
			mustOK(t, e)
			if ma3528Inspect(t, s, ids) != 16 {
				t.Fatal("already committed group missing after cancellation")
			}
			n, e = s.expireMultipart(t.Context(), rule, now)
			mustOK(t, e)
			if n != 17 || ma3528Inspect(t, s, ids) != 33 {
				t.Fatal("canceled expiry did not converge on retry")
			}
		})
	}
	t.Log("MA3530 exact: cancellation between durable groups and exact retry")
}

func TestMA3530SignedForegroundDuringExpiry(t *testing.T) {
	useProductionLayout(t)
	defer ma3528ExpiryWidth.Store(0)
	rounds, reads, writes := 4, 16, 16
	if os.Getenv("MA3530_RACE") == "1" {
		rounds, reads, writes = 1, 8, 8
	}
	order := [][4]int{{1, 8, 32, 16}, {8, 16, 1, 32}, {16, 32, 8, 1}, {32, 1, 16, 8}}
	const region = "us-east-1"
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	for _, layout := range []string{"", "j2"} {
		for _, delay := range []time.Duration{0, 200 * time.Microsecond} {
			t.Run(fmt.Sprintf("%s-%s", layout, delay), func(t *testing.T) {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
				for r := 0; r < rounds; r++ {
					for _, width := range order[r] {
						func() {
							ma3528ExpiryWidth.Store(int32(width))
							dir := t.TempDir()
							s, e := OpenStore(dir)
							mustOK(t, e)
							defer func() {
								if s != nil {
									mustOK(t, s.Close())
								}
							}()
							now := time.Unix(1760000000, 0).UTC()
							ids, rule := ma3528Fixture(t, s, now, 128)
							ts := httptest.NewServer(NewServer(s, creds, region))
							defer ts.Close()
							type job struct {
								req     *http.Request
								reading bool
								key     string
								content []byte
							}
							tasks := make([]job, reads+writes)
							for i := range tasks {
								key := fmt.Sprintf("issued-%02d", i)
								verb, path := http.MethodHead, "/b"
								var payload []byte
								if i >= reads {
									verb, path = http.MethodPut, "/b/"+key
									payload = []byte("fixed signed foreground " + key)
								}
								tasks[i] = job{mustSignedRequest(t, signer, verb, ts.URL+path, payload), i < reads, key, payload}
							}
							start := make(chan struct{})
							var once sync.Once
							var complete atomic.Bool
							var barriers atomic.Int64
							old := testJournalFault
							defer func() { testJournalFault = old }()
							testJournalFault = func(point string, _ int) (int, error) {
								if point == faultJournalSync {
									barriers.Add(1)
									once.Do(func() { close(start) })
									if delay != 0 {
										time.Sleep(delay)
									}
								}
								return 0, nil
							}
							errors := make(chan error, len(tasks))
							stamps := make([]int64, len(tasks))
							var group sync.WaitGroup
							var overlap atomic.Int64
							for i, x := range tasks {
								group.Add(1)
								go func() {
									defer group.Done()
									select {
									case <-start:
									case <-time.After(2 * time.Second):
										errors <- fmt.Errorf("no expiry sync")
										return
									}
									if wait := time.Duration(i%8) * 150 * time.Microsecond; wait > 0 {
										time.Sleep(wait)
									}
									if !complete.Load() {
										overlap.Add(1)
									}
									st := time.Now()
									resp, e := ts.Client().Do(x.req)
									if e != nil {
										errors <- e
										return
									}
									_, e = io.Copy(io.Discard, resp.Body)
									resp.Body.Close()
									stamps[i] = time.Since(st).Nanoseconds()
									if e != nil || resp.StatusCode != http.StatusOK {
										errors <- fmt.Errorf("foreground status %d error %v", resp.StatusCode, e)
									}
								}()
							}
							st := time.Now()
							n, e := s.expireMultipart(t.Context(), rule, now)
							total := time.Since(st).Nanoseconds()
							complete.Store(true)
							group.Wait()
							testJournalFault = old
							close(errors)
							for err := range errors {
								t.Fatal(err)
							}
							mustOK(t, e)
							if n != 128 || ma3528Inspect(t, s, ids) != 128 {
								t.Fatalf("foreground changed eligible expiry %#v %d", rule, n)
							}
							ts.Close()
							mustOK(t, s.Close())
							s = nil
							s, e = OpenStore(dir)
							mustOK(t, e)
							if ma3528Inspect(t, s, ids) != 128 {
								t.Fatal("expiry changed after reopen")
							}
							verify := httptest.NewServer(NewServer(s, creds, region))
							defer verify.Close()
							for _, x := range tasks {
								if !x.reading && !bytes.Equal(getSyncObjectBytes(t, verify, creds, region, "b", x.key), x.content) {
									t.Fatal("foreground PUT differs after expiry/reopen")
								}
							}
							slices.Sort(stamps[:reads])
							slices.Sort(stamps[reads:])
							p95 := func(v []int64) int64 { return v[(len(v)-1)*95/100] }
							t.Logf("MA3530 price j2=%t delayUS=%d r=%d mode=%d expiryNS=%d headP95=%d putP95=%d overlap=%d syncs=%d", layout == "j2", delay.Microseconds(), r, width, total, p95(stamps[:reads]), p95(stamps[reads:]), overlap.Load(), barriers.Load())
						}()
					}
				}
			})
		}
	}
	t.Log("MA3530 exact: signed foreground effects, committed expiry scope and reopen")
}
