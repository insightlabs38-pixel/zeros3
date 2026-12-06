package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestLR91QuantumMatrix(t *testing.T) {
	q := []int{0, 32 << 10, 128 << 10, 256 << 10, 512 << 10, 1024 << 10}
	for caseNumber, c := range []struct {
		name               string
		count, rows, delay int
	}{
		{"many", 12, 2, 0}, {"few", 3, 8, 0}, {"many", 12, 2, 9}, {"few", 3, 8, 9},
	} {
		for rep := range 3 {
			for i := range q {
				quantum := q[(i+2*rep+caseNumber)%len(q)]
				t.Run(fmt.Sprintf("%s/rtt%d/rep%d/q%d", c.name, c.delay, rep, quantum), func(t *testing.T) {
					r := newDF22Remote(t)
					u, e := url.Parse(r.url)
					if e != nil {
						t.Fatal(e)
					}
					proxy := httputil.NewSingleHostReverseProxy(u)
					var armed atomic.Bool
					var calls, largest atomic.Int64
					h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
						raw := req.Header.Get("Range")
						if armed.Load() && req.Method == http.MethodGet && raw != "" {
							calls.Add(1)
							var lo, hi int64
							if n, _ := fmt.Sscanf(raw, "bytes=%d-%d", &lo, &hi); n == 2 && hi >= lo {
								for n := hi - lo + 1; n > largest.Load(); {
									old := largest.Load()
									if n <= old || largest.CompareAndSwap(old, n) {
										break
									}
								}
							}
							if c.delay > 0 {
								timer := time.NewTimer(time.Duration(c.delay) * time.Millisecond)
								defer timer.Stop()
								select {
								case <-req.Context().Done():
									return
								case <-timer.C:
								}
							}
						}
						proxy.ServeHTTP(w, req)
					}))
					defer h.Close()
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					var paths []fixture151
					for j := range c.count {
						paths = append(paths, make151(t, s, 21007+j, c.rows, "blocked"))
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s = df23Offload(t, dir, r, h.URL)
					defer s.Close()
					rs, e := remoteStoreFor(dir)
					if e != nil {
						t.Fatal(e)
					}
					before := rs.snapshot()
					armed.Store(true)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					var rep0 RemoteRecallReport
					if quantum == 0 {
						rep0, e = s.remoteRecall(nil, true)
					} else {
						rep0, e = s.remoteRecallQuantum91(nil, true, quantum)
					}
					ns := time.Since(t0).Nanoseconds()
					runtime.ReadMemStats(&b)
					armed.Store(false)
					if e != nil || rep0.Packs != c.count {
						t.Fatal(rep0, e)
					}
					got := remoteStatsDelta(rs.snapshot(), before)
					if got.Gets != calls.Load() || got.GetBytes <= 0 || largest.Load() <= 0 {
						t.Fatal("missing direct GET evidence", got.Gets, calls.Load(), got.GetBytes)
					}
					for _, p := range paths {
						wire, e := os.ReadFile(p.info.path)
						if e != nil || sha256.Sum256(wire) != p.want {
							t.Fatal("recall mismatch", e)
						}
					}
					fmt.Printf("QUANTUM91\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", c.name, c.delay, rep, quantum, rep0.Packs, rep0.Bytes, ns, b.TotalAlloc-a.TotalAlloc, got.Gets, got.GetBytes, largest.Load())
				})
			}
		}
	}
}

func TestLR91QuantumRefusal(t *testing.T) {
	for _, q := range []int{0, 128 << 10, 512 << 10, 1024 << 10} {
		t.Run(fmt.Sprint(q), func(t *testing.T) {
			r := newDF22Remote(t)
			fault := &df22Fault{upstream: r.url}
			h := httptest.NewServer(fault)
			defer h.Close()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			p := make151(t, s, 28744, 9, "blocked")
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s = df23Offload(t, dir, r, h.URL)
			defer s.Close()
			stub, e := os.ReadFile(p.info.path)
			if e != nil {
				t.Fatal(e)
			}
			side, e := os.ReadFile(remoteSidecarPath(p.info.path))
			if e != nil {
				t.Fatal(e)
			}
			fault.set("corrupt", 1)
			remoteStores.Delete(dir)
			if _, e = s.remoteRecallQuantum91(nil, true, q); e == nil {
				t.Fatal("corrupted recall accepted")
			}
			for path, want := range map[string][]byte{p.info.path: stub, remoteSidecarPath(p.info.path): side} {
				got, e := os.ReadFile(path)
				if e != nil || !bytes.Equal(want, got) {
					t.Fatal("failed recall changed original files", e)
				}
			}
			fault.set("short", 1)
			remoteStores.Delete(dir)
			rs, e := remoteStoreFor(dir)
			if e != nil {
				t.Fatal(e)
			}
			before := rs.snapshot()
			if _, e = s.remoteRecallQuantum91(nil, true, q); e != nil {
				t.Fatal("transient cut didn't recover", e)
			}
			d := remoteStatsDelta(rs.snapshot(), before)
			out, e := os.ReadFile(p.info.path)
			if e != nil || sha256.Sum256(out) != p.want {
				t.Fatal("retry changed result", e)
			}
			fmt.Printf("RETRY91\t%d\t%d\t%d\t%d\n", q, d.Retries, d.Gets, d.GetBytes)
		})
	}
}
