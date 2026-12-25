package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type list509Sink struct {
	h                http.Header
	status, n, calls int
	sum              hash.Hash
}

func (w *list509Sink) Header() http.Header         { return w.h }
func (w *list509Sink) WriteHeader(s int)           { w.status = s }
func (w *list509Sink) Write(p []byte) (int, error) { w.n += len(p); w.calls++; return w.sum.Write(p) }
func TestBacklogListStream513(t *testing.T) {
	for _, kind := range []string{"ordinary", "long-escaped", "long-plain", "mixed"} {
		t.Run(kind, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 1000; i++ {
				key := fmt.Sprintf("objects/report-%04d", i)
				if kind == "long-escaped" {
					key = fmt.Sprintf("objects/%04d/%s", i, strings.Repeat("notes & 'review' \"summary\" ", 33))
				}
				if kind == "long-plain" || kind == "mixed" && i%2 == 0 {
					key = fmt.Sprintf("objects/%04d/%s", i, strings.Repeat("project-record-component-", 35))
				}

				b := []byte(fmt.Sprintf("ordinary record %04d", i%64))
				func() {
					defer s.beginOp()()
					ing, x := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
					if x != nil {
						t.Fatal(x)
					}
					if _, x = s.commitIngested("b", key, ing, "text/plain", nil, putCondition{}); x != nil {
						t.Fatal(x)
					}
				}()
			}
			srv := &Server{store: s}
			for _, q := range []string{"list-type=2&prefix=objects%2F&max-keys=1000", "list-type=2&prefix=objects%2F&max-keys=1000&encoding-type=url", "list-type=2&prefix=objects%2F&delimiter=%2F&max-keys=1000", "list-type=2&prefix=objects%2F&max-keys=2"} {
				stock := httptest.NewRecorder()
				srv.legacy511List(stock, "b", q)
				ref := httptest.NewRecorder()
				srv.handleListObjectsV2(ref, "b", q)
				if stock.Code != 200 || stock.Code != ref.Code || stock.Header().Get("Content-Type") != ref.Header().Get("Content-Type") || !bytes.Equal(stock.Body.Bytes(), ref.Body.Bytes()) {
					t.Fatal("exact native ordinary response", q, stock.Code, ref.Code)
				}
				wanted := sha256.Sum256(stock.Body.Bytes())
				bodyN := stock.Body.Len()
				// Wire once per candidate, not just a recorder; same body/status/type and header profile.
				var stockLen int64
				var stockTransfer string
				for _, fast := range []bool{false, true} {
					h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if fast {
							srv.handleListObjectsV2(w, "b", r.URL.RawQuery)
						} else {
							srv.legacy511List(w, "b", r.URL.RawQuery)
						}
					})
					ts := httptest.NewServer(h)
					res, e := ts.Client().Get(ts.URL + "/?" + q)
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.New()
					n, e := io.Copy(sum, res.Body)
					res.Body.Close()
					ts.Close()
					if e != nil || int(n) != bodyN || !bytes.Equal(sum.Sum(nil), wanted[:]) || res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/xml" {
						t.Fatal("exact wire", e, n)
					}
					if !fast {
						stockLen = res.ContentLength
						stockTransfer = fmt.Sprint(res.TransferEncoding)
					} else if stockLen != res.ContentLength || stockTransfer != fmt.Sprint(res.TransferEncoding) {
						t.Fatal("native wire header profile changed", q, stockLen, res.ContentLength, stockTransfer, res.TransferEncoding)
					}
					t.Logf("wire kind=%s q=%q fast=%t bytes=%d content_length=%d transfer=%v", kind, q, fast, n, res.ContentLength, res.TransferEncoding)
				}
				for rep := 0; rep < 6; rep++ {
					for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
						w := &list509Sink{h: make(http.Header), sum: sha256.New()}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						c0 := cpu513()
						if fast {
							srv.handleListObjectsV2(w, "b", q)
						} else {
							srv.legacy511List(w, "b", q)
						}
						dt := time.Since(at)
						dc := cpu513() - c0
						runtime.ReadMemStats(&b)
						if w.status != 200 || w.n != bodyN || !bytes.Equal(w.sum.Sum(nil), wanted[:]) {
							t.Fatal("exact measured response", q)
						}
						t.Logf("kind=%s q=%q rep=%d fast=%t bytes=%d writes=%d wall=%s cpu=%s alloc=%d", kind, q, rep, fast, w.n, w.calls, dt, dc, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
			// Independent ordinary concurrent exact page reads on both valid shapes.
			q := "list-type=2&prefix=objects%2F&max-keys=1000"
			stock := httptest.NewRecorder()
			srv.legacy511List(stock, "b", q)
			want := sha256.Sum256(stock.Body.Bytes())
			var wg sync.WaitGroup
			for i := 0; i < 6; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for j := 0; j < 3; j++ {
						w := &list509Sink{h: make(http.Header), sum: sha256.New()}
						srv.handleListObjectsV2(w, "b", q)
						if w.status != 200 || w.n != stock.Body.Len() || !bytes.Equal(w.sum.Sum(nil), want[:]) {
							t.Error("concurrent native page differs")
							return
						}
					}
				}()
			}
			wg.Wait()

			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native store proof", e, v.Issues)
			}
		})
	}
}

func cpu513() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
