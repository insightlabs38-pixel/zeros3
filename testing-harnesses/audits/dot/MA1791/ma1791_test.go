//go:build linux

package main

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestMA1791ReuseTxnPutBuffers(t *testing.T) {
	defer func() { ma1791Recycle = false }()
	type lane struct {
		name             string
		n, size, clients int
		txn              bool
	}
	for _, l := range []lane{
		{"txn-medium-serial", 96, 384 << 10, 1, true},
		{"txn-medium-parallel", 96, 384 << 10, 6, true},
		{"txn-small-parallel", 128, 32 << 10, 6, true},
		{"split-control", 96, 384 << 10, 6, false},
	} {
		parts := make([][]byte, l.n)
		for i := range parts {
			p := make([]byte, l.size)
			r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 31})
			_, e := r.Read(p)
			mustOK(t, e)
			parts[i] = p
		}
		for pair := range 3 {
			for step := range 2 {
				ma1791Recycle = (pair+step)%2 != 0
				t.Run(fmt.Sprintf("%s/%d/%t", l.name, pair, ma1791Recycle), func(t *testing.T) {
					df56Writer(t, l.txn)
					root := t.TempDir()
					s, e := OpenStore(root)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					if s.txnOn() != l.txn {
						t.Fatalf("bad transaction control: %v got %v", l.txn, s.txnOn())
					}
					mustOK(t, s.CreateBucket("b"))
					h, sig := newTestServerAndSignerFor(t, s)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var wg sync.WaitGroup
					errs := make(chan error, l.clients)
					for c := range l.clients {
						wg.Go(func() {
							for i := c; i < l.n; i += l.clients {
								uri := fmt.Sprintf("/b/obj-%04d", i)
								p := parts[i]
								q := httptest.NewRequest(http.MethodPut, uri, bytes.NewReader(p))
								signTestRequest(t, q, sig, uri, "", p, time.Now(), nil)
								w := httptest.NewRecorder()
								h.ServeHTTP(w, q)
								if w.Code != 200 || w.Header().Get("ETag") != fmt.Sprintf("\"%x\"", md5.Sum(p)) {
									errs <- fmt.Errorf("normal put changed: %d %s", w.Code, w.Body.String())
									return
								}
							}
						})
					}
					wg.Wait()
					close(errs)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					for e := range errs {
						t.Fatal(e)
					}
					mustOK(t, s.Close())
					s, e = OpenStore(root)
					mustOK(t, e)
					h, sig = newTestServerAndSignerFor(t, s)
					for i, p := range parts {
						uri := fmt.Sprintf("/b/obj-%04d", i)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), p) {
							t.Fatal("whole exact bytes failed", i, w.Code)
						}
					}
					t.Logf("MA1791 row lane=%s pair=%d recycle=%t ns=%d alloc=%d mallocs=%d exact=%d", l.name, pair, ma1791Recycle, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, l.n)
				})
			}
		}
	}
}
