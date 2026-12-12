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

	"syscall"
	"testing"
	"time"
)

func TestMA1802ScopedRawStageFit(t *testing.T) {
	tar, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	df56Writer(t, true)
	shapes := [][2]int{{48, 17}, {24, 5}, {24, 5}, {18, 10}, {12, 12}}

	const sourceBudget = 23 << 20
	for _, cfg := range []struct {
		stage    int64
		compress bool
		live     int
	}{
		{3 << 20, false, 99},
		{7 << 20, false, 100},
		{3 << 20, true, 99},
	} {
		budget := cfg.stage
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
			for rep := range 1 {
				for turn := range 1 {
					mode := (rep + turn) % 2
					t.Run(fmt.Sprintf("stage=%d/compress=%v/live=%d/source=%v/rep=%d/mode=%d", budget, cfg.compress, cfg.live, source, rep, mode), func(t *testing.T) {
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

						opt := defaultMaintOptions()
						opt.Compress = cfg.compress
						opt.RecompressRaw = false
						opt.MaxLivePercent = cfg.live
						opt.MaxRewriteBytes = sourceBudget
						opt.MaxStageBytes = budget
						res, e := s.maintainOnline(context.Background(), opt)
						mustOK(t, e)
						if res.BytesWritten > budget || res.RewriteSourceBytes > sourceBudget {
							t.Fatal("budget exceeded")
						}
						if !cfg.compress && (res.Deferred != "" || res.PacksRetired == 0 || res.BytesWritten == 0) {
							t.Fatal("raw bounded maintenance made no useful progress")
						}
						if cfg.compress && ((source && (res.Deferred != "" || res.PacksRetired != 3)) || (!source && (res.Deferred == "" || res.PacksRetired != 0))) {
							t.Fatal("unrelated compression behavior changed", res.Deferred, res.PacksRetired)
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
						t.Logf("MA1802 row budget=%d compress=%v live=%d source=%v repeat=%d mode=%d charged=%d before=%d after=%d written=%d retired=%d defer=%q", budget, cfg.compress, cfg.live, source, rep, mode, res.RewriteSourceBytes, before, after, res.BytesWritten, res.PacksRetired, res.Deferred)
					})
				}
			}
		}
	}
}

func TestMA1802ZeroWriteBudgetStillRetiresDead(t *testing.T) {
	p := []packUsage{
		{Size: 1 << 20, Records: 3, LiveRecords: 0},
		{Size: 2 << 20, Records: 3, LiveRecords: 1, LiveLogicalBytes: 10 << 10},
	}
	var r MaintReport
	kept := selectMaintRewriteBudgets(p, 3<<20, 1024, &r)
	if len(kept) != 1 || !kept[0].fullyDead() || r.DeadSourceBytes != 1<<20 || r.RewriteSourceBytes != 0 || r.PacksDeferred != 1 {
		t.Fatal("dead sources consumed stage allowance", kept, r.DeadSourceBytes, r.PacksDeferred)
	}
}
