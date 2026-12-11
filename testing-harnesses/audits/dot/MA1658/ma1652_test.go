package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1652CPU(t *testing.T) int64 {
	var u syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return u.Utime.Nano() + u.Stime.Nano()
}

func TestMA1652ScannerOpenHoldout(t *testing.T) {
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
				for pair := range 1 {
					for _, trial := range []bool{true} {
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						c, start := ma1652CPU(t), time.Now()
						if owner {
							s, e = OpenStore(dir)
						} else {
							s, e = openStore(dir, false, true)
						}
						cpu, wall := ma1652CPU(t)-c, time.Since(start).Nanoseconds()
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
						t.Logf("MA1652 row lane=%s owner=%v pair=%d trial=%v units=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d", lane.name, owner, pair, trial, len(units), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, cpu, wall)
					}
				}
			}
		})
	}
}

func TestMA1652ExactCandidateOrder(t *testing.T) {
	for n := range 8 {
		entries := make([]packEntry, 0, 4096)
		for i := range 4096 {
			entries = append(entries, packEntry{sha: sha256.Sum256([]byte(fmt.Sprintf("valid body %d/%d", n, i)))})
		}
		verify := func(want int) {
			t.Helper()
			var set packDigestSet
			set.reset(uint64(len(entries)))
			for i := range entries {
				set.add(&entries[i].sha)
			}
			if got := firstSegmentRepeat(entries, &set); got != want {
				t.Fatalf("first equal digest index %d, want %d", got, want)
			}
		}
		verify(-1)
		entries = append(entries, entries[800+n], entries[100+n])
		verify(4096)
		entries[500+n] = entries[200+n]
		verify(500 + n)
	}
}
