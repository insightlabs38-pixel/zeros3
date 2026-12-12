//go:build linux

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestLR595LifetimeMisclassification(t *testing.T) {
	shared := false
	common := make([]byte, 256<<10)
	_, e := rand.NewChaCha8([32]byte{51, 23}).Read(common)
	mustOK(t, e)
	makeBody := func(i int) []byte {
		p := make([]byte, 384<<10)
		r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 76})
		_, e := r.Read(p)
		mustOK(t, e)
		if shared {
			copy(p, common)
		}
		return p
	}
	type obj struct {
		b string
		i int
	}
	txn := true
	for pair := range 2 {
		for lane := range 4 {
			arm := (pair + lane) % 4
			shared = arm == 3
			bad := 0
			if arm == 1 {
				bad = 1
			}
			if arm == 2 {
				bad = 4
			}
			t.Run(fmt.Sprintf("bad=%d/shared=%t/pair=%d", bad, shared, pair), func(t *testing.T) {
				df56Writer(t, txn)
				base := t.TempDir()
				s, e := OpenStore(base)
				mustOK(t, e)
				defer func() {
					if s != nil {
						mustOK(t, s.Close())
					}
				}()
				if !s.segmentsEnabled() || s.txnOn() != txn {
					t.Fatal("wrong default segment/writer control")
				}
				for _, b := range []string{"short", "long"} {
					mustOK(t, s.CreateBucket(b))
				}
				var sh, lo, order []obj
				for i := range 128 {
					if i%4 == 3 {
						lo = append(lo, obj{"long", i})
					} else {
						sh = append(sh, obj{"short", i})
					}
				}
				for j, o := range sh {
					if j == 4 && bad == 1 {
						order = append(order, lo[0])
					}
					if bad == 4 && j%30 == 4 {
						order = append(order, lo[j/30])
					}
					order = append(order, o)
				}
				order = append(order, lo[bad:]...)
				var splitBytes int64
				start := time.Now()
				for j, o := range order {
					if j == 96+bad {
						size, e := s.segs.rotate(func(_ uint64, _ []packEntry, _ int64) bool { return true })
						mustOK(t, e)
						if size == 0 {
							t.Fatal("boundary rotation was not exercised")
						}
						splitBytes = size
					}
					_, e := s.PutObject(o.b, fmt.Sprintf("obj-%05d", o.i), makeBody(o.i), "application/octet-stream", nil)
					mustOK(t, e)
				}
				took := time.Since(start).Nanoseconds()
				total := func() int64 {
					var b int64
					mustOK(t, filepath.WalkDir(base, func(p string, d os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						st, e := d.Info()
						if e != nil {
							return e
						}
						b += st.Sys().(*syscall.Stat_t).Blocks * 512
						return nil
					}))
					return b
				}
				before := total()
				for _, o := range order {
					if o.b == "short" {
						mustOK(t, s.DeleteObject(o.b, fmt.Sprintf("obj-%05d", o.i)))
					}
				}
				zero := 0
				pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "short", KeepLast: &zero})
				mustOK(t, e)
				mustOK(t, s.ApplyHistoryPrune(&pp))
				_, e = s.gcOffline(true)
				mustOK(t, e)
				post := total()
				rr, e := s.reachabilityScan(false, nil)
				mustOK(t, e)
				if !rr.OK() || rr.CurrentRootCount != 32 {
					t.Fatal("wrong retained set")
				}
				rep, e := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 90, Compress: false, Layout: layoutLocality})
				mustOK(t, e)
				final := total()
				mustOK(t, s.Close())
				s, e = OpenStore(base)
				mustOK(t, e)
				h, sig := newTestServerAndSignerFor(t, s)
				for i := 3; i < 128; i += 4 {
					uri := fmt.Sprintf("/long/obj-%05d", i)
					q := httptest.NewRequest(http.MethodGet, uri, nil)
					q.Header.Set("Range", "bytes=262144-266239")
					signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, q)
					if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), makeBody(i)[262144:266240]) {
						t.Fatal("reopen payload changed", i, w.Code)
					}
				}
				t.Logf("LR595 row bad=%d shared=%t pair=%d ingest_ns=%d initial=%d after_gc=%d after_repack=%d written=%d rotated=%d", bad, shared, pair, took, before, post, final, rep.BytesWritten, splitBytes)
			})
		}
	}
}
