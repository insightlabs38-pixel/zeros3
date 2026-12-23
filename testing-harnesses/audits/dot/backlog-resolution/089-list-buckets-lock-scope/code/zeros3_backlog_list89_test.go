package main

import (
	"context"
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

type list89Stats struct {
	label     string
	durations []time.Duration
	err       error
}

func list89Percentile(d []time.Duration, p int) time.Duration {
	if len(d) == 0 {
		return 0
	}
	slices.Sort(d)
	return d[min(len(d)-1, (len(d)-1)*p/100)]
}
func list89Request(cfg syncClientConfig, method, path string, b []byte) (time.Duration, []byte, error) {
	start := time.Now()
	r, body, e := cfg.signAndDo(context.Background(), method, path, b, nil)
	if e == nil && (r == nil || r.StatusCode < 200 || r.StatusCode >= 300) {
		e = fmt.Errorf("%s %s status %v", method, path, r)
	}
	return time.Since(start), body, e
}
func list89Decode(data []byte, n int) error {
	var result listAllMyBucketsResult
	if e := xml.Unmarshal(data, &result); e != nil {
		return e
	}
	if len(result.Buckets) != n {
		return fmt.Errorf("bucket count=%d want=%d", len(result.Buckets), n)
	}
	for i, b := range result.Buckets {
		if b.Name == "" || b.CreationDate == "" || (i > 0 && result.Buckets[i-1].Name >= b.Name) {
			return fmt.Errorf("invalid or unsorted row %d", i)
		}
	}
	return nil
}
func TestBacklogList89(t *testing.T) {
	for _, n := range []int{32, 1024, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			for i := 0; i < n; i++ {
				// A deterministic permutation of durable bucket records.
				name := fmt.Sprintf("list89-%06d", (i*7919)%n)
				if e = s.CreateBucket(name); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var captures, sorts []time.Duration
			for rep := 0; rep < 30; rep++ {
				s.mu.Lock()
				start := time.Now()
				out := make([]bucketEntry, 0, len(s.buckets))
				for _, b := range s.buckets {
					out = append(out, bucketEntry{name: b.name, createdAt: b.createdAt})
				}
				captures = append(captures, time.Since(start))
				s.mu.Unlock()
				start = time.Now()
				sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
				sorts = append(sorts, time.Since(start))
				if !slices.Equal(out, s.ListBuckets()) {
					t.Fatal("native value snapshot differs")
				}
			}
			t.Logf("buckets=%d lock_capture_p50=%s lock_capture_p95=%s removed_sort_p50=%s removed_sort_p95=%s", n, list89Percentile(captures, 50), list89Percentile(captures, 95), list89Percentile(sorts, 50), list89Percentile(sorts, 95))
			creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
			ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
			defer ts.Close()
			cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
			if _, body, e := list89Request(cfg, http.MethodGet, "/", nil); e != nil {
				t.Fatal(e)
			} else if e = list89Decode(body, n); e != nil {
				t.Fatal(e)
			}
			seed := []byte("owned signed payload")
			if _, _, e = list89Request(cfg, http.MethodPut, "/list89-000000/owned-object", seed); e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 3; rep++ {
				start := make(chan struct{})
				out := make(chan list89Stats, 5)
				var wg sync.WaitGroup
				perform := func(label, method, path string, b []byte, count int, pace time.Duration) {
					defer wg.Done()
					<-start
					st := list89Stats{label: label}
					next := time.Now()
					for i := 0; i < count; i++ {
						if wait := time.Until(next); wait > 0 {
							time.Sleep(wait)
						}
						d, response, e := list89Request(cfg, method, path, b)
						if e == nil && label == "list" {
							e = list89Decode(response, n)
						}
						if e == nil && label == "get" && string(response) != string(seed) {
							e = fmt.Errorf("unexpected owned read")
						}
						if e != nil {
							st.err = e
							break
						}
						st.durations = append(st.durations, d)
						next = next.Add(pace)
					}
					out <- st
				}
				wg.Add(5)
				go perform("list", http.MethodGet, "/", nil, 30, 30*time.Millisecond)
				go perform("list", http.MethodGet, "/", nil, 30, 30*time.Millisecond)
				go perform("head", http.MethodHead, "/list89-000000", nil, 200, 4*time.Millisecond)
				go perform("get", http.MethodGet, "/list89-000000/owned-object", nil, 200, 4*time.Millisecond)
				go perform("put", http.MethodPut, "/list89-000000/owned-mutating", []byte("owned controlled writer"), 40, 20*time.Millisecond)
				at := time.Now()
				close(start)
				wg.Wait()
				close(out)
				for r := range out {
					if r.err != nil {
						t.Fatal(r.err)
					}
					t.Logf("buckets=%d rep=%d op=%s calls=%d elapsed=%s p50=%s p95=%s p99=%s max=%s", n, rep, r.label, len(r.durations), time.Since(at), list89Percentile(r.durations, 50), list89Percentile(r.durations, 95), list89Percentile(r.durations, 99), r.durations[len(r.durations)-1])
				}
			}
			// Exact native store snapshot, and durable bucket mutation after the workload.
			bs := s.ListBuckets()
			if len(bs) != n {
				t.Fatal("list count")
			}
			for i, b := range bs {
				if b.name != fmt.Sprintf("list89-%06d", i) || b.createdAt.IsZero() || b.count != 0 {
					t.Fatal("snapshot mismatch", i)
				}
			}
			if e = s.DeleteBucket(fmt.Sprintf("list89-%06d", n-1)); e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("list89-new"); e != nil {
				t.Fatal(e)
			}
			if _, body, e := list89Request(cfg, http.MethodGet, "/", nil); e != nil {
				t.Fatal(e)
			} else if e = list89Decode(body, n); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestBacklogList89Mutation(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	const n = 64
	for i := 0; i < n; i++ {
		if e = s.CreateBucket(fmt.Sprintf("stable-%03d", i)); e != nil {
			t.Fatal(e)
		}
	}
	originals := s.ListBuckets()
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 80; i++ {
			if e := s.CreateBucket("transient-ordinary"); e != nil {
				done <- e
				return
			}
			if e := s.DeleteBucket("transient-ordinary"); e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	for {
		got := s.ListBuckets()
		if len(got) != n && len(got) != n+1 {
			t.Fatal("invalid snapshot count", len(got))
		}
		for i, want := range originals {
			if got[i] != want {
				t.Fatal("stable row changed", i, got[i], want)
			}
		}
		if len(got) == n+1 && (got[n].name != "transient-ordinary" || got[n].createdAt.IsZero()) {
			t.Fatal("invalid transient row")
		}
		select {
		case e := <-done:
			if e != nil {
				t.Fatal(e)
			}
			return
		default:
		}
	}
}
