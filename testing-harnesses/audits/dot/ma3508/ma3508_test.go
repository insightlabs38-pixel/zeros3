package main

import (
	"bytes"
	"crypto/sha256"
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

func TestMA3508SignedNamespaceComposition(t *testing.T) {
	useProductionLayout(t)
	defer ma3508XML.Store(false)
	defer ma3508Unlock.Store(false)
	for _, size := range []int{64, 2048, 4096} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			key := func(i int) string { return fmt.Sprintf("audit-%05d", i) }
			for i := size - 1; i >= 0; i-- {
				mustOK(t, s.createBucketAt(key(i), time.Unix(int64(i)+1735689600, 0).UTC()))
			}
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			get := func() []byte {
				r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/", nil, nil)
				defer r.Body.Close()
				b, e := io.ReadAll(r.Body)
				mustOK(t, e)
				if r.StatusCode != http.StatusOK {
					t.Fatalf("expected signed roster: %s", b)
				}
				return b
			}
			want := sha256.Sum256(get())
			rounds, heads, lists, puts := 10, 128, 16, 16
			if os.Getenv("MA3508_RACE") == "1" {
				rounds, heads, lists, puts = 1, 32, 4, 4
			}
			var phases [10][5]int
			base := [5]int{0, 1, 4, 2, 3}
			for r := 0; r < 5; r++ {
				for p, i := range base {
					phases[r][p] = (r + i) % 5
					phases[r+5][4-p] = (r + i) % 5
				}
			}
			for r := 0; r < rounds; r++ {
				for _, m := range phases[r] {
					ma3508Unlock.Store(m == 1 || m == 3)
					ma3508XML.Store(m == 2 || m == 3)
					type job struct {
						req  *http.Request
						kind int
						body []byte
					}
					modes := [3][]job{}
					b := []byte(fmt.Sprintf("exact audit mutation: %d %d", r, m))
					for k, n := range []int{lists, heads, puts} {
						for i := 0; i < n; i++ {
							method, path := http.MethodGet, "/"
							var body []byte
							if k == 1 {
								method, path = http.MethodHead, "/"+key((17*i)%size)
							}
							if k == 2 {
								method, path = http.MethodPut, "/"+key(0)+fmt.Sprintf("/holdout-%02d", i)
								body = b
							}
							modes[k] = append(modes[k], job{mustSignedRequest(t, signer, method, ts.URL+path, body), k, body})
						}
					}
					var wg sync.WaitGroup
					start := make(chan struct{})
					results := [3][]int64{make([]int64, lists), make([]int64, heads), make([]int64, puts)}
					errs := make(chan error, lists+heads+puts)
					for k, workers := range []int{2, 8, 2} {
						for worker := 0; worker < workers; worker++ {
							wg.Add(1)
							go func() {
								defer wg.Done()
								<-start
								for p := worker; p < len(modes[k]); p += workers {
									item := modes[k][p]
									st := time.Now()
									resp, e := ts.Client().Do(item.req)
									if e != nil {
										errs <- e
										continue
									}
									got, e := io.ReadAll(resp.Body)
									resp.Body.Close()
									results[k][p] = time.Since(st).Nanoseconds()
									if e != nil || resp.StatusCode != http.StatusOK || k == 0 && sha256.Sum256(got) != want {
										errs <- fmt.Errorf("signed operation %d %d status=%d bytes=%d error=%v", k, p, resp.StatusCode, len(got), e)
									}
								}
							}()
						}
					}
					runtime.GC()
					var a, bmem runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					close(start)
					wg.Wait()
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&bmem)
					close(errs)
					for e := range errs {
						t.Fatal(e)
					}
					for i := 0; i < puts; i++ {
						if got := getSyncObjectBytes(t, ts, creds, region, key(0), fmt.Sprintf("holdout-%02d", i)); !bytes.Equal(got, b) {
							t.Fatal("durable concurrent PUT readback mismatch")
						}
					}
					for _, w := range results {
						slices.Sort(w)
					}
					p95 := func(a []int64) int64 { return a[(len(a)-1)*95/100] }
					t.Logf("MA3508 price buckets=%d r=%d mode=%d wallNS=%d bytes=%d allocs=%d listP95=%d headP95=%d putP95=%d lists=%d heads=%d puts=%d", size, r, m, ns, bmem.TotalAlloc-a.TotalAlloc, bmem.Mallocs-a.Mallocs, p95(results[0]), p95(results[1]), p95(results[2]), lists, heads, puts)
				}
			}
		})
	}
	t.Log("MA3508 exact equal fixed signed LIST/HEAD/PUT mix, all full response hashes and durable readbacks")
}
