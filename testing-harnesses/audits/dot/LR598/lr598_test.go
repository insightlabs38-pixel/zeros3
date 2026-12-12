//go:build linux

package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestLR598TwoBudgetRepackOptions(t *testing.T) {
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
			for turn := range 3 {
				mode := (rep + turn) % 3
				t.Run(fmt.Sprintf("source=%v/rep=%d/mode=%d", source, rep, mode), func(t *testing.T) {
					base := t.TempDir()
					s, e := OpenStore(base)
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
					u := s.packUsagesLive(rr.liveSet())
					c := slices.DeleteFunc(u, func(p packUsage) bool { return !p.partiallyDead() || p.Reclaimable <= 0 })
					cost := func(p packUsage) int64 {
						return p.LiveBytes + int64(p.LiveRecords)*s.newPackRecordBytes() + packFixedBytes
					}
					if len(c) < 3 || len(c) > 12 {
						t.Fatal("unexpected cohort count", len(c))
					}
					var selected []packUsage
					var predicted, charged, gain int64
					if mode == 0 {
						selected = selectMaintRewriteBytes(slices.Clone(c), sourceBudget, &MaintReport{})
						for _, p := range selected {
							predicted += cost(p)
							charged += p.Size
							gain += p.Reclaimable
						}
					} else if mode == 1 {
						slices.SortStableFunc(c, func(a, b packUsage) int {
							v := cmp.Compare(float64(b.Reclaimable)/float64(b.Size), float64(a.Reclaimable)/float64(a.Size))
							return cmp.Or(v, cmp.Compare(b.Reclaimable, a.Reclaimable))
						})
						for _, p := range c {
							n := cost(p)
							if predicted+n <= budget && charged+p.Size <= sourceBudget {
								predicted += n
								charged += p.Size
								gain += p.Reclaimable
								selected = append(selected, p)
							}
						}
					} else {
						for mask := 1; mask < (1 << len(c)); mask++ {
							var g, n, sc int64
							var items []packUsage
							for i, p := range c {
								if mask&(1<<i) != 0 {
									n += cost(p)
									sc += p.Size
									g += p.Reclaimable
									items = append(items, p)
								}
							}
							if n <= budget && sc <= sourceBudget && (g > gain || g == gain && n < predicted) {
								selected, predicted, charged, gain = items, n, sc, g
							}
						}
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
					var res RepackResult
					e = s.replacePacksLive(selected, rr.liveSet(), defaultPackTargetBytes, packEncoding{isolate: true, maxStageBytes: budget}, &res)
					denied := errors.Is(e, errMaintStageBudget)
					if e != nil && !denied {
						t.Fatal(e)
					}
					if res.BytesWritten > budget || charged > sourceBudget {
						t.Fatal("budget exceeded")
					}
					after := state()
					if denied && res.PacksDeleted != 0 {
						t.Fatal("budget refusal deleted old packs")
					}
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
					t.Logf("LR598 row source=%v repeat=%d mode=%d options=%d picked=%d predicted=%d charged=%d gain=%d before=%d after=%d written=%d budget=%d denied=%v", source, rep, mode, len(c), len(selected), predicted, charged, gain, before, after, res.BytesWritten, budget, denied)
				})
			}
		}
	}
}
