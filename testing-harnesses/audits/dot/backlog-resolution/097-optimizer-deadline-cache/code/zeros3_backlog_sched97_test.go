package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func sched97CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func sched97Oracle(q *optSched) (time.Time, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var at time.Time
	found := false
	consider := func(f *optFamily) {
		if x := f.dueAt(q.settle, q.maxDelay); !found || x.Before(at) {
			at, found = x, true
		}
	}
	if q.all != nil {
		consider(q.all)
	}
	for _, f := range q.fams {
		consider(f)
	}
	if found && at.Before(q.notBefore) {
		at = q.notBefore
	}
	return at, found
}
func TestBacklogSched97Exact(t *testing.T) {
	q := newOptSched(defaultServeOptimizePolicy(), 10*time.Second, 45*time.Second, 25)
	q.limit = 17
	now := time.Unix(1760000000, 0)
	q.now = func() time.Time { return now }
	q.attach(&Store{})
	rng := rand.New(rand.NewPCG(97, 27))
	for step := 0; step < 20000; step++ {
		switch rng.IntN(10) {
		case 0:
			now = now.Add(time.Duration(rng.IntN(7)-2) * time.Second)
		case 1:
			q.sweepDue()
		case 2:
			q.mu.Lock()
			q.settle = time.Duration(rng.IntN(12)) * time.Second
			q.maxDelay = time.Duration(12+rng.IntN(55)) * time.Second
			q.mu.Unlock()
		case 3:
			scopes, whole, _, ok := q.take()
			if ok {
				for i := 0; i < rng.IntN(5); i++ {
					q.note(fmt.Sprintf("b\x00fam/%03d/object", rng.IntN(50)), 1)
				}
				q.finish(scopes, whole, optOutcome(rng.IntN(4)), time.Duration(rng.IntN(10))*time.Second, &OptSliceReport{})
			}
		default:
			q.note(fmt.Sprintf("b\x00fam/%03d/object", rng.IntN(50)), int64(rng.IntN(3000)))
		}
		want, found := sched97Oracle(q)
		before := time.Now()
		got, ok := q.nextDue()
		after := time.Now()
		if ok != found {
			t.Fatal("empty schedule mismatch", step)
		}
		if found {
			delta := want.Sub(now)
			if got.Before(before.Add(delta)) || got.After(after.Add(delta)) {
				t.Fatal("deadline differs", step, got, want, delta)
			}
		}
	}
	t.Log("20000 deterministic updates, overflow, backward clock, policy changes and slice outcomes matched exact independent scan")
}
func sched97Pctl(in []time.Duration, p int) time.Duration {
	if len(in) == 0 {
		return 0
	}
	v := slices.Clone(in)
	slices.Sort(v)
	return v[(len(v)-1)*p/100]
}
func TestBacklogSched97Native(t *testing.T) {
	root := os.Getenv("ZEROS3_SCHED97_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "f49-measure/data/HDFS_2k.log"))
	if e != nil {
		t.Fatal(e)
	}
	if len(data) < 4096 {
		t.Fatal("real log fixture")
	}
	for _, n := range []int{64, 512, 2048} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			q := newOptSched(defaultServeOptimizePolicy(), time.Hour, 2*time.Hour, 0)
			q.attach(s)
			q.mu.Lock()
			q.all = nil
			q.mu.Unlock()
			defer s.optQ.Store(nil)
			var scans, rows, scanNS atomic.Int64
			done := make(chan struct{})
			finished := make(chan struct{})
			// Only wakes for actual native q.note new-family pokes. Long settle means
			// no optimizer slice is due during this measurement; not a fake scheduler.
			go func() {
				defer close(finished)
				for {
					select {
					case <-done:
						return
					case <-q.poke:
						q.mu.Lock()
						n := len(q.fams)
						q.mu.Unlock()
						at := time.Now()
						q.nextDue()
						scanNS.Add(int64(time.Since(at)))
						scans.Add(1)
						rows.Add(int64(n))
					}
				}
			}()
			defer func() { close(done); <-finished }()
			creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
			ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
			defer ts.Close()
			cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
			for _, kind := range []string{"new", "existing"} {
				beforeCalls, beforeRows, beforeNS := scans.Load(), rows.Load(), scanNS.Load()
				var all []time.Duration
				var mu sync.Mutex
				var wg sync.WaitGroup
				var errors atomic.Int64
				start, cpu := time.Now(), sched97CPU()
				for worker := 0; worker < 4; worker++ {
					wg.Add(1)
					go func(worker int) {
						defer wg.Done()
						var local []time.Duration
						for i := worker; i < n; i += 4 {
							id := i
							if kind == "existing" {
								id = i % min(n, 64)
							}
							p := fmt.Sprintf("/b/fam/%06d/test", id)
							off := i * 7919 % (len(data) - 1024)
							body := data[off : off+1024]
							now := time.Now()
							resp, _, e := cfg.signAndDo(context.Background(), http.MethodPut, p, body, nil)
							local = append(local, time.Since(now))
							if e != nil || resp.StatusCode != 200 {
								errors.Add(1)
							}
						}
						mu.Lock()
						all = append(all, local...)
						mu.Unlock()
					}(worker)
				}
				wg.Wait()
				if errors.Load() != 0 || len(all) != n {
					t.Fatal("native signed writes", errors.Load())
				}
				t.Logf("scope=%d lane=%s writes=%d wall=%s cpu=%s p50=%s p95=%s p99=%s due_calls=%d pending_rows=%d due_wall=%s", n, kind, n, time.Since(start), sched97CPU()-cpu, sched97Pctl(all, 50), sched97Pctl(all, 95), sched97Pctl(all, 99), scans.Load()-beforeCalls, rows.Load()-beforeRows, time.Duration(scanNS.Load()-beforeNS))
			}
			result, e := s.Verify(true)
			if e != nil || !result.OK() {
				t.Fatal("native deep verify", e, result.Issues)
			}
		})
	}
}
func TestBacklogSched97Pricing(t *testing.T) {
	for _, n := range []int{16, 512, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			q := newOptSched(defaultServeOptimizePolicy(), time.Minute, time.Hour, 0)
			now := time.Unix(1760000000, 0)
			q.now = func() time.Time { return now }
			for i := 0; i < n; i++ {
				q.note(fmt.Sprintf("b\x00scope/%04d/object", i), 64)
				now = now.Add(time.Millisecond)
			}
			keys := make([]string, n)
			for i := range keys {
				keys[i] = fmt.Sprintf("b\x00scope/%04d/object", i)
			}
			q.nextDue()
			for _, stride := range []int{1, 16, 256, 0} {
				at, cpu := time.Now(), sched97CPU()
				for i := 0; i < 12000; i++ {
					now = now.Add(time.Microsecond)
					q.note(keys[i%n], 1)
					if stride > 0 && i%stride == 0 {
						q.nextDue()
					}
				}
				t.Logf("families=%d check_stride=%d notes=12000 wall=%s cpu=%s", n, stride, time.Since(at), sched97CPU()-cpu)
			}
		})
	}
}
