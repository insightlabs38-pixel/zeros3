package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestMA1379XMLPoolSigned(t *testing.T) {
	g1CDCSpecific(t, "layout")
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	for i := range 1200 {
		key := fmt.Sprintf("wide/k-%06d", i)
		_, e = s.PutObject("b", key, df72Text(500+i, 1024), "text/plain", nil)
		mustOK(t, e)
		_, _, e = s.HeadObject("b", key)
		mustOK(t, e)
	}
	s.sealSegments()
	creds := Credentials{AccessKeyID: "AKIAMA1379LOCAL001", SecretAccessKey: "MA1379FixtureOnly012340123401234"}
	signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer server.Close()
	paths := []string{"/b?list-type=2&max-keys=1000", "/b?list-type=2&max-keys=32", "/b/wide/k-000007", "/b?list-type=2&max-keys=1000&prefix=wide%2F"}
	var want [4][32]byte
	call := func(path string) [32]byte {
		resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, path, nil, nil)
		h := sha256.New()
		_, e := io.Copy(h, resp.Body)
		mustOK(t, e)
		mustOK(t, resp.Body.Close())
		if resp.StatusCode != http.StatusOK {
			t.Errorf("signed response status %d", resp.StatusCode)
		}
		var sum [32]byte
		copy(sum[:], h.Sum(nil))
		return sum
	}
	defer ma1376XMLMode.Store(0)
	for i, path := range paths {
		want[i] = call(path)
	}
	run := func(n int, mixed bool) (time.Duration, time.Duration, time.Duration) {
		count := n * 8
		var wg sync.WaitGroup
		wg.Add(n)
		start := make(chan struct{})
		dur := make([]time.Duration, count)
		var lx, other []time.Duration
		tids := make([]int, count)
		for i := range n {
			go func(i int) {
				defer wg.Done()
				<-start
				for j := range 8 {
					slot := i*8 + j
					id := 0
					if mixed {
						id = (i + j) % len(paths)
					}
					t0 := time.Now()
					got := call(paths[id])
					dur[slot] = time.Since(t0)
					tids[slot] = id
					if got != want[id] {
						t.Errorf("signed body mismatch: %s", paths[id])
					}
				}
			}(i)
		}
		t0 := time.Now()
		close(start)
		wg.Wait()
		dt := time.Since(t0)
		for i, d := range dur {
			if tids[i] == 0 || tids[i] == 3 {
				lx = append(lx, d)
			} else {
				other = append(other, d)
			}
		}
		q := func(x []time.Duration) time.Duration {
			if len(x) == 0 {
				return 0
			}
			slices.Sort(x)
			return x[(95*len(x)+99)/100-1]
		}
		return dt, q(lx), q(other)
	}
	for _, n := range []int{1, 4, 16} {
		for _, mixed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-%t", n, mixed), func(t *testing.T) {
				for pair := range 7 {
					for slot := range 2 {
						mode := 2 * ((pair + slot) % 2)
						ma1376XMLMode.Store(int32(mode))
						run(n, mixed)
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						dt, p95, other := run(n, mixed)
						runtime.ReadMemStats(&b)
						t.Logf("MA1379 clients=%d mixed=%t mode=%d pair=%d mean_wall=%d alloc=%d p95_list=%d p95_control=%d", n, mixed, mode, pair, dt.Nanoseconds()/int64(n*8), (b.TotalAlloc-a.TotalAlloc)/uint64(n*8), p95.Nanoseconds(), other.Nanoseconds())
					}
				}
			})
		}
	}
}
