package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type http740Stats struct{ connections, active, peak, h1, h2, bytes atomic.Int64 }
type http740Response struct {
	http.ResponseWriter
	n int64
}

func (w *http740Response) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n += int64(n)
	return n, e
}
func (w *http740Response) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *http740Response) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (st *http740Stats) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor == 2 {
			st.h2.Add(1)
		} else if r.ProtoMajor == 1 {
			st.h1.Add(1)
		}
		n := st.active.Add(1)
		for old := st.peak.Load(); n > old && !st.peak.CompareAndSwap(old, n); old = st.peak.Load() {
		}
		defer st.active.Add(-1)
		if r.URL.Path == "/src/cancel" {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(120 * time.Millisecond):
			}
		}
		// Fixed per-request server processing delay, same for every arm.
		time.Sleep(2 * time.Millisecond)
		w := &http740Response{ResponseWriter: out}
		h.ServeHTTP(w, r)
		st.bytes.Add(w.n)
	})
}
func http740Get(ctx context.Context, c *http.Client, url string, creds Credentials, want []byte, h2 bool) error {
	r, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if e != nil {
		return e
	}
	if e = signSigV4Request(r, creds, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
		return e
	}
	res, e := c.Do(r)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	b, e := io.ReadAll(res.Body)
	if e != nil {
		return e
	}
	if res.StatusCode != 200 || !bytes.Equal(b, want) || (res.ProtoMajor == 2) != h2 {
		return fmt.Errorf("protocol/body mismatch %d proto=%s bytes=%d", res.StatusCode, res.Proto, len(b))
	}
	return nil
}
func TestBacklogNativeTLSHTTP740(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_740_ROOT")
	creds := Credentials{AccessKeyID: "LOCALHTTP740", SecretAccessKey: "test-only-http740"}
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "src", "new.go"))
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("src"); e != nil {
				t.Fatal(e)
			}
			data := map[string][]byte{}
			var keys []string
			for i := 0; i < 32; i++ {
				n := (64 + i%5*32) << 10
				off := i * 14897 % (len(raw) - n)
				key := fmt.Sprintf("obj-%02d", i)
				data[key] = raw[off : off+n]
				keys = append(keys, key)
			}
			data["cancel"] = []byte("cancel")
			for k, b := range data {
				release := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("src", k, ing, "application/octet-stream", nil, putCondition{})
				}
				release()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, limit := range []int{4, 2 * maxTransferWorkers} {
				for round := 0; round < 3; round++ {
					for arm := 0; arm < 2; arm++ {
						h2 := (round+arm)%2 != 0
						func() {
							st := &http740Stats{}
							ts := httptest.NewUnstartedServer(st.wrap(NewServer(s, creds, "us-east-1")))
							ts.EnableHTTP2 = true
							ts.TLS = &tls.Config{NextProtos: []string{"h2", "http/1.1"}}
							ts.Config.ConnState = func(_ net.Conn, state http.ConnState) {
								if state == http.StateNew {
									st.connections.Add(1)
								}
							}
							ts.StartTLS()
							defer ts.Close()
							// Use only the owned TLS fixture certificate trust, not InsecureSkipVerify.
							fixture := ts.Client().Transport.(*http.Transport)
							tr := transferHTTPTransport.Clone()
							tr.TLSClientConfig = fixture.TLSClientConfig.Clone()
							if tr.TLSClientConfig.InsecureSkipVerify {
								t.Fatal("unexpected insecure fixture trust")
							}
							tr.Protocols = new(http.Protocols)
							tr.Protocols.SetHTTP1(true)
							tr.Protocols.SetHTTP2(h2)
							tr.MaxConnsPerHost = limit
							tr.MaxIdleConnsPerHost = min(tr.MaxIdleConnsPerHost, limit)
							c := &http.Client{Transport: tr}
							defer tr.CloseIdleConnections()
							runtime.GC()
							var u, v runtime.MemStats
							runtime.ReadMemStats(&u)
							var wg sync.WaitGroup
							start := make(chan struct{})
							errs := make(chan error, 32)
							times := make(chan time.Duration, 128)
							at := time.Now()
							for worker := range 32 {
								wg.Add(1)
								go func(w int) {
									defer wg.Done()
									<-start
									for j := range 4 {
										k := keys[(w+j*7)%len(keys)]
										beg := time.Now()
										e := http740Get(context.Background(), c, ts.URL+"/src/"+k, creds, data[k], h2)
										times <- time.Since(beg)
										if e != nil {
											errs <- e
											return
										}
									}
								}(worker)
							}
							close(start)
							wg.Wait()
							wall := time.Since(at)
							runtime.ReadMemStats(&v)
							close(errs)
							close(times)
							for e := range errs {
								if e != nil {
									t.Fatal(e)
								}
							}
							var lat []time.Duration
							for v := range times {
								lat = append(lat, v)
							}
							slices.Sort(lat)
							if len(lat) != 128 {
								t.Fatal(len(lat))
							}
							if h2 && st.h2.Load() != 128 || !h2 && st.h1.Load() != 128 {
								t.Fatal("wrong actual protocols", st.h1.Load(), st.h2.Load())
							}
							t.Logf("http740 family=%s limit=%d round=%d h2=%v connections=%d active_peak=%d h1=%d h2_requests=%d bytes=%d wall=%s p95=%s alloc=%d", fam, limit, round, h2, st.connections.Load(), st.peak.Load(), st.h1.Load(), st.h2.Load(), st.bytes.Load(), wall, lat[121], v.TotalAlloc-u.TotalAlloc)
							ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
							e := http740Get(ctx, c, ts.URL+"/src/cancel", creds, data["cancel"], h2)
							cancel()
							if e == nil {
								t.Fatal("cancel did not interrupt")
							}
							if e = http740Get(context.Background(), c, ts.URL+"/src/"+keys[0], creds, data[keys[0]], h2); e != nil {
								t.Fatal("exact connection reuse after cancel", e)
							}
						}()
					}
				}
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}
