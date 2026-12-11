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

func ma1657CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA1657StartupWorkspaceEndToEnd(t *testing.T) {
	defer func() { ma1644Experiment = 0; ma1649Trial = false; ma1650Trial = false }()
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j1")
	df56Writer(t, true)
	old := segMinSealBytes
	segMinSealBytes = 64 << 20
	t.Cleanup(func() { segMinSealBytes = old })
	for _, lane := range []struct {
		name string
		rows int
	}{{"dense", 6144}, {"wide", 280}} {
		t.Run(lane.name, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			var last []byte
			for i := range lane.rows {
				b := []byte("copy of a durable release body")
				if lane.name == "wide" && i >= 114 && i%3 != 0 {
					b = b4Body(3327+128*i, (24+i%10*7)<<10)
				}
				_, e = s.PutObject("b", fmt.Sprintf("release/dir-%02d/item-%06d", i%31, i), b, "application/octet-stream", nil)
				mustOK(t, e)
				if i == lane.rows-1 {
					last = b
				}
			}
			mustOK(t, s.nsConsolidate(true))
			format := s.formatSnapshot()
			mustOK(t, s.Close())
			units, e := txnUnitsOf(dir, format, false, nil)
			mustOK(t, e)
			if len(units) < lane.rows {
				t.Fatal("no unsealed confirmed units")
			}
			for _, owner := range []bool{true, false} {
				for pair := range 10 {
					for step := range 3 {
						arm := (pair + step) % 3
						ma1644Experiment = 0
						if arm > 0 {
							ma1644Experiment = 3
						}
						ma1649Trial, ma1650Trial = arm == 2, arm == 2
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						c, start := ma1657CPU(t), time.Now()
						if owner {
							s, e = OpenStore(dir)
						} else {
							s, e = openStore(dir, false, true)
						}
						cpu, wall := ma1657CPU(t)-c, time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						if s.ns.gen == nil {
							t.Fatal("checkpoint not adopted")
						}
						h, signer := newTestServerAndSignerFor(t, s)
						i := lane.rows - 1
						uri := fmt.Sprintf("/b/release/dir-%02d/item-%06d", i%31, i)
						q := httptest.NewRequest(http.MethodGet, uri, nil)
						signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
						w := httptest.NewRecorder()
						h.ServeHTTP(w, q)
						if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), last) {
							t.Fatal("signed reopen changed", w.Code)
						}
						mustOK(t, s.Close())
						t.Logf("MA1657 row lane=%s owner=%v pair=%d arm=%d units=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d", lane.name, owner, pair, arm, len(units), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cpu, wall)
					}
				}
			}
		})
	}
}
