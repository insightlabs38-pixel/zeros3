package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type desc508Stats struct{ In, Out, Calls int64 }
type desc508Count struct {
	sync.Mutex
	stats desc508Stats
}
type desc508Writer struct {
	http.ResponseWriter
	n int64
}

func (w *desc508Writer) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n += int64(n)
	return n, e
}
func (w *desc508Writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (c *desc508Count) handler(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != nativeBatchDescribe {
			inner.ServeHTTP(w, r)
			return
		}
		o := &desc508Writer{ResponseWriter: w}
		inner.ServeHTTP(o, r)
		c.Lock()
		c.stats.Calls++
		c.stats.In += max(r.ContentLength, 0)
		c.stats.Out += o.n
		c.Unlock()
	})
}
func (c *desc508Count) take() desc508Stats {
	c.Lock()
	defer c.Unlock()
	v := c.stats
	c.stats = desc508Stats{}
	return v
}
func TestBacklogDescriptor508(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{4096, 32768} {
		func() {
			src, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer src.Close()
			if e = src.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			want := map[string][]byte{}
			for i := 0; i < 300; i++ {
				k := fmt.Sprintf("cur/data-%04d", i)
				off := i * 7919 % (len(raw) - size)
				body := bytes.Clone(raw[off : off+size])
				copy(body, fmt.Sprintf("revision-%06d", i))
				func() {
					defer src.beginOp()()
					ing, x := src.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
					if x != nil {
						t.Fatal(x)
					}
					if _, x = src.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{}); x != nil {
						t.Fatal(x)
					}
				}()
				want[k] = body
			}
			creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
			var sc desc508Count
			ss := httptest.NewServer(sc.handler(NewServer(src, creds, defaultRegion)))
			defer ss.Close()
			for rep := 0; rep < 2; rep++ {
				for _, prefer := range []bool{rep%2 == 1, rep%2 == 0} {
					func() {
						dst, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						defer dst.Close()
						if e = dst.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						var dc desc508Count
						ds := httptest.NewServer(dc.handler(NewServer(dst, creds, defaultRegion)))
						defer ds.Close()
						cfg := namespaceReplicateConfig{Source: syncClientConfig{Endpoint: ss.URL, Bucket: "b", Creds: creds, Region: defaultRegion}, SourcePrefix: "cur", Dest: syncClientConfig{Endpoint: ds.URL, Bucket: "b", Creds: creds, Region: defaultRegion}, DestPrefix: "cur", PreferAuthority: prefer, NativeBatch: true, IfUnchanged: true}
						for _, phase := range []string{"fresh", "unchanged"} {
							sc.take()
							dc.take()
							at := time.Now()
							res, e := replicateNamespace(cfg)
							dt := time.Since(at)
							a, b := sc.take(), dc.take()
							if e != nil || !res.OK() || res.Discovered != 300 {
								t.Fatal("ordinary replication", e, res)
							}
							if a.Calls == 0 || b.Calls == 0 {
								t.Fatal("native batch descriptors not exercised", a, b)
							}
							for k, v := range want {
								_, m, e := dst.headServed("b", k)
								if e != nil {
									t.Fatal(k, e)
								}
								got, e := dst.readServedRange(m, 0, int64(len(v)))
								if e != nil || !bytes.Equal(v, got) {
									t.Fatal("ordinary replicated bytes", k, e)
								}
							}
							t.Logf("size=%d rep=%d prefer=%t phase=%s total_objects=%d replicated=%d source_calls=%d source_req=%d source_resp=%d dest_calls=%d dest_req=%d dest_resp=%d wall=%s", size, rep, prefer, phase, res.Discovered, res.Replicated, a.Calls, a.In, a.Out, b.Calls, b.In, b.Out, dt)
						}
						v, e := dst.Verify(true)
						if e != nil || !v.OK() {
							t.Fatal("native verification", e, v.Issues)
						}
					}()
				}
			}
		}()
	}
}
