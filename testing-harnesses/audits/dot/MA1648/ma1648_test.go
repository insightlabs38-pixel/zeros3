package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1648CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA1648TransactionWindows(t *testing.T) {
	defer func() { ma1648Experiment = 0 }()
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	df56Writer(t, true)
	old := segMinSealBytes
	segMinSealBytes = 64 << 20
	t.Cleanup(func() { segMinSealBytes = old })
	for _, lane := range []struct {
		name   string
		n, max int
	}{{"dedup", 2048, 0}, {"mixed", 256, 24 << 10}, {"wide", 80, 96 << 10}} {
		t.Run(lane.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			var expected []byte
			for i := range lane.n {
				body := []byte("common short published body")
				if lane.max != 0 && i%3 != 0 {
					body = b4Body(17222+i*509, min(lane.max, (i%13+1)*lane.max/10))
				}
				_, e = s.PutObject("b", fmt.Sprintf("o%05d", i), body, "application/octet-stream", nil)
				mustOK(t, e)
				if i == lane.n-1 {
					expected = body
				}
			}
			f := s.formatSnapshot()
			mustOK(t, s.Close())
			verified, e := txnUnitsOf(dir, f, false, nil)
			mustOK(t, e)
			if len(verified) < lane.n {
				t.Fatal("fixture not on unsealed native publication", len(verified))
			}
			for pair := range 7 {
				for shift := range 3 {
					arm := (pair + shift) % 3
					ma1648Experiment = arm
					ma1648Ops.Store(0)
					ma1648Bytes.Store(0)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu := ma1648CPU(t)
					got, e := txnUnitsOf(dir, f, false, nil)
					elapsed := ma1648CPU(t) - cpu
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if !reflect.DeepEqual(verified, got) {
						t.Fatal("exact authenticated units changed")
					}
					t.Logf("MA1648 row lane=%s pair=%d arm=%d units=%d ops=%d bytes=%d alloc=%d cpu_ns=%d", lane.name, pair, arm, len(got), ma1648Ops.Load(), ma1648Bytes.Load(), b.TotalAlloc-a.TotalAlloc, elapsed)
				}
			}
			s, e = OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			h, signer := newTestServerAndSignerFor(t, s)
			uri := fmt.Sprintf("/b/o%05d", lane.n-1)
			req := httptest.NewRequest(http.MethodGet, uri, nil)
			signTestRequest(t, req, signer, uri, "", nil, time.Now(), nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), expected) {
				t.Fatal("valid signed reopened body changed", w.Code)
			}
		})
	}
}
