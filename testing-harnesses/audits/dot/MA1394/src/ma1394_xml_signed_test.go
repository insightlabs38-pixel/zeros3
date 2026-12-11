package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA1394SignedSizing(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, shape := range []string{"short-ascii", "escaped", "safe-tail"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			for i := range 1120 {
				k := fmt.Sprintf("tree/k-%06d", i)
				switch shape {
				case "long-ascii":
					k += strings.Repeat("Abc~.01", 31)
				case "escaped":
					k += strings.Repeat(" é+日本& ", 19)
				case "escaped-tail":
					if i%19 == 15 {
						k += strings.Repeat(" ø?+中文 ", 59)
					}
				case "safe-tail":
					if i%19 == 15 {
						k += strings.Repeat("Abc~.01", 80)
					}
				}
				_, e = s.PutObject("b", k, df72Text(i+3000, 1024), "text/plain", nil)
				mustOK(t, e)
				_, _, e = s.HeadObject("b", k)
				mustOK(t, e)
			}
			s.sealSegments()
			creds := Credentials{AccessKeyID: "AKIAMA1394LOCAL001", SecretAccessKey: "MA1394LocalFixtureOnly000000000000"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer server.Close()
			defer ma1392SizeMode.Store(0)
			call := func() (sum [32]byte, size int64) {
				r := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000&encoding-type=url", nil, nil)
				h := sha256.New()
				size, e := io.Copy(h, r.Body)
				mustOK(t, e)
				mustOK(t, r.Body.Close())
				if r.StatusCode != 200 {
					t.Errorf("status %d", r.StatusCode)
				}
				copy(sum[:], h.Sum(nil))
				return sum, size
			}
			want, expectBytes := call()
			for _, aa := range []bool{true, false} {
				for _, n := range []int{1, 4} {
					for pair := range 9 {
						for slot := range 2 {
							mode := 2 * ((pair + slot) % 2)
							actual := mode
							if aa {
								actual = 0
							}
							ma1392SizeMode.Store(int32(actual))
							for range 2 {
								sum, sz := call()
								if sum != want || sz != expectBytes {
									t.Fatal("response changed")
								}
							}
							durations := make([]time.Duration, 8*n)
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							var wg sync.WaitGroup
							wg.Add(n)
							start := make(chan struct{})
							for i := range n {
								go func(i int) {
									defer wg.Done()
									<-start
									for j := range 8 {
										t0 := time.Now()
										sum, sz := call()
										durations[i*8+j] = time.Since(t0)
										if sum != want || sz != expectBytes {
											t.Error("signed response changed")
										}
									}
								}(i)
							}
							t0 := time.Now()
							close(start)
							wg.Wait()
							dt := time.Since(t0)
							runtime.ReadMemStats(&b)
							slices.Sort(durations)
							p95 := durations[(95*len(durations)+99)/100-1]
							t.Logf("MA1394 shape=%s clients=%d aa=%t mode=%d pair=%d mean=%d p95=%d alloc=%d bytes=%d gc=%d", shape, n, aa, mode, pair, dt.Nanoseconds()/int64(8*n), p95.Nanoseconds(), (b.TotalAlloc-a.TotalAlloc)/uint64(8*n), expectBytes, b.NumGC-a.NumGC)
						}
					}
				}
			}
		})
	}
}
