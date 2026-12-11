package main

// DF78 multipart lifecycle workloads, served in process through the S3
// handlers (server work only). They use only interfaces that predate DF78, so
// the same file builds baseline and candidate binaries for interleaved A/B.
// cpu-ns/op is process CPU (all goroutines, user+sys) per lifecycle.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func df78Split(body []byte, cuts []int) [][]byte {
	var parts [][]byte
	prev := 0
	for _, c := range cuts {
		parts = append(parts, body[prev:c])
		prev = c
	}
	return append(parts, body[prev:])
}

// df78Cuts returns np-1 misaligned seams: parts of 5 MiB plus up to 1 MiB.
func df78Cuts(np int, seed uint64) (cuts []int, size int) {
	r := rand.New(rand.NewPCG(seed, 78))
	off := 0
	for range np - 1 {
		off += minMultipartPartSize + r.IntN(1<<20)
		cuts = append(cuts, off)
	}
	return cuts, off + minMultipartPartSize
}

// df78Do serves q and returns the recorder, failing on an unexpected status.
func df78Do(b testing.TB, srv *Server, q *http.Request, want int) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, q)
	if w.Code != want {
		b.Fatalf("%s %s: %d %s", q.Method, q.URL, w.Code, w.Body.String())
	}
	return w
}

// df78Req signs q with UNSIGNED-PAYLOAD (an SDK over TLS) or the exact
// payload hash (signed).
func df78Req(b testing.TB, r *df57Rig, method, target string, body []byte, signed bool) *http.Request {
	if signed {
		return r.req(b.(*testing.B), method, target, body)
	}
	q := httptest.NewRequest(method, target, bytes.NewReader(body))
	if err := signSigV4Request(q, r.creds, "us-east-1", "UNSIGNED-PAYLOAD", r.now); err != nil {
		b.Fatal(err)
	}
	return q
}

type df78Initiate struct {
	UploadId string `xml:"UploadId"`
}

type df78CopyResult struct {
	ETag string `xml:"ETag"`
}

// df78Lifecycle runs one multipart upload of parts (conc at a time) or of
// copies of ranges of /bkt/src, then completes it.
func df78Lifecycle(b *testing.B, r *df57Rig, key string, parts [][]byte, ranges [][2]int, conc int, signed bool) {
	w := df78Do(b, r.srv, df78Req(b, r, http.MethodPost, "/bkt/"+key+"?uploads", nil, true), http.StatusOK)
	var init df78Initiate
	if err := xml.Unmarshal(w.Body.Bytes(), &init); err != nil {
		b.Fatal(err)
	}
	n := len(parts) + len(ranges)
	etags := make([]string, n)
	var wg sync.WaitGroup
	next := make(chan int, n)
	for i := range n {
		next <- i
	}
	close(next)
	for range conc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				target := fmt.Sprintf("/bkt/%s?partNumber=%d&uploadId=%s", key, i+1, init.UploadId)
				if ranges != nil {
					q := df78Req(b, r, http.MethodPut, target, nil, true)
					q.Header.Set("X-Amz-Copy-Source", "/bkt/src")
					q.Header.Set("X-Amz-Copy-Source-Range", fmt.Sprintf("bytes=%d-%d", ranges[i][0], ranges[i][1]))
					if err := signSigV4Request(q, r.creds, "us-east-1", q.Header.Get("X-Amz-Content-Sha256"), r.now); err != nil {
						b.Error(err)
						return
					}
					w := df78Do(b, r.srv, q, http.StatusOK)
					var res df78CopyResult
					if err := xml.Unmarshal(w.Body.Bytes(), &res); err != nil {
						b.Error(err)
						return
					}
					etags[i] = res.ETag
					continue
				}
				w := df78Do(b, r.srv, df78Req(b, r, http.MethodPut, target, parts[i], signed), http.StatusOK)
				etags[i] = w.Header().Get("Etag")
			}
		}()
	}
	wg.Wait()
	var x strings.Builder
	x.WriteString("<CompleteMultipartUpload>")
	for i, e := range etags {
		fmt.Fprintf(&x, "<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", i+1, e)
	}
	x.WriteString("</CompleteMultipartUpload>")
	df78Do(b, r.srv, df78Req(b, r, http.MethodPost, "/bkt/"+key+"?uploadId="+init.UploadId, []byte(x.String()), true), http.StatusOK)
}

// BenchmarkDF78Lifecycle: UploadPart x parts (conc concurrent) + Complete
// over HTTP. data=novel: a new object every iteration; repeat: the same.
func BenchmarkDF78Lifecycle(b *testing.B) {
	for _, np := range []int{2, 8} {
		for _, payload := range []string{"unsigned", "signed"} {
			for _, conc := range []int{1, 4} {
				for _, data := range []string{"novel", "repeat"} {
					b.Run(fmt.Sprintf("parts=%d/payload=%s/conc=%d/data=%s", np, payload, conc, data), func(b *testing.B) {
						r := newDF57Rig(b)
						cuts, size := df78Cuts(np, uint64(np))
						body := df57Body(uint64(np)<<9, size)
						parts := df78Split(body, cuts)
						b.SetBytes(int64(size))
						b.ReportAllocs()
						b.ResetTimer()
						c0 := df59CPU()
						for i := range b.N {
							if data == "novel" {
								for _, p := range parts {
									p[0], p[1] = byte(i), byte(i>>8)
								}
							}
							df78Lifecycle(b, r, fmt.Sprintf("k%d", i), parts, nil, conc, payload == "signed")
						}
						b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
					})
				}
			}
		}
	}
}

// BenchmarkDF78CopyPart: UploadPartCopy of np misaligned ranges of a stored
// 64 MiB object (conc concurrent) + Complete.
func BenchmarkDF78CopyPart(b *testing.B) {
	for _, np := range []int{1, 8} {
		for _, conc := range []int{1, 4} {
			b.Run(fmt.Sprintf("parts=%d/conc=%d", np, conc), func(b *testing.B) {
				r := newDF57Rig(b)
				const srcSize = 64 << 20
				r.do(b, r.req(b, http.MethodPut, "/bkt/src", df57Body(0x78c, srcSize)), http.StatusOK)
				var ranges [][2]int
				if np == 1 {
					ranges = [][2]int{{0, srcSize - 1}}
				} else {
					cuts, _ := df78Cuts(np, 0x78)
					prev := 1000
					for _, c := range cuts {
						ranges = append(ranges, [2]int{prev, c - 1})
						prev = c
					}
					ranges = append(ranges, [2]int{prev, srcSize - 1})
				}
				total := 0
				for _, rg := range ranges {
					total += rg[1] - rg[0] + 1
				}
				b.SetBytes(int64(total))
				b.ReportAllocs()
				b.ResetTimer()
				c0 := df59CPU()
				for i := range b.N {
					df78Lifecycle(b, r, fmt.Sprintf("c%d", i), nil, ranges, conc, true)
				}
				b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}

// BenchmarkDF78CompleteOnly: CompleteMultipartUpload alone, parts uploaded
// through the store outside timing (no DF78 knobs: builds on the baseline).
func BenchmarkDF78CompleteOnly(b *testing.B) {
	for _, np := range []int{2, 8, 32} {
		for _, data := range []string{"novel", "repeat"} {
			b.Run(fmt.Sprintf("parts=%d/data=%s", np, data), func(b *testing.B) {
				store, err := OpenStore(b.TempDir())
				if err != nil {
					b.Fatal(err)
				}
				defer store.Close()
				store.writeMultipartAdopt = false
				if err := store.CreateBucket("b"); err != nil {
					b.Fatal(err)
				}
				cuts, size := df78Cuts(np, uint64(np))
				body := df57Body(uint64(np)<<8, size)
				parts := df78Split(body, cuts)
				b.SetBytes(int64(size))
				b.ReportAllocs()
				var cpu int64
				b.ResetTimer()
				for i := range b.N {
					b.StopTimer()
					key := fmt.Sprintf("k%d", i)
					id, err := store.CreateMultipartUpload("b", key, "", nil)
					if err != nil {
						b.Fatal(err)
					}
					var done []completedPart
					for n, p := range parts {
						if data == "novel" {
							p[0] = byte(i)
						}
						etag, err := store.UploadPart("b", key, id, n+1, p)
						if err != nil {
							b.Fatal(err)
						}
						done = append(done, completedPart{PartNumber: n + 1, ETag: etag})
					}
					b.StartTimer()
					c0 := df59CPU()
					if _, _, err := store.CompleteMultipartUpload("b", key, id, done); err != nil {
						b.Fatal(err)
					}
					cpu += df59CPU() - c0
				}
				b.ReportMetric(float64(cpu)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}

// BenchmarkDF78CompletePar: clients concurrent completions of distinct
// uploads of the same 8 parts (prepared outside timing; repeated content).
func BenchmarkDF78CompletePar(b *testing.B) {
	for _, clients := range []int{2, 4, 8} {
		b.Run(fmt.Sprintf("clients=%d", clients), func(b *testing.B) {
			store, err := OpenStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			defer store.Close()
			store.writeMultipartAdopt = false
			if err := store.CreateBucket("b"); err != nil {
				b.Fatal(err)
			}
			cuts, size := df78Cuts(8, 8)
			parts := df78Split(df57Body(8<<8, size), cuts)
			type up struct {
				key, id string
				done    []completedPart
			}
			ups := make([]up, b.N)
			for i := range ups {
				ups[i].key = fmt.Sprintf("k%d", i)
				if ups[i].id, err = store.CreateMultipartUpload("b", ups[i].key, "", nil); err != nil {
					b.Fatal(err)
				}
				for n, p := range parts {
					etag, err := store.UploadPart("b", ups[i].key, ups[i].id, n+1, p)
					if err != nil {
						b.Fatal(err)
					}
					ups[i].done = append(ups[i].done, completedPart{PartNumber: n + 1, ETag: etag})
				}
			}
			next := make(chan int, b.N)
			for i := range b.N {
				next <- i
			}
			close(next)
			b.SetBytes(int64(size))
			b.ResetTimer()
			c0 := df59CPU()
			var wg sync.WaitGroup
			for range clients {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := range next {
						if _, _, err := store.CompleteMultipartUpload("b", ups[i].key, ups[i].id, ups[i].done); err != nil {
							b.Error(err)
						}
					}
				}()
			}
			wg.Wait()
			b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
		})
	}
}
