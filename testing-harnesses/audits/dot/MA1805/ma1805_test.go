//go:build linux

package main

import (
	"bytes"
	"context"

	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestMA1805CompactCondemnOnline(t *testing.T) {
	tar, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	df56Writer(t, true)
	shapes := [][2]int{{48, 17}, {24, 5}, {24, 5}, {18, 10}, {12, 12}}
	const budget = 7 << 20
	const sourceBudget = 23 << 20
	for _, source := range []bool{false, true} {
		makeBody := func(g, i int) []byte {
			p := make([]byte, 384<<10)
			r := rand.NewChaCha8([32]byte{byte(g), byte(i), 77})
			if !source {
				_, e := r.Read(p)
				mustOK(t, e)
				return p
			}
			off := (i*404189 + (g/2)*718879) % (len(tar) - len(p))
			copy(p, tar[off:off+len(p)])
			_, e := r.Read(p[4096+(g%2)*8192 : 8192+(g%2)*8192])
			mustOK(t, e)
			return p
		}
		for rep := range 2 {
			for turn := range 2 {
				mode := (rep + turn) % 2
				t.Run(fmt.Sprintf("source=%v/rep=%d/mode=%d", source, rep, mode), func(t *testing.T) {
					base := t.TempDir()
					s, e := openStoreWith(base, true, true, true)
					mustOK(t, e)
					defer func() {
						if s != nil {
							mustOK(t, s.Close())
						}
					}()
					for g, shape := range shapes {
						bucket := fmt.Sprintf("c-%d", g)
						mustOK(t, s.CreateBucket(bucket))
						for i := range shape[0] {
							_, e := s.PutObject(bucket, fmt.Sprintf("o-%03d", i), makeBody(g, i), "application/octet-stream", nil)
							mustOK(t, e)
						}
						_, e = s.segs.rotate(func(_ uint64, _ []packEntry, _ int64) bool { return true })
						mustOK(t, e)
					}
					for g, shape := range shapes {
						bucket := fmt.Sprintf("c-%d", g)
						for i := shape[1]; i < shape[0]; i++ {
							mustOK(t, s.DeleteObject(bucket, fmt.Sprintf("o-%03d", i)))
						}
						zero := 0
						pp, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: bucket, KeepLast: &zero})
						mustOK(t, e)
						mustOK(t, s.ApplyHistoryPrune(&pp))
					}
					_, e = s.gcOffline(true)
					mustOK(t, e)
					rr, e := s.reachabilityScan(false, nil)
					mustOK(t, e)
					if !rr.OK() || rr.CurrentRootCount != 49 {
						t.Fatal("bad expected live set")
					}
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
					ma1805Projection = mode == 1
					defer func() { ma1805Projection = false }()
					opt := defaultMaintOptions()
					opt.Compress = false
					opt.RecompressRaw = false
					opt.MaxLivePercent = 99
					opt.MaxRewriteBytes = sourceBudget
					opt.MaxStageBytes = budget
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					res, e := s.maintainOnline(context.Background(), opt)
					mustOK(t, e)
					runtime.ReadMemStats(&b)
					if res.BytesWritten > budget || res.RewriteSourceBytes > sourceBudget {
						t.Fatal("budget exceeded")
					}
					after := state()
					mustOK(t, s.Close())
					s, e = OpenStore(base)
					mustOK(t, e)
					h, sig := newTestServerAndSignerFor(t, s)
					for g, p := range shapes {
						for i := range p[1] {
							uri := fmt.Sprintf("/c-%d/o-%03d", g, i)
							q := httptest.NewRequest(http.MethodGet, uri, nil)
							q.Header.Set("Range", "bytes=131072-135167")
							signTestRequest(t, q, sig, uri, "", nil, time.Now(), nil)
							w := httptest.NewRecorder()
							h.ServeHTTP(w, q)
							if w.Code != 206 || !bytes.Equal(w.Body.Bytes(), makeBody(g, i)[131072:135168]) {
								t.Fatal("native survivor differs", g, i, w.Code)
							}
						}
					}
					t.Logf("MA1805 row source=%v repeat=%d mode=%d charged=%d before=%d after=%d written=%d retired=%d defer=%q alloc=%d", source, rep, mode, res.RewriteSourceBytes, before, after, res.BytesWritten, res.PacksRetired, res.Deferred, b.TotalAlloc-a.TotalAlloc)
				})
			}
		}
	}
}
