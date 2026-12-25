package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func physical884(t *testing.T, s *Store) int64 {
	t.Helper()
	var n int64
	st := s.packSnap()
	for i, p := range st.packs {
		if st.isGone(uint32(i)) || p.open {
			continue
		}
		fi, e := os.Stat(p.path)
		if e != nil || fi.Size() != p.size {
			t.Fatal("pack stat", p.id, e)
		}
		n += fi.Size()
	}
	return n
}
func TestBacklogMaintStageNative884(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_884_ROOT")
	names := []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/zstd-1.5.6.tar.gz", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "dex111-corpus/calendar-25.dex"}
	var data [][]byte
	for _, name := range names {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for _, variant := range []int{0, 4, 5, 6} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			dir := t.TempDir()
			old := smallObjectSegments
			smallObjectSegments = false
			defer func() { smallObjectSegments = old }()
			var keys []string
			var keep []bool
			var bodies [][]byte
			for group, target := range []int64{256 << 10, 512 << 10, 1 << 20, 2 << 20} {
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if group == 0 {
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
				}
				corpus := data[(group+variant)%len(data)]
				if variant < 3 {
					corpus = data[(group+variant)%4]
				}
				for j := 0; j < 20; j++ {
					n := int(target) / 6
					if n > 128<<10 {
						n = 128 << 10
					}
					n += ((j * 713) % 8192)
					at := (j*137771 + group*53293 + variant*128391) % (len(corpus) - n)
					body := corpus[at : at+n]
					k := fmt.Sprintf("g%d-%03d", group, j)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					keys = append(keys, k)
					bodies = append(bodies, body)
					keep = append(keep, (j*7+group*3+variant)%10 >= 2+group)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				co := defaultCompactOptions()
				co.TargetBytes = target
				co.MinBytes = 1
				co.Compress = variant != 0
				if _, e = compactStore(dir, co); e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for j, k := range keys {
				if !keep[j] {
					if e = s.DeleteObject("b", k); e != nil {
						t.Fatal(e)
					}
				}
			}
			zero := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
			rr, e := s.computeReachability(false)
			if e != nil || !rr.OK() {
				t.Fatal("reachability", e)
			}
			sel := selectRepackPacks(s.packUsagesLive(rr.liveSet()), 90, false)
			var sum int64
			var partial, dead int
			for _, p := range sel {
				if p.fullyDead() {
					dead++
				} else {
					partial++
					sum += p.Size
				}
				t.Logf("pack884 variant=%d size=%d benefit=%d live=%d dead=%d", variant, p.Size, p.benefit(), p.LiveRecords, p.DeadRecords)
			}
			if variant != 0 {
				compressed := 0
				for _, p := range sel {
					if p.CompressedRecs > 0 {
						compressed++
					}
				}
				if compressed == 0 {
					t.Fatal("actual compressed fallback fixture not exercised")
				}
				t.Logf("actual compressed candidates=%d", compressed)
			}
			if partial < 5 || sum < 1<<20 {
				t.Fatal("insufficient real partial native candidates", partial, sum)
			}
			t.Logf("fixture884 variant=%d partial=%d dead=%d partial_bytes=%d pruned=%d", variant, partial, dead, sum, pr.VersionsPruned)
			// Clone exact closed source for balanced stock/reference pairs.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, percent := range []int{13, 25, 38, 50, 75} {
				if os.Getenv("ZEROS3_884_RACE_SMALL") != "" && percent != 50 {
					continue
				}
				budget := int64(percent) * sum / 100
				var stockRep MaintReport
				stock := selectMaintRewriteBytes(slices.Clone(sel), budget, &stockRep)
				stage := func(xs []packUsage, raw bool) int64 {
					var n int64
					for _, x := range xs {
						if !x.fullyDead() {
							payload := x.LiveBytes
							if raw {
								payload = max(payload, x.LiveLogicalBytes)
							}
							n += payload + x.overhead + int64(x.LiveRecords)*packRecordBytes + packHeaderSize + packFooterSize
						}
					}
					return n
				}
				stored, logical := stage(stock, false), stage(stock, true)
				if logical < stored {
					t.Fatal("stage estimate monotonic")
				}
				{
					clone := t.TempDir()
					if e = filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						rel, e := filepath.Rel(dir, path)
						if e != nil {
							return e
						}
						dst := filepath.Join(clone, rel)
						if d.IsDir() {
							return os.MkdirAll(dst, 0700)
						}
						b, e := os.ReadFile(path)
						if e != nil {
							return e
						}
						return os.WriteFile(dst, b, 0600)
					}); e != nil {
						t.Fatal(e)
					}
					q, e := openStoreWith(clone, true, true, true)
					if e != nil {
						t.Fatal(e)
					}
					before := physical884(t, q)
					snapshotFloor := q.space.floor
					snapshotStat := q.space.statfs
					q.space.floor = 64 << 20
					// Test actual metadata near-floor prices against the existing statfs dependency injection.
					// Enough room for stock estimate, not necessarily expanded raw staging.
					allowance := stored + (logical-stored)/2
					q.space.statfs = func(string) (int64, int64, error) { return (64<<20)/4 + allowance, 4 << 30, nil }
					var oldFit, rawFit MaintReport
					oldFit.RewriteSourceBytes = stockRep.RewriteSourceBytes
					rawFit.RewriteSourceBytes = stockRep.RewriteSourceBytes
					oldSel := q.maintFitSpace(slices.Clone(stock), &oldFit)
					rawSel := q.maintFitSpaceFor(slices.Clone(stock), &rawFit, true)
					var unchanged MaintReport
					unchanged.RewriteSourceBytes = stockRep.RewriteSourceBytes
					normalSel := q.maintFitSpaceFor(slices.Clone(stock), &unchanged, false)
					if !slices.EqualFunc(oldSel, normalSel, func(a, b packUsage) bool { return a.idx == b.idx }) || oldFit.SpaceDeferred != unchanged.SpaceDeferred || oldFit.RewriteSourceBytes != unchanged.RewriteSourceBytes {
						t.Fatal("compressed output unchanged")
					}
					if variant == 0 && (!slices.EqualFunc(oldSel, rawSel, func(a, b packUsage) bool { return a.idx == b.idx }) || oldFit.SpaceDeferred != rawFit.SpaceDeferred) {
						t.Fatal("already raw control changed")
					}
					q.space.floor = snapshotFloor
					q.space.statfs = snapshotStat
					if stage(rawSel, true) > allowance || stage(oldSel, false) > allowance {
						t.Fatal("advisory reserve exceeded")
					}
					t.Logf("space884 variant=%d percent=%d fake_allowance=%d old_fit=%d raw_fit=%d oldstage=%d rawstage=%d", variant, percent, allowance, len(oldSel), len(rawSel), stage(oldSel, true), stage(rawSel, true))
					o := defaultMaintOptions()
					o.MaxRewriteBytes = budget
					o.MaxSourcePacks = 0
					o.MaxLivePercent = 90
					o.TargetBytes = 1 << 20
					o.Compress = false
					o.RecompressRaw = false
					st := time.Now()
					rep, e := q.maintainOnline(context.Background(), o)
					wall := time.Since(st)

					if e != nil {
						t.Fatal(e)
					}
					after := physical884(t, q)
					t.Logf("actual884 variant=%d percent=%d mode=%d budget=%d source=%d gross=%d netpack=%d reportnet=%d written=%d retired=%d deferred=%d wall=%s", variant, percent, 1, budget, rep.RewriteSourceBytes, rep.PackBytesReclaimed, before-after, rep.NetBytesReclaimed, rep.PacksWritten, rep.PacksRetired, rep.PacksDeferred, wall)
					if rep.RewriteSourceBytes != stockRep.RewriteSourceBytes || rep.RewriteSourceBytes > budget {
						t.Fatal("stock actual source selection mismatch", rep.RewriteSourceBytes, stockRep.RewriteSourceBytes)
					}
					output := after - before + rep.PackBytesReclaimed
					if output > logical {
						t.Fatal("actual raw pack bytes exceeded corrected staging estimate", output, logical)
					}

					t.Logf("actual_stage884 variant=%d percent=%d stored_est=%d logical_est=%d physical_output=%d residual=%d", variant, percent, stored, logical, output, logical-output)
					for i, k := range keys {
						if keep[i] {
							_, sm, e := q.headServed("b", k)
							if e != nil {
								t.Fatal(e)
							}
							b, e := q.readServedRange(sm, 0, int64(len(bodies[i])))
							if e != nil || !bytes.Equal(b, bodies[i]) {
								t.Fatal("original body", k, e)
							}
						}
					}
					deep, e := q.Verify(true)
					if e != nil || !deep.OK() {
						t.Fatal("deep", e, deep.Issues)
					}
					if e = q.Close(); e != nil {
						t.Fatal(e)
					}
					q, e = OpenStore(clone)
					if e != nil {
						t.Fatal(e)
					}
					if physical884(t, q) != after {
						t.Fatal("reopened physical bytes")
					}
					if e = q.Close(); e != nil {
						t.Fatal(e)
					}
					// Child lane owns only this temporary clone, after all checks.
					if e = os.RemoveAll(clone); e != nil {
						t.Fatal(e)
					}
				}
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for i, k := range keys {
				if keep[i] {
					_, sm, e := s.headServed("b", k)
					if e != nil {
						t.Fatal(e)
					}
					b, e := s.readServedRange(sm, 0, int64(len(bodies[i])))
					if e != nil || !bytes.Equal(b, bodies[i]) {
						t.Fatal("original body", k, e)
					}
				}
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("deep", e, deep.Issues)
			}
		})
	}
}
