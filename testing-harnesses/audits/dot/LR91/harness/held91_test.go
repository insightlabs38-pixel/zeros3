package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

type meterWriter91 struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w meterWriter91) Write(d []byte) (int, error) {
	n, e := w.ResponseWriter.Write(d)
	w.n.Add(int64(n))
	return n, e
}

func TestLR91MeasuredRetryCost(t *testing.T) {
	for _, q := range []int{0, 128 << 10, 256 << 10, 512 << 10, 1024 << 10} {
		t.Run(fmt.Sprint(q), func(t *testing.T) {
			r := newDF22Remote(t)
			fault := &df22Fault{upstream: r.url}
			var watch atomic.Bool
			var proxyBytes, firstRange, attempts atomic.Int64
			h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if watch.Load() && req.Method == http.MethodGet && req.Header.Get("Range") != "" {
					if attempts.Add(1) == 1 {
						var lo, hi int64
						if n, _ := fmt.Sscanf(req.Header.Get("Range"), "bytes=%d-%d", &lo, &hi); n == 2 && hi >= lo {
							firstRange.Store(hi - lo + 1)
						}
					}
					fault.ServeHTTP(meterWriter91{w, &proxyBytes}, req)
					return
				}
				fault.ServeHTTP(w, req)
			}))
			defer h.Close()
			path := t.TempDir()
			s, e := OpenStore(path)
			if e != nil {
				t.Fatal(e)
			}
			p := make151(t, s, 37311, 17, "blocked")
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s = df23Offload(t, path, r, h.URL)
			defer s.Close()
			rs, e := remoteStoreFor(path)
			if e != nil {
				t.Fatal(e)
			}
			b := rs.snapshot()
			fault.set("short", 1)
			watch.Store(true)
			_, e = s.remoteRecallQuantum91(nil, true, q)
			watch.Store(false)
			if e != nil {
				t.Fatal(e)
			}
			meta := remoteStatsDelta(rs.snapshot(), b)
			if meta.Retries != 1 || attempts.Load() != meta.Gets+1 || proxyBytes.Load()-meta.GetBytes != firstRange.Load()/2 {
				t.Fatalf("retry accounting changed: %d attempts %d GET %d retry %d output %d first bytes", attempts.Load(), meta.Gets, meta.Retries, proxyBytes.Load(), firstRange.Load())
			}
			data, e := os.ReadFile(p.info.path)
			if e != nil || sha256.Sum256(data) != p.want {
				t.Fatal("retry did not reproduce pack", e)
			}
			fmt.Printf("WASTE91\t%d\t%d\t%d\t%d\t%d\n", q, firstRange.Load(), proxyBytes.Load()-meta.GetBytes, attempts.Load(), meta.GetBytes)
		})
	}
}

func TestLR91RawAndNativeHoldouts(t *testing.T) {
	for _, case0 := range []string{"raw", "lzrc"} {
		for _, q := range []int{0, 256 << 10, 512 << 10, 1024 << 10} {
			t.Run(fmt.Sprintf("%s/%d", case0, q), func(t *testing.T) {
				var path string
				var packs []fixture151
				var s *Store
				var e error
				if case0 == "raw" {
					path = t.TempDir()
					s, e = OpenStore(path)
					if e != nil {
						t.Fatal(e)
					}
					packs = append(packs, make151(t, s, 55413, 144, "raw"))
				} else {
					old := smallObjectSegments
					smallObjectSegments = false
					defer func() { smallObjectSegments = old }()
					path = df23Native(t, df23NativeObjs())
					s, e = OpenStore(path)
					if e != nil {
						t.Fatal(e)
					}
					seen := 0
					for _, p := range s.packSnap().packs {
						if p.tier != tierCold {
							continue
						}
						data, e := os.ReadFile(p.path)
						if e != nil {
							t.Fatal(e)
						}
						packs = append(packs, fixture151{p, sha256.Sum256(data)})
						seen += p.dicts
					}
					if seen == 0 {
						t.Fatal("expected a dictionary-bearing pack")
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				r := newDF22Remote(t)
				s = df23Offload(t, path, r, "")
				defer s.Close()
				rs, e := remoteStoreFor(path)
				if e != nil {
					t.Fatal(e)
				}
				b := rs.snapshot()
				t0 := time.Now()
				got, e := s.remoteRecallQuantum91(nil, true, q)
				ns := time.Since(t0).Nanoseconds()
				if e != nil || got.Packs != len(packs) {
					t.Fatal(got, e)
				}
				d := remoteStatsDelta(rs.snapshot(), b)
				for _, p := range packs {
					data, e := os.ReadFile(p.info.path)
					if e != nil || sha256.Sum256(data) != p.want {
						t.Fatal("heldout bytes differ", e)
					}
					if _, _, e = verifyPackFile(p.info.path); e != nil {
						t.Fatal(e)
					}
				}
				fmt.Printf("HELD91\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", case0, q, got.Packs, got.Bytes, d.Gets, d.GetBytes, ns)
			})
		}
	}
}
