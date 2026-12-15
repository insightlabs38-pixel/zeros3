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
	"sync"
	"testing"
	"time"
)

func TestMA3484SignedBucketRoster(t *testing.T) {
	defer ma3484SortBuckets.Store(0)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	start := time.Unix(1735689600, 0).UTC()
	for i := 95; i >= 0; i-- {
		mustOK(t, s.createBucketAt(fmt.Sprintf("audit-%04d", i), start.Add(time.Duration(i)*time.Second)))
	}
	creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
	const region = "us-east-1"
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
	get := func() []byte {
		ts := httptest.NewServer(NewServer(s, creds, region))
		defer ts.Close()
		resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/", nil, nil)
		defer resp.Body.Close()
		b, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("signed list status %d %s", resp.StatusCode, b)
		}
		return b
	}
	a := get()
	if !bytes.Contains(a, []byte("audit-0095")) {
		t.Fatal("missing signed control bucket")
	}
	for i := int32(1); i <= 2; i++ {
		ma3484SortBuckets.Store(i)
		if !bytes.Equal(get(), a) {
			t.Fatal("signed listing differs before durable edits")
		}
	}
	mustOK(t, s.DeleteBucket("audit-0040"))
	mustOK(t, s.createBucketAt("audit-0450", start.Add(time.Hour)))
	ma3484SortBuckets.Store(0)
	b := get()
	if bytes.Equal(a, b) || bytes.Contains(b, []byte("audit-0040")) || !bytes.Contains(b, []byte("audit-0450")) {
		t.Fatal("signed roster after durable edit wrong")
	}
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(dir)
	mustOK(t, e)
	for i := int32(0); i <= 2; i++ {
		ma3484SortBuckets.Store(i)
		if !bytes.Equal(get(), b) {
			t.Fatal("signed listing differs after reopen")
		}
	}
	t.Log("MA3484 exact signed roster before/after durable namespace edits and restart")
}

func TestMA3484BucketLockPrice(t *testing.T) {
	defer ma3484SortBuckets.Store(0)
	rounds, loops := 6, 12
	if os.Getenv("MA3484_RACE") == "1" {
		rounds, loops = 2, 3
	}
	order := [][3]int{{0, 1, 2}, {1, 0, 2}, {2, 1, 0}, {0, 2, 1}, {1, 2, 0}, {2, 0, 1}}
	for _, n := range []int{64, 4096, 16384} {
		s := &Store{buckets: make(map[string]*bucketEntry, n)}
		expected := make([]string, n)
		for i := n - 1; i >= 0; i-- {
			key := fmt.Sprintf("audit-%05d", i)
			s.buckets[key] = &bucketEntry{name: key, createdAt: time.Unix(int64(i), 0).UTC()}
			expected[i] = key
		}
		for r := 0; r < rounds; r++ {
			for _, m := range order[r] {
				ma3484SortBuckets.Store(int32(m))
				ma3484BucketLockNS.Store(0)
				start, done := make(chan struct{}), make(chan struct{})
				var readers sync.WaitGroup
				timings := make([][]int64, 4)
				for worker := range timings {
					readers.Add(1)
					go func() {
						defer readers.Done()
						<-start
						for {
							select {
							case <-done:
								return
							default:
							}
							st := time.Now()
							if s.HeadBucket(expected[worker]) != nil {
								panic("head on immutable bucket failed")
							}
							timings[worker] = append(timings[worker], time.Since(st).Nanoseconds())
							if len(timings[worker]) >= 20000 {
								return
							}
							runtime.Gosched()
						}
					}()
				}
				close(start)
				started := time.Now()
				for j := 0; j < loops; j++ {
					got := s.ListBuckets()
					if len(got) != n {
						t.Fatal("detached roster length changed")
					}
					for k, v := range got {
						if v.name != expected[k] || v.createdAt.Unix() != int64(k) {
							t.Fatal("detached sort changed roster identity")
						}
					}
				}
				elapsed := time.Since(started).Nanoseconds()
				close(done)
				readers.Wait()
				var waits []int64
				for _, a := range timings {
					waits = append(waits, a...)
				}
				slices.Sort(waits)
				if len(waits) == 0 {
					continue
				}
				t.Logf("MA3484 price buckets=%d r=%d mode=%d listNS=%d lockNS=%d heads=%d p95=%d p99=%d", n, r, m, elapsed, ma3484BucketLockNS.Load(), len(waits), waits[(len(waits)-1)*95/100], waits[(len(waits)-1)*99/100])
			}
		}
	}
	t.Log("MA3484 exact detached values and ordered roster under concurrent namespace readers")
}
