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

type plan862 struct {
	cost, gain int64
	set        uint64
}

func optimal862(p []packUsage, budget int64) (plan862, int, bool) {
	if len(p) > 64 {
		return plan862{}, 0, false
	}
	f := []plan862{{}}
	peak := 1
	for i, x := range p {
		if x.fullyDead() {
			continue
		}
		n := make([]plan862, 0, 2*len(f))
		n = append(n, f...)
		for _, v := range f {
			if v.cost+x.Size <= budget {
				n = append(n, plan862{v.cost + x.Size, v.gain + x.benefit(), v.set | uint64(1)<<i})
			}
		}
		slices.SortFunc(n, func(a, b plan862) int {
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
			return plan862{}, peak, false
		}
	}
	return f[len(f)-1], peak, true
}

// Only linked in this test build: actual native selection economics, all later
// native space fit, mark, stage, retirement and verification unchanged.
var backlogBudget862, backlogBudgetApplied862 bool

func selectBudget862(packs []packUsage, budget int64, rep *MaintReport) ([]packUsage, bool) {
	if len(packs) > 24 {
		return nil, false
	}
	for _, p := range packs {
		if p.tier != tierHot || p.join || p.mergeOnly || p.optional || p.ref {
			return nil, false
		}
	}
	q := slices.Clone(packs)
	slices.SortStableFunc(q, func(a, b packUsage) int {
		if n := cmp.Compare(btoi(b.fullyDead()), btoi(a.fullyDead())); n != 0 {
			return n
		}
		ax, bx := float64(a.benefit())/float64(max(1, a.Size)), float64(b.benefit())/float64(max(1, b.Size))
		if n := cmp.Compare(bx, ax); n != 0 {
			return n
		}
		return cmp.Compare(b.benefit(), a.benefit())
	})
	best, peak, ok := optimal862(q, budget)
	if !ok || peak > 4096 {
		return nil, false
	}
	selected := packs[:0]
	for i, p := range q {
		if p.fullyDead() {
			rep.DeadSourceBytes += p.Size
		} else if best.set&(uint64(1)<<i) != 0 {
			rep.RewriteSourceBytes += p.Size
		} else {
			rep.PacksDeferred++
			rep.DeferredSourceBytes += p.Size
			continue
		}
		selected = append(selected, p)
	}
	backlogBudgetApplied862 = true
	return selected, true
}
func physical862(t *testing.T, s *Store) int64 {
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
func TestBacklogMaintBudget862(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_862_ROOT")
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
				t.Logf("pack862 variant=%d size=%d benefit=%d live=%d dead=%d", variant, p.Size, p.benefit(), p.LiveRecords, p.DeadRecords)
			}
			if partial < 5 || sum < 1<<20 {
				t.Fatal("insufficient real partial native candidates", partial, sum)
			}
			t.Logf("fixture862 variant=%d partial=%d dead=%d partial_bytes=%d pruned=%d", variant, partial, dead, sum, pr.VersionsPruned)
			// Clone exact closed source for balanced stock/reference pairs.
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, percent := range []int{13, 25, 38, 50, 75} {
				budget := int64(percent) * sum / 100
				for m := 0; m < 2; m++ {
					mode := (variant + percent + m) % 2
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
					before := physical862(t, q)
					o := defaultMaintOptions()
					o.MaxRewriteBytes = budget
					o.MaxSourcePacks = 0
					o.MaxLivePercent = 90
					o.TargetBytes = 1 << 20
					o.Compress = false
					o.RecompressRaw = false
					backlogBudgetApplied862 = false
					backlogBudget862 = mode == 1
					st := time.Now()
					rep, e := q.maintainOnline(context.Background(), o)
					wall := time.Since(st)
					backlogBudget862 = false
					if mode == 1 && !backlogBudgetApplied862 {
						t.Fatal("reference selection not exercised")
					}
					if e != nil {
						t.Fatal(e)
					}
					after := physical862(t, q)
					t.Logf("actual862 variant=%d percent=%d mode=%d budget=%d source=%d gross=%d netpack=%d reportnet=%d written=%d retired=%d deferred=%d wall=%s", variant, percent, mode, budget, rep.RewriteSourceBytes, rep.PackBytesReclaimed, before-after, rep.NetBytesReclaimed, rep.PacksWritten, rep.PacksRetired, rep.PacksDeferred, wall)
					if rep.RewriteSourceBytes > budget {
						t.Fatal("native budget exceeded")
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
					if physical862(t, q) != after {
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
