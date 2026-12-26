package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"
)

func stockBuckets1808(s *Store) []bucketEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]bucketEntry, 0, len(s.buckets))
	for _, b := range s.buckets {
		out = append(out, bucketEntry{name: b.name, createdAt: b.createdAt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}
func TestBacklogNativeListBuckets1808(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, n := range []int{64, 4096, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			defer func() { s.Close() }()
			for i := range n {
				ok(s.CreateBucket(fmt.Sprintf("bucket-%06d", i)))
			}
			body := bytes.Repeat([]byte("native-concurrent-list-control"), 128)
			_, e = s.PutObject("bucket-000000", "payload", body, "", nil)
			ok(e)
			stock := stockBuckets1808(s)
			if !slices.Equal(stock, s.ListBuckets()) {
				t.Fatal("snapshot mismatch")
			}
			cred := Credentials{AccessKeyID: "LOCAL1808", SecretAccessKey: "NativeBucketListLocalOnly"}
			server := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			defer server.Close()
			cfg := syncClientConfig{Endpoint: server.URL, Region: "us-east-1", Creds: cred}
			validate := func(raw []byte, transient bool) error {
				var got listAllMyBucketsResult
				if e := xml.Unmarshal(raw, &got); e != nil {
					return e
				}
				if len(got.Buckets) != n && !(transient && len(got.Buckets) == n+1) {
					return fmt.Errorf("count=%d", len(got.Buckets))
				}
				for i, b := range stock {
					if got.Buckets[i].Name != b.name || got.Buckets[i].CreationDate != iso8601(b.createdAt) {
						return fmt.Errorf("row %d differs", i)
					}
				}
				if len(got.Buckets) > n && got.Buckets[n].Name != "zz-transient" {
					return fmt.Errorf("unexpected extra")
				}
				return nil
			}
			r, raw, e := cfg.signAndDo(t.Context(), http.MethodGet, "/", nil, nil)
			ok(e)
			if r.StatusCode != 200 {
				t.Fatal(r.StatusCode)
			}
			ok(validate(raw, false))
			// Exact native bucket mutation while native signed LIST serves snapshots.
			errs := make(chan error, 1)
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 16 {
					if e := s.CreateBucket("zz-transient"); e != nil {
						errs <- e
						return
					}
					if e := s.DeleteBucket("zz-transient"); e != nil {
						errs <- e
						return
					}
				}
			}()
			for range 8 {
				r, raw, e = cfg.signAndDo(t.Context(), http.MethodGet, "/", nil, nil)
				ok(e)
				if r.StatusCode != 200 {
					t.Fatal(r.StatusCode)
				}
				ok(validate(raw, true))
			}
			wg.Wait()
			close(errs)
			for e := range errs {
				ok(e)
			}
			// Work-contended direct native list oracle versus actual new method,
			// each sharing its store with 80 signed independent body reads.
			for trial := range 4 {
				for arm := range 2 {
					candidate := (trial+arm)%2 == 1
					var list func() []bucketEntry
					if candidate {
						list = s.ListBuckets
					} else {
						list = func() []bucketEntry { return stockBuckets1808(s) }
					}
					workerErr := make(chan error, 1)
					stop := make(chan struct{})
					started := make(chan struct{})
					done := make(chan int)
					go func() {
						count := 0
						defer func() { done <- count }()
						close(started)
						for {
							select {
							case <-stop:
								return
							default:
							}
							rows := list()
							if !slices.Equal(stock, rows) {
								workerErr <- fmt.Errorf("different list")
								return
							}
							count++
						}
					}()
					<-started
					times := make([]int64, 80)
					st := time.Now()
					for i := range times {
						q := time.Now()
						r, raw, e := cfg.signAndDo(t.Context(), http.MethodGet, "/bucket-000000/payload", nil, nil)
						ok(e)
						if r.StatusCode != 200 || !bytes.Equal(raw, body) {
							t.Fatal("body mismatch", r.StatusCode)
						}
						times[i] = time.Since(q).Nanoseconds()
					}
					elapsed := time.Since(st).Nanoseconds()
					close(stop)
					count := <-done
					select {
					case e := <-workerErr:
						ok(e)
					default:
					}
					slices.Sort(times)
					t.Logf("n=%d candidate=%v trial=%d reads=80 lists=%d p50_ns=%d p95_ns=%d wall_ns=%d", n, candidate, trial, count, times[40], times[75], elapsed)
				}
			}
			server.Close()
			s.Close()
			s, e = OpenStore(dir)
			ok(e)
			if !slices.Equal(stock, s.ListBuckets()) {
				t.Fatal("reopen differs")
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
