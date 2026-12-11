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

type lr540Receipt struct {
	key   string
	off   int
	bytes []byte
}

func lr540Signed(t *testing.T, s *Store, wants []lr540Receipt) {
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
func lr540Disk(t *testing.T, dir string) int64 {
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
func lr540Pick(t *testing.T, u []packUsage, budget, stageCap int64, improved bool) []packUsage {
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
	bestGain, bestStage := gain, staged
	if len(u) > 16 {
		t.Fatalf("oracle panel too wide: %d", len(u))
	}
	for mask := 1; mask < 1<<len(u); mask++ {
		var c, n, g int64
		for j, p := range u {
			if mask&(1<<j) != 0 {
				c += p.Size
				n += p.livePhysical()
				g += p.benefit()
			}
		}
		if c <= budget && n <= staged && (g > bestGain || g == bestGain && n < bestStage) {
			best = best[:0]
			for j, p := range u {
				if mask&(1<<j) != 0 {
					best = append(best, p)
				}
			}
			bestGain, bestStage = g, n
		}
	}
	return best
}
func TestLR540StockPareto(t *testing.T) {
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
			var wants []lr540Receipt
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
				wants = append(wants, lr540Receipt{key, off, bytes.Clone(body[off : off+4096])})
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
			for _, pct := range []int64{17, 24, 33, 47, 60, 72} {
				budget := total * pct / 100
				var incumbentWrite int64
				for _, improved := range []bool{false, true} {
					dst := t.TempDir()
					copyTree(t, old, dst)
					s, e = OpenStore(dst)
					mustOK(t, e)
					start := lr540Disk(t, dst)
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
						return lr540Pick(t, choices, budget, stageCap, improved)
					}
					rep, e := s.repack(r, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 50})
					lr538PlanHook = nil
					mustOK(t, e)
					mustOK(t, s.Close())
					if !rep.LiveSetOK || rep.BytesDeleted > budget || rep.BytesWritten > stageCap || rep.PacksSelected == 0 {
						t.Fatal("repack budget failure", rep.PacksSelected)
					}
					if !improved {
						incumbentWrite = rep.BytesWritten
					}
					after := lr540Disk(t, dst)
					s, e = OpenStore(dst)
					mustOK(t, e)
					lr540Signed(t, s, wants)
					mustOK(t, s.Close())
					t.Logf("LR540 row lane=%d pct=%d improved=%v source_cap=%d staged=%d budget_staged=%d pack_net=%d allocated_net=%d selected=%d signed=%d", lane, pct, improved, budget, rep.BytesWritten, incumbentWrite, rep.BytesReclaimed, start-after, rep.PacksSelected, len(wants))
				}
			}
		})
	}
}
