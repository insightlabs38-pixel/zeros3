package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1644CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA1646ConfirmedPublicationUnits(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	df56Writer(t, true)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	if !s.txnOn() {
		t.Fatal("no transaction publication")
	}
	body := []byte("one pinned exact content body")
	for i := range 1024 {
		name := fmt.Sprintf("volatile-subtree/object-%04d", i)
		_, e = s.PutObject("b", name, body, "text/plain", nil)
		mustOK(t, e)
	}
	mustOK(t, s.nsConsolidate(true))
	format := s.formatSnapshot()
	mustOK(t, s.Close())
	units, e := txnUnitsOf(dir, format, false, nil)
	mustOK(t, e)
	if len(units) < 512 {
		t.Fatal("not enough unsealed units", len(units))
	}
	for _, owner := range []bool{true, false} {
		for round := range 1 {
			for k := range 1 {
				arm := (round + k) % 4
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu := ma1644CPU(t)
				if owner {
					s, e = OpenStore(dir)
				} else {
					s, e = openStore(dir, false, true)
				}
				ns := ma1644CPU(t) - cpu
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if s.ns.gen == nil {
					t.Fatal("checkpoint not adopted")
				}
				h, signer := newTestServerAndSignerFor(t, s)
				uri := "/b/volatile-subtree/object-1023"
				q := httptest.NewRequest(http.MethodGet, uri, nil)
				signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, q)
				if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), body) {
					t.Fatal("valid reopened unit content changed", w.Code)
				}
				mustOK(t, s.Close())
				measured, e := txnUnitsOf(dir, format, false, nil)
				mustOK(t, e)
				if len(measured) != len(units) {
					t.Fatal("reopen removed unsealed units")
				}
				for i, x := range measured {
					y := units[i]
					if x.off != y.off || x.first != y.first || x.n != y.n || !bytes.Equal(x.tail, y.tail) || !bytes.Equal(x.frames, y.frames) {
						t.Fatal("verified unit changed", i)
					}
				}
				t.Logf("MA1646 row owner=%v round=%d arm=%d units=%d alloc=%d count=%d cpu_ns=%d", owner, round, arm, len(units), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ns)
			}
		}
	}
}
