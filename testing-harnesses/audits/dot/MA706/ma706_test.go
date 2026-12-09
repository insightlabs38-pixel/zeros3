package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestMA706ConcurrentFailedDeletes(t *testing.T) {
	l := newAuthLab(t)
	l.put("one", []byte("one"))
	l.put("two", []byte("two"))
	l.put("keep", []byte("keep"))
	s := l.s
	s.space.ballast = true
	s.keepBallast()
	p := filepath.Join(s.root, spaceBallastName)
	st, e := os.Stat(p)
	mustOK(t, e)
	if st.Sys().(*syscall.Stat_t).Blocks*512 != spaceBallastBytes {
		t.Fatal("missing reserve")
	}
	var faults atomic.Int64
	testJournalFault = func(op string, n int) (int, error) {
		if op == faultJournalWrite {
			if _, e := os.Stat(p); e == nil {
				faults.Add(1)
				return n / 3, syscall.ENOSPC
			}
		}
		return 0, nil
	}
	arrived := make(chan struct{}, 2)
	release := make(chan struct{})
	ma706FailedDelete = func() { arrived <- struct{}{}; <-release }
	srv, signer := newTestServerAndSignerFor(t, s)
	var wg sync.WaitGroup
	stop := false
	defer func() {
		if !stop {
			close(release)
		}
		wg.Wait()
		ma706FailedDelete = nil
		testJournalFault = nil
	}()
	out := make(chan int, 2)
	for _, key := range []string{"one", "two"} {
		req, r, q := mustAuthTestRequest("DELETE", "/b/"+key, nil)
		signTestRequest(t, req, signer, r, q, nil, time.Now(), nil)
		wg.Add(1)
		go func() { defer wg.Done(); rec := httptest.NewRecorder(); srv.ServeHTTP(rec, req); out <- rec.Code }()
	}
	for range 2 {
		select {
		case <-arrived:
		case <-time.After(3 * time.Second):
			t.Fatal("both first attempts did not meet ENOSPC")
		}
	}
	close(release)
	stop = true
	wg.Wait()
	a, b := <-out, <-out
	if a > b {
		a, b = b, a
	}
	present := 0
	for _, k := range []string{"one", "two"} {
		if _, _, e := s.GetObject("b", k); e == nil {
			present++
		}
	}
	got := fmt.Sprintf("%d/%d/present=%d", a, b, present)
	if got != "204/507/present=1" {
		t.Fatalf("changed retry behavior: %s", got)
	}
	if faults.Load() < 1 || faults.Load() > 2 {
		t.Fatalf("unexpected blocked journal writes: %d", faults.Load())
	}
	_, v, e := s.GetObject("b", "keep")
	mustOK(t, e)
	if string(v) != "keep" {
		t.Fatal("unrelated object changed")
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatalf("reserve not released: %v", e)
	}
	t.Logf("signed responses %d/%d, faulted journal writes %d, one failed delete retained", a, b, faults.Load())
}
