package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA3608SignedForeground(t *testing.T) {
	useProductionLayout(t)
	defer func() { ma3590Detach.Store(false); ma3594Preflight.Store(0); ma3606DelayAlloc.Store(false) }()
	for _, width := range []int{511, 10000} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			mustOK(t, s.CreateBucket("b"))
			seed := bytes.Repeat([]byte("current"), 128)
			_, e = s.PutObject("b", "read", seed, "application/octet-stream", nil)
			mustOK(t, e)
			up := &multipartUpload{bucket: "b", key: "parts", uploadID: "fixture", parts: map[int]*multipartPart{}}
			req := make([]completedPart, 0, width)
			for i := 1; i <= width; i++ {
				e := fmt.Sprintf("%032x", i)
				up.parts[i] = &multipartPart{partNumber: i, etag: e, size: minMultipartPartSize}
				req = append(req, completedPart{PartNumber: i, ETag: `"` + e + `"`})
			}
			s.mu.Lock()
			s.uploads[up.uploadID] = up
			s.mu.Unlock()
			const region = "us-east-1"
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
			ts := httptest.NewServer(NewServer(s, creds, region))
			defer ts.Close()
			rounds := 5
			if os.Getenv("MA3608_RACE") == "1" {
				rounds = 1
			}
			for r := 0; r < rounds; r++ {
				order := []int{0, 1, 2, 3}
				if r%2 != 0 {
					order = []int{3, 2, 1, 0}
				}
				for _, m := range order {
					ma3590Detach.Store(m == 1 || m == 2)
					ma3594Preflight.Store(32)
					ma3606DelayAlloc.Store(m == 2)
					var active atomic.Bool
					var calls atomic.Uint64
					var overlap atomic.Uint64
					started, stop := make(chan struct{}), make(chan struct{})
					backErr := make(chan error, 1)
					go func() {
						var err error
						defer func() { backErr <- err }()
						active.Store(true)
						close(started)
						defer active.Store(false)
						for {
							select {
							case <-stop:
								return
							default:
							}
							parts, _, _, e := s.ma3590CompletionSnapshot("b", "parts", "fixture", req)
							if e != nil || len(parts) != width {
								err = fmt.Errorf("metadata validation changed: len=%d err=%v", len(parts), e)
								return
							}
							calls.Add(1)
						}
					}()
					<-started
					var wg sync.WaitGroup
					ch := make(chan struct {
						path     string
						ns       int64
						code     int
						length   string
						expected int
					}, 48)
					startedAt := time.Now()
					for c := 0; c < 2; c++ {
						wg.Add(1)
						go func(c int) {
							defer wg.Done()
							for i := 0; i < 24; i++ {
								method, path := http.MethodHead, "/b/read"
								var body []byte
								if i%3 == 0 {
									method = http.MethodPut
									path = fmt.Sprintf("/b/w-%d-%d-%d-%d", r, m, c, i)
									body = seed
								}
								if active.Load() {
									overlap.Add(1)
								}
								t0 := time.Now()
								resp := doSignedRequest(t, ts.Client(), ts.URL, signer, method, path, body, nil)
								io.Copy(io.Discard, resp.Body)
								resp.Body.Close()
								ch <- struct {
									path     string
									ns       int64
									code     int
									length   string
									expected int
								}{path, time.Since(t0).Nanoseconds(), resp.StatusCode, resp.Header.Get("Content-Length"), len(body)}
							}
						}(c)
					}
					wg.Wait()
					elapsed := time.Since(startedAt).Nanoseconds()
					close(stop)
					mustOK(t, <-backErr)
					close(ch)
					var read, write []int64
					for got := range ch {
						if got.code != 200 {
							t.Fatalf("%s unexpected %d", got.path, got.code)
						}
						if got.expected == 0 {
							if got.length != strconv.Itoa(len(seed)) {
								t.Fatal("signed HEAD length changed")
							}
							read = append(read, got.ns)
						} else {
							_, body, e := s.GetObject("b", got.path[len("/b/"):])
							mustOK(t, e)
							if !bytes.Equal(body, seed) {
								t.Fatal("signed foreground PUT did not persist exact bytes")
							}
							write = append(write, got.ns)
						}
					}
					if len(read) != 32 || len(write) != 16 || calls.Load() == 0 {
						t.Fatal("incomplete contention observation")
					}
					slices.Sort(read)
					slices.Sort(write)
					t.Logf("MA3608 price n=%d r=%d mode=%d headP95=%d putP95=%d elapsed=%d overlaps=%d validations=%d", width, r, m, read[(95*len(read)+99)/100-1], write[(95*len(write)+99)/100-1], elapsed, overlap.Load(), calls.Load())
				}
			}
		})
	}
	t.Log("MA3608 exact: foreground signed HEAD and PUT paired tails and final bytes")
}
