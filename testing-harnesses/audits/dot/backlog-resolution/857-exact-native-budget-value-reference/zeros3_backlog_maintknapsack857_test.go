package main

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type plan857 struct {
	cost, gain int64
	set        uint64
}

func optimal857(p []packUsage, budget int64) (plan857, int, bool) {
	if len(p) > 64 {
		return plan857{}, 0, false
	}
	f := []plan857{{}}
	peak := 1
	for i, x := range p {
		if x.fullyDead() {
			continue
		}
		n := make([]plan857, 0, 2*len(f))
		n = append(n, f...)
		for _, v := range f {
			if v.cost+x.Size <= budget {
				n = append(n, plan857{v.cost + x.Size, v.gain + x.benefit(), v.set | uint64(1)<<i})
			}
		}
		slices.SortFunc(n, func(a, b plan857) int {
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
			return plan857{}, peak, false
		}
	}
	return f[len(f)-1], peak, true
}
func TestBacklogMaintKnapsack857(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_857_ROOT")
	names := []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/zstd-1.5.6.tar.gz", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"}
	var data [][]byte
	for _, name := range names {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for _, variant := range []int{0, 1, 2} {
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
				co.Compress = false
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
				t.Logf("pack857 variant=%d size=%d benefit=%d live=%d dead=%d", variant, p.Size, p.benefit(), p.LiveRecords, p.DeadRecords)
			}
			if partial < 5 || sum < 1<<20 {
				t.Fatal("insufficient real partial native candidates", partial, sum)
			}
			t.Logf("fixture857 variant=%d partial=%d dead=%d partial_bytes=%d pruned=%d", variant, partial, dead, sum, pr.VersionsPruned)
			for j := 1; j <= 24; j++ {
				budget := int64(j) * sum / 24
				copySel := slices.Clone(sel)
				var rep MaintReport
				at := time.Now()
				chosen := selectMaintRewriteBytes(copySel, budget, &rep)
				stockWall := time.Since(at)
				var stockCost, stockGain int64
				for _, p := range chosen {
					if !p.fullyDead() {
						stockCost += p.Size
						stockGain += p.benefit()
					}
				}
				at = time.Now()
				best, peak, ok := optimal857(sel, budget)
				dpWall := time.Since(at)
				if !ok {
					t.Logf("bounded abort variant=%d budget=%d peak=%d", variant, budget, peak)
					continue
				}
				var c, g int64
				for i, p := range sel {
					if best.set&(uint64(1)<<i) != 0 {
						c += p.Size
						g += p.benefit()
					}
				}
				if c != best.cost || g != best.gain || best.cost > budget || stockCost > budget || best.gain < stockGain {
					t.Fatal("exact economics", best, c, g, stockCost, stockGain)
				}
				if len(sel) < 20 {
					var exhaustive int64
					for mask := uint64(0); mask < uint64(1)<<len(sel); mask++ {
						var c, g int64
						for i, p := range sel {
							if mask&(uint64(1)<<i) != 0 && !p.fullyDead() {
								c += p.Size
								g += p.benefit()
							}
						}
						if c <= budget {
							exhaustive = max(exhaustive, g)
						}
					}
					if exhaustive != best.gain {
						t.Fatal("independent exhaustive oracle")
					}
				}
				t.Logf("selection857 variant=%d budget=%d stock_cost=%d stock_gain=%d optimal_cost=%d optimal_gain=%d peak=%d stock_wall=%s dp_wall=%s", variant, budget, stockCost, stockGain, best.cost, best.gain, peak, stockWall, dpWall)
			}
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
