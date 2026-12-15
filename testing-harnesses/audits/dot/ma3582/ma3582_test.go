package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA3582WholeSignedPrefix(t *testing.T) {
	useProductionLayout(t)
	for _, shape := range []string{"raw-immediate", "compressed-settled", "raw-four"} {
		t.Run(shape, func(t *testing.T) {
			compressed := shape == "compressed-settled"
			clients := 1
			if shape == "raw-four" {
				clients = 4
			}
			setDirectPack(t, 1<<20, 1<<20, compressed)
			first := genRandomBytes(8292, (5<<20)+79)
			second := genRandomBytes(8293, (5<<20)+125)
			if compressed {
				for _, b := range [][]byte{first, second} {
					for off := 0; off+4096 <= len(b); off += 4096 {
						for j := 1024; j < 4096; j += 1024 {
							copy(b[off+j:off+j+1024], b[off:off+1024])
						}
					}
				}
			}
			// Give concurrent users independent non-shared input blocks while
			// keeping the total size and repetition addresses fixed.
			var bodies [4][2][]byte
			for c := 0; c < clients; c++ {
				for j, b := range [][]byte{first, second} {
					row := append([]byte(nil), b...)
					for i := range row {
						row[i] ^= byte(c * 49)
					}
					bodies[c][j] = row
				}
			}
			var expectETag [4]string
			for c := 0; c < clients; c++ {
				expectETag[c] = `"` + manualMultipartETag(bodies[c][:]) + `"`
			}
			const region = "us-east-1"
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
			run := func(r, mode int) {
				t.Helper()
				dir, e := os.MkdirTemp(t.TempDir(), "pass")
				mustOK(t, e)
				defer os.RemoveAll(dir)
				s, e := OpenStore(dir)
				mustOK(t, e)
				defer func() { mustOK(t, s.Close()) }()
				ts := httptest.NewServer(NewServer(s, creds, region))
				defer ts.Close()
				mustOK(t, doCreateBucket(t, ts.Client(), ts.URL, signer, "b"))
				ids := make([]string, clients)
				keys := make([]string, clients)
				for c := range ids {
					keys[c] = fmt.Sprintf("obj-%d", c)
					ids[c] = doCreateMultipartUpload(t, ts.Client(), ts.URL, signer, "b", keys[c])
				}
				var ready atomic.Int64
				var wg sync.WaitGroup
				start := make(chan struct{})
				errCh := make(chan string, clients)
				for c := range ids {
					wg.Add(1)
					go func(c int) {
						defer wg.Done()
						<-start
						parts := make([]completedPartXML, 0, 2)
						for i, b := range bodies[c] {
							etag, status, detail := doUploadPart(t, ts.Client(), ts.URL, signer, "b", keys[c], ids[c], i+1, b)
							if status != http.StatusOK {
								errCh <- fmt.Sprintf("signed part %d: %d %s", i, status, detail)
								return
							}
							parts = append(parts, completedPartXML{PartNumber: i + 1, ETag: etag})
							if compressed {
								df78WaitPrefix(t, s, ids[c], i+1)
							}
						}
						s.mu.Lock()
						up := s.uploads[ids[c]]
						if up != nil && up.prefix != nil {
							ready.Add(int64(len(up.prefix.parts)))
						}
						s.mu.Unlock()
						complete, status, detail := doCompleteMultipartUpload(t, ts.Client(), ts.URL, signer, "b", keys[c], ids[c], parts)
						if status != http.StatusOK || complete.ETag != expectETag[c] {
							errCh <- fmt.Sprintf("signed complete %d: %s", status, detail)
						}
					}(c)
				}
				runtime.GC()
				var a, b runtime.MemStats
				ma3582Enable.Store(mode == 1)
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				close(start)
				wg.Wait()
				s.prefixWG.Wait()
				elapsed := time.Since(t0)
				runtime.ReadMemStats(&b)
				close(errCh)
				for e := range errCh {
					t.Error(e)
				}
				if t.Failed() {
					t.FailNow()
				}
				if compressed && ready.Load() != 2 {
					t.Fatal("settled shape did not exercise both prefix parts")
				}
				for c, key := range keys {
					resp := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+key, nil, nil)
					got, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					mustOK(t, e)
					first, second := bodies[c][0], bodies[c][1]
					if resp.StatusCode != http.StatusOK || len(got) != len(first)+len(second) || !bytes.Equal(got[:len(first)], first) || !bytes.Equal(got[len(first):], second) {
						t.Fatal("signed GET changed")
					}
				}
				t.Logf("MA3582 price shape=%s r=%d mode=%d ns=%d alloc=%d clients=%d ready=%d", shape, r, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, clients, ready.Load())
			}
			pairs := 4
			if os.Getenv("MA3582_RACE") == "1" {
				pairs = 1
			}
			for r := 0; r < pairs; r++ {
				seq := []int{0, 1, 2}
				if r%2 != 0 {
					seq = []int{2, 1, 0}
				}
				for _, mode := range seq {
					run(r, mode)
				}
			}
		})
	}
	t.Log("MA3582 exact: allocation pricing with signed staged upload, complete and final reads")
}
