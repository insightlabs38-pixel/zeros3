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

func TestLR594SegmentLifetimeOrdering(t *testing.T) {
	makeBody := func(i int) []byte {
		p := make([]byte, 384<<10)
		r := rand.NewChaCha8([32]byte{byte(i), byte(i >> 8), 76})
		_, e := r.Read(p)
		mustOK(t, e)
		return p
	}
	type obj struct {
		b string
		i int
	}
	for _, txn := range []bool{false, true} {
		for pair := range 2 {
			for lane := range 3 {
				arm := (pair + lane) % 3
				t.Run(fmt.Sprintf("txn=%v/pair=%d/arm=%d", txn, pair, arm), func(t *testing.T) {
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
					var order []obj
					for i := range 128 {
						if arm == 0 {
							b := "short"
							if i%4 == 3 {
								b = "long"
							}
							order = append(order, obj{b, i})
						} else if i%4 != 3 {
							order = append(order, obj{"short", i})
						}
					}
					if arm != 0 {
						for i := 3; i < 128; i += 4 {
							order = append(order, obj{"long", i})
						}
					}
					var splitBytes int64
					start := time.Now()
					for j, o := range order {
						if arm == 2 && j == 96 {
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
					t.Logf("LR594 row txn=%t pair=%d arm=%d ingest_ns=%d initial=%d after_gc=%d after_repack=%d written=%d rotated=%d", txn, pair, arm, took, before, post, final, rep.BytesWritten, splitBytes)
				})
			}
		}
	}
}
