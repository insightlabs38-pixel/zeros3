package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestMA2705ActualVerificationSchedules(t *testing.T) {
	for _, family := range []string{"CURL", "CMAKE"} {
		for _, compressed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-packed-input-%t", family, compressed), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				tbl := newDigestTable(0)
				var ms []wholeMember
				for j := 0; j < 2; j++ {
					f, e := os.ReadFile(os.Getenv(fmt.Sprintf("LR790_%s_%d", family, j)))
					if e != nil {
						t.Fatal(e)
					}
					if !compressed {
						zr, e := gzip.NewReader(bytes.NewReader(f))
						if e != nil {
							t.Fatal(e)
						}
						f, e = io.ReadAll(zr)
						zr.Close()
						if e != nil {
							t.Fatal(e)
						}
					}
					obj, e := s.PutObject("b", fmt.Sprint(j), f, "application/octet-stream", nil)
					if e != nil {
						t.Fatal(e)
					}
					m, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					w := wholeMember{total: int64(len(f)), want: sha256.Sum256(f)}
					for _, c := range m.Chunks {
						d, e := decodeHexSHA256(c.SHA256)
						if e != nil {
							t.Fatal(e)
						}
						n, _ := tbl.add(d, c.Length)
						w.refs = append(w.refs, uint32(n))
					}
					ms = append(ms, w)
				}
				stock0 := planWhole(tbl, ms, s.wholeOrder(tbl, ms), 0)
				physical := make([]int64, tbl.len())
				missing := 0
				snap := s.packSnap()
				for i, sum := range tbl.keys {
					if l, ok := s.packLookup(sum); ok {
						physical[i] = int64(l.stored) + snap.locEntry(sum, l).recHdr()
					} else {
						missing++
						physical[i] = tbl.lens[i]
					}
				}
				t.Logf("LR790 %s compressed=%v refs=%d unique=%d not_packed=%d", family, compressed, len(stock0.seqR), tbl.len(), missing)
				for _, budget := range []int64{256 << 10, 1 << 20, 4 << 20} {
					at := s.wholeOrder(tbl, ms)
					stock := planWhole(tbl, ms, at, budget)
					old := ma2705StockWhole(tbl, ms, wholeGroups(tbl, ms, at), budget, wholeScratch(tbl))
					if !planSame(stock, old) {
						t.Fatal("whole-object verification schedule changed")
					}
					arm := []struct {
						name string
						p    *wholePlan
					}{{"bounded", stock}}
					for _, v := range arm {
						a := v.p
						if a.peak > budget || !slices.Equal(a.seqM, stock.seqM) {
							t.Fatal(v.name, a.peak, budget)
						}
						var est, logical int64
						for _, c := range a.reads {
							est += physical[c]
							logical += tbl.lens[c]
						}
						if budget == 1<<20 {
							s.runWhole(tbl, ms, a, 2, func(j int, kind, detail string) {
								t.Errorf("verification %s object %d %s: %s", v.name, j, kind, detail)
							})
						}
						t.Logf("LR790 %s compressed=%v budget=%d arm=%s reads=%d logical_bytes=%d stored_est=%d keep_peak=%d", family, compressed, budget, v.name, len(a.reads), logical, est, a.peak)
					}
				}
			})
		}
	}
}
