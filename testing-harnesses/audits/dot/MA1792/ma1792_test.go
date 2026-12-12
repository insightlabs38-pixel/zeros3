package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestMA1792TxnConcurrentOwnedBuffers(t *testing.T) {
	df56Writer(t, true)
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	if !s.txnOn() {
		t.Fatal("fixture requires transaction units")
	}
	mustOK(t, s.CreateBucket("b"))
	data := func(i int) []byte {
		p := make([]byte, 128<<10)
		r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 44})
		_, e := r.Read(p)
		mustOK(t, e)
		return p
	}
	h, sig := newTestServerAndSignerFor(t, s)
	put := func(uri string, p []byte, cond bool) int {
		q := httptest.NewRequest(http.MethodPut, uri, bytes.NewReader(p))
		if cond {
			q.Header.Set("If-None-Match", "*")
		}
		signTestRequest(t, q, sig, uri, "", p, time.Now(), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		return w.Code
	}
	const anchor = "/b/anchor"
	if got := put(anchor, data(1000), true); got != 200 {
		t.Fatal("fixture initial write", got)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for worker := range 8 {
		wg.Go(func() {
			for i := worker; i < 64; i += 8 {
				u := fmt.Sprintf("/b/k%03d", i)
				if got := put(u, data(i), true); got != 200 {
					errs <- fmt.Errorf("put %d got %d", i, got)
					return
				}
				if got := put(anchor, data(100+i), true); got != 412 {
					errs <- fmt.Errorf("conditional repeat %d got %d", i, got)
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	if t.Failed() {
		return
	}
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	h, sig = newTestServerAndSignerFor(t, s)
	for i := -1; i < 64; i++ {
		uri := fmt.Sprintf("/b/k%03d", i)
		j := i
		if i < 0 {
			uri, j = anchor, 1000
		}
		q := httptest.NewRequest(http.MethodGet, uri, nil)
		signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), data(j)) {
			t.Fatalf("reopened data changed %d: %d", i, w.Code)
		}
	}
	rr, e := s.reachabilityScan(false, nil)
	mustOK(t, e)
	if !rr.OK() || rr.CurrentRootCount != 65 {
		t.Fatal("root inventory changed")
	}
}
