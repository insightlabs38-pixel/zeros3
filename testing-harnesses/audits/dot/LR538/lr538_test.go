package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type lr538Receipt struct {
	key   string
	off   int
	bytes []byte
}

func lr538Signed(t *testing.T, s *Store, wants []lr538Receipt) {
	t.Helper()
	h, signer := newTestServerAndSignerFor(t, s)
	for _, want := range wants {
		uri := "/b/" + want.key
		q := httptest.NewRequest(http.MethodGet, uri, nil)
		q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", want.off, want.off+4095))
		signTestRequest(t, q, signer, uri, "", nil, time.Now(), nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, q)
		if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), want.bytes) {
			t.Fatalf("invalid signed range: %s %d", want.key, w.Code)
		}
	}
}
func lr538Disk(t *testing.T, dir string) int64 {
	t.Helper()
	var total int64
	mustOK(t, filepath.WalkDir(dir, func(_ string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.Type().IsRegular() {
			return nil
		}
		i, err := e.Info()
		if err != nil {
			return err
		}
		total += i.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}))
	return total
}
func lr538Pick(t *testing.T, u []packUsage, budget, stageCap int64, improved bool) []packUsage {
	t.Helper()
	k := MaintReport{}
	selected := selectMaintRewriteBytes(slices.Clone(u), budget, &k)
	var staged, gain int64
	for _, p := range selected {
		staged += p.livePhysical()
		gain += p.benefit()
	}
	if staged > stageCap {
		t.Fatal("greedy staging not covered by fixture", staged)
	}
	if !improved {
		return selected
	}
	best := slices.Clone(selected)
	bestGain := gain
	for _, p := range u {
		if p.Size <= budget && p.livePhysical() <= stageCap && p.benefit() > bestGain {
			best = []packUsage{p}
			bestGain = p.benefit()
		}
		if slices.ContainsFunc(selected, func(x packUsage) bool { return x.idx == p.idx }) {
			continue
		}
		for i, q := range selected {
			x := gain - q.benefit() + p.benefit()
			if x > bestGain && k.RewriteSourceBytes-q.Size+p.Size <= budget && staged-q.livePhysical()+p.livePhysical() <= stageCap {
				best = slices.Clone(selected)
				best[i] = p
				bestGain = x
			}
		}
	}
	return best
}
func TestLR538StockReclaim(t *testing.T) {
	if segInlineManifestMax != 64<<10 {
		t.Fatal("want stock cutoff")
	}
	df56Writer(t, true)
	for lane := range 2 {
		t.Run(fmt.Sprint(lane), func(t *testing.T) {
			old := t.TempDir()
			s, e := OpenStore(old)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			s.writeBinaryManifests, s.writeCompactManifests = true, true
			var wants []lr538Receipt
			for j, n := range []int{236, 430, 660, 820, 1040, 1190, 1380, 1590} {
				part := b4Body(55811+327*j+lane*16161, cdcMaxChunkSize)
				part = part[:findCDCBoundary(part)]
				body := bytes.Repeat(part, n)
				key := fmt.Sprintf("root-%d", j)
				_, e = s.PutObject("b", key, body, "application/octet-stream", nil)
				mustOK(t, e)
				copies := []int{5, 9, 6, 11, 8, 11, 6, 10}[j]
				if lane == 1 {
					copies = 7 + j%4
				}
				for n := range copies {
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: key, DstBucket: "b", DstKey: fmt.Sprintf("clone-%d-%02d", j, n)})
					mustOK(t, e)
				}
				s.sealSegments()
				for n := range copies - 1 {
					mustOK(t, s.DeleteObject("b", fmt.Sprintf("clone-%d-%02d", j, n)))
				}
				off := len(body) / 2
				wants = append(wants, lr538Receipt{key, off, bytes.Clone(body[off : off+4096])})
			}
			z := 0
			res, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &z})
			mustOK(t, e)
			mustOK(t, s.ApplyHistoryPrune(&res))
			s.sealSegments()
			rr, e := s.computeReachability(false)
			mustOK(t, e)
			if !rr.OK() {
				t.Fatal("bad exact live set")
			}
			var total int64
			for _, p := range s.packUsagesLive(rr.liveSet()) {
				if p.partiallyDead() && p.Utilization < .5 {
					total += p.Size
				}
			}
			mustOK(t, s.Close())
			for _, pct := range []int64{24, 47, 60} {
				budget := total * pct / 100
				for _, improved := range []bool{false, true} {
					dst := t.TempDir()
					copyTree(t, old, dst)
					s, e = OpenStore(dst)
					mustOK(t, e)
					start := lr538Disk(t, dst)
					r, e := s.computeReachability(false)
					mustOK(t, e)
					if !r.OK() {
						t.Fatal("copied view differs")
					}
					const stageCap = 640 << 10
					f := syscall.Statfs_t{}
					mustOK(t, syscall.Statfs(dst, &f))
					if uint64(f.Bavail)*uint64(f.Bsize) < 64<<20 {
						t.Fatal("insufficient test filesystem headroom")
					}
					lr538PlanHook = func(ready []packUsage) []packUsage {
						var choices []packUsage
						for _, p := range ready {
							if p.partiallyDead() && p.Utilization < .5 {
								choices = append(choices, p)
							}
						}
						return lr538Pick(t, choices, budget, stageCap, improved)
					}
					rep, e := s.repack(r, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 50})
					lr538PlanHook = nil
					mustOK(t, e)
					mustOK(t, s.Close())
					if !rep.LiveSetOK || rep.BytesDeleted > budget || rep.BytesWritten > stageCap || rep.PacksSelected == 0 {
						t.Fatal("repack budget failure", rep.PacksSelected)
					}
					after := lr538Disk(t, dst)
					s, e = OpenStore(dst)
					mustOK(t, e)
					lr538Signed(t, s, wants)
					mustOK(t, s.Close())
					t.Logf("LR538 row lane=%d pct=%d improved=%v source_cap=%d staged=%d pack_net=%d allocated_net=%d selected=%d signed=%d", lane, pct, improved, budget, rep.BytesWritten, rep.BytesReclaimed, start-after, rep.PacksSelected, len(wants))
				}
			}
		})
	}
}
