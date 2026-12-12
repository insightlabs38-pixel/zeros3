//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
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

func TestLR596RepackThresholdRetention(t *testing.T) {
	corpus, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(corpus)) != "78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9" {
		t.Fatal("incorrect corpus bytes")
	}
	df56Writer(t, true)
	for _, authentic := range []bool{false, true} {
		data := func(g, i int) []byte {
			p := make([]byte, 384<<10)
			r := rand.NewChaCha8([32]byte{byte(g), byte(i), 61})
			if !authentic {
				_, e := r.Read(p)
				mustOK(t, e)
				return p
			}
			off := (i*391013 + (g/2)*519289) % (len(corpus) - len(p))
			copy(p, corpus[off:off+len(p)])
			// One deterministic small edit per version; preserve most authentic
			// content and some cross-cohort chunk ownership.
			at := 8192 + (g%2)*32768
			_, e := r.Read(p[at : at+2048])
			mustOK(t, e)
			return p
		}
		for repeat := range 2 {
			for arm := range 3 {
				threshold := []int{50, 75, 90}[(arm+repeat)%3]
				t.Run(fmt.Sprintf("source=%t/repeat=%d/threshold=%d", authentic, repeat, threshold), func(t *testing.T) {
					base := t.TempDir()
					s, e := OpenStore(base)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					if !s.txnOn() || !s.segmentsEnabled() {
						t.Fatal("expected native unified segment layout")
					}
					nLive := []int{0, 4, 8, 12, 14, 16}
					for g := range nLive {
						b := fmt.Sprintf("lane-%d", g)
						mustOK(t, s.CreateBucket(b))
						for i := range 16 {
							_, e := s.PutObject(b, fmt.Sprintf("obj-%03d", i), data(g, i), "application/octet-stream", nil)
							mustOK(t, e)
						}
						_, e := s.segs.rotate(func(_ uint64, _ []packEntry, _ int64) bool { return true })
						mustOK(t, e)
					}
					for g, n := range nLive {
						b := fmt.Sprintf("lane-%d", g)
						for i := n; i < 16; i++ {
							mustOK(t, s.DeleteObject(b, fmt.Sprintf("obj-%03d", i)))
						}
						zero := 0
						pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: b, KeepLast: &zero})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&pp))
					}
					_, e = s.gcOffline(true)
					mustOK(t, e)
					state := func() int64 {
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
					before := state()
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					if !rr.OK() || rr.CurrentRootCount != 54 {
						t.Fatal("incorrect survivor inventory")
					}
					start := time.Now()
					res, e := s.repack(&rr, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: threshold, Compress: false, Layout: layoutLocality})
					mustOK(t, e)
					ns := time.Since(start).Nanoseconds()
					after := state()
					mustOK(t, s.Close())
					s, e = OpenStore(base)
					mustOK(t, e)
					h, sig := newTestServerAndSignerFor(t, s)
					for g, n := range nLive {
						for i := 0; i < n; i++ {
							uri := fmt.Sprintf("/lane-%d/obj-%03d", g, i)
							q := httptest.NewRequest(http.MethodGet, uri, nil)
							q.Header.Set("Range", "bytes=131072-135167")
							signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
							w := httptest.NewRecorder()
							h.ServeHTTP(w, q)
							if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), data(g, i)[131072:135168]) {
								t.Fatal("exact signed survivor differs", g, i, w.Code)
							}
						}
					}
					t.Logf("LR596 row source=%t repeat=%d threshold=%d before=%d after=%d write=%d selected=%d rewritten=%d wall_ns=%d", authentic, repeat, threshold, before, after, res.BytesWritten, res.PacksSelected, res.PacksRewritten, ns)
				})
			}
		}
	}
}
