package main

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type plan869 struct {
	cost, gain int64
	set        uint64
}

func optimal869(p []packUsage, budget int64) (plan869, int, bool) {
	if len(p) > 64 {
		return plan869{}, 0, false
	}
	f := []plan869{{}}
	peak := 1
	for i, x := range p {
		if x.fullyDead() {
			continue
		}
		n := make([]plan869, 0, 2*len(f))
		n = append(n, f...)
		for _, v := range f {
			if v.cost+x.Size <= budget {
				n = append(n, plan869{v.cost + x.Size, v.gain + x.benefit(), v.set | uint64(1)<<i})
			}
		}
		slices.SortFunc(n, func(a, b plan869) int {
			return cmp.Or(cmp.Compare(a.cost, b.cost), cmp.Compare(b.gain, a.gain), cmp.Compare(a.set, b.set))
		})
		n2 := n[:0]
		best := int64(-1)
		for _, v := range n {
			if v.gain > best {
				n2 = append(n2, v)
				best = v.gain
			}
		}
		f = n2
		peak = max(peak, len(f))
		if peak > 100000 {
			return plan869{}, peak, false
		}
	}
	return f[len(f)-1], peak, true
}

func physical869(t *testing.T, s *Store) int64 {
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
func TestBacklogMaintBudgetRaw869(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_869_ROOT")
	names := []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/zstd-1.5.6.tar.gz", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "dex111-corpus/calendar-25.dex"}
	var data [][]byte
	for _, name := range names {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for _, variant := range []int{0, 1, 2, 3, 4} {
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
				co.Compress = variant == 4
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
				t.Logf("pack869 variant=%d size=%d benefit=%d live=%d dead=%d", variant, p.Size, p.benefit(), p.LiveRecords, p.DeadRecords)
			}
			if variant == 4 {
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
			t.Logf("fixture869 variant=%d partial=%d dead=%d partial_bytes=%d pruned=%d", variant, partial, dead, sum, pr.VersionsPruned)
			for _, variant := range []string{"ref", "tier", "oversized", "all-fit", "compressed", "dictionary", "gain"} {
				p := slices.Clone(sel)
				budget := sum / 2
				switch variant {
				case "ref":
					p[0].ref = true
				case "tier":
					p[0].tier = tierCold
				case "compressed":
					p[0].CompressedRecs = 1
				case "dictionary":
					p[0].overhead = 1
				case "gain":
					p[0].gain = 1
				case "oversized":
					for len(p) <= 24 {
						p = append(p, p[0])
					}
				case "all-fit":
					budget = sum * 2
				}
				var a, b MaintReport
				old := selectMaintRewriteBytes(slices.Clone(p), budget, &a)
				got := selectMaintRewriteBytesBounded(slices.Clone(p), budget, &b)
				if !slices.EqualFunc(old, got, func(x, y packUsage) bool { return x == y }) || a.RewriteSourceBytes != b.RewriteSourceBytes || a.PacksDeferred != b.PacksDeferred || a.DeferredSourceBytes != b.DeferredSourceBytes || a.DeadSourceBytes != b.DeadSourceBytes {
					t.Fatal("stock fallback", variant)
				}
			}

			// Clone exact closed source for balanced stock/reference pairs.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, percent := range []int{13, 25, 38, 50, 75} {
				budget := int64(percent) * sum / 100
				var stockRep, expectedRep MaintReport
				stock := selectMaintRewriteBytes(slices.Clone(sel), budget, &stockRep)
				expected := selectMaintRewriteBytesBounded(slices.Clone(sel), budget, &expectedRep)
				gain := func(xs []packUsage) int64 {
					var n int64
					for _, x := range xs {
						if !x.fullyDead() {
							n += x.benefit()
						}
					}
					return n
				}
				stage := func(xs []packUsage) int64 {
					var n int64
					for _, x := range xs {
						if !x.fullyDead() {
							n += x.LiveBytes + x.overhead + int64(x.LiveRecords)*packRecordBytes + packHeaderSize + packFooterSize
						}
					}
					return n
				}
				if expectedRep.RewriteSourceBytes > budget || gain(expected) < gain(stock) || stage(expected) > stage(stock) {
					t.Fatal("bounded improvement violated budget/value/stage")
				}
				if variant == 4 && (!slices.EqualFunc(expected, stock, func(a, b packUsage) bool { return a.idx == b.idx }) || expectedRep.RewriteSourceBytes != stockRep.RewriteSourceBytes || expectedRep.PacksDeferred != stockRep.PacksDeferred) {
					t.Fatal("actual compressed source must retain stock")
				}
				if gain(expected) == gain(stock) && !slices.EqualFunc(expected, stock, func(a, b packUsage) bool { return a.idx == b.idx }) {
					t.Fatal("tie must preserve greedy")
				}
				t.Logf("candidate869 variant=%d percent=%d stockgain=%d candidate=%d stockstage=%d candidatestage=%d source=%d/%d", variant, percent, gain(stock), gain(expected), stage(stock), stage(expected), stockRep.RewriteSourceBytes, expectedRep.RewriteSourceBytes)
				// Existing stock fixture from 862 gave physical net for same source and predeclared budgets.
				stockNets := [][]int64{{360654, 902456, 1432087, 1884154, 2554322}, {441399, 791700, 1331452, 1640135, 2667618}, {578768, 1004304, 1407537, 1936006, 2700335}}
				if os.Getenv("ZEROS3_869_RACE_SMALL") != "" && percent != 50 {
					continue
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
					before := physical869(t, q)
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
					after := physical869(t, q)
					t.Logf("actual869 variant=%d percent=%d mode=%d budget=%d source=%d gross=%d netpack=%d reportnet=%d written=%d retired=%d deferred=%d wall=%s", variant, percent, 1, budget, rep.RewriteSourceBytes, rep.PackBytesReclaimed, before-after, rep.NetBytesReclaimed, rep.PacksWritten, rep.PacksRetired, rep.PacksDeferred, wall)
					if rep.RewriteSourceBytes != expectedRep.RewriteSourceBytes || rep.RewriteSourceBytes > budget {
						t.Fatal("native selected source mismatch", rep.RewriteSourceBytes, expectedRep.RewriteSourceBytes)
					}
					if variant < 3 {
						idx := slices.Index([]int{13, 25, 38, 50, 75}, percent)
						if before-after < stockNets[variant][idx] {
							t.Fatal("actual physical net below matched stock reference", before-after, stockNets[variant][idx])
						}
					}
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
					if physical869(t, q) != after {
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
