package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type duty858sample struct {
	at    time.Time
	dur   time.Duration
	whole bool
}
type duty858log struct {
	mu   sync.Mutex
	rows []duty858sample
	bad  atomic.Int64
}

func (l *duty858log) take(a, b time.Time) (int, int, time.Duration, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var whole, small []time.Duration
	for _, x := range l.rows {
		if x.at.Before(a) || x.at.After(b) {
			continue
		}
		if x.whole {
			whole = append(whole, x.dur)
		} else {
			small = append(small, x.dur)
		}
	}
	p := func(x []time.Duration) time.Duration {
		if len(x) == 0 {
			return 0
		}
		slices.Sort(x)
		return x[min(len(x)-1, len(x)*99/100)]
	}
	return len(whole), len(small), p(whole), p(small)
}
func TestBacklogMaintPacing858(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_858_ROOT")
	source, err := os.ReadFile(filepath.Join(root, "rows122", "data", "pdal-autzen-real.laz"))
	if err != nil {
		t.Fatal(err)
	}
	source2, err := os.ReadFile(filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat"))
	if err != nil {
		t.Fatal(err)
	}
	source = append(source[:24<<20:24<<20], source2[:24<<20]...)
	const piece = 64 << 10
	const n = 768
	if len(source) < n*piece {
		t.Fatal("source insufficient")
	}
	original := map[string][]byte{}
	current := map[string][]byte{}
	var keys []string
	dir := t.TempDir()
	old := smallObjectSegments
	smallObjectSegments = false
	s, e := OpenStore(dir)
	if e != nil {
		smallObjectSegments = old
		t.Fatal(e)
	}
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("b"))
	for j := 0; j < n; j++ {
		k := fmt.Sprintf("key%03d", j)
		body := source[j*piece : (j+1)*piece]
		original[k] = body
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
		if j%2 == 1 {
			keys = append(keys, k)
			current[k] = body
		}
	}
	must(s.Close())
	smallObjectSegments = old
	co := defaultCompactOptions()
	co.TargetBytes = 4 << 20
	co.MinBytes = 1
	co.Compress = false
	co.Layout = layoutDigest
	cr, e := compactStore(dir, co)
	must(e)
	t.Logf("native compact raw fixture packs=%d records=%d bytes=%d skipped=%d", cr.PacksWritten, cr.ChunksPacked, cr.PackBytes, cr.Skipped)
	s, e = OpenStore(dir)
	must(e)
	for j := 0; j < n; j += 2 {
		must(s.DeleteObject("b", fmt.Sprintf("key%03d", j)))
	}
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	rr, e := s.computeReachability(false)
	must(e)
	if !rr.OK() {
		t.Fatal("initial reachability", rr.Issues)
	}
	partial := 0
	var debt int64
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.partiallyDead() {
			partial++
			debt += u.Reclaimable
		}
	}
	t.Logf("fixture native partial=%d debt=%d logical=%d pruned=%d", partial, debt, n*piece, pr.VersionsPruned)
	if partial < 3 || debt < 1<<20 {
		t.Fatal("no real native debt", partial, debt)
	}
	must(s.Close())
	for _, readers := range []int{2} {
		for _, arm := range []int{25, -25, -50, 50} {
			t.Run(fmt.Sprintf("readers%d-arm%d", readers, arm), func(t *testing.T) {
				clone := t.TempDir()
				must(filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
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
				}))
				s, e := openStoreWith(clone, true, true, true)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				logical := int64(n * piece)
				packBytes := func() int64 {
					var n int64
					st := s.packSnap()
					for i, p := range st.packs {
						if st.isGone(uint32(i)) || p.open {
							continue
						}
						fi, e := os.Stat(p.path)
						if e != nil || fi.Size() != p.size {
							t.Fatal("exact physical sealed file size", p.id, e)
						}
						n += fi.Size()
					}
					return n
				}
				physicalBefore := packBytes()
				cred := Credentials{AccessKeyID: "LOCALTEST858ONLYKEY", SecretAccessKey: "local-test-only-not-a-real-credential-858"}
				svc := httptest.NewServer(NewServer(s, cred, "us-east-1"))
				defer svc.Close()
				client := svc.Client()
				client.Timeout = 10 * time.Second
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var wg sync.WaitGroup
				log := &duty858log{}
				for i := 0; i < readers; i++ {
					wg.Add(1)
					go func(worker int) {
						defer wg.Done()
						for seq := 0; ctx.Err() == nil; seq++ {
							key := keys[(seq+worker)%len(keys)]
							body := current[key]
							whole := (seq+worker)%4 == 0
							off := (seq*4093 + worker*109) % (len(body) - 4096)
							req, e := http.NewRequestWithContext(ctx, "GET", svc.URL+"/b/"+key, nil)
							if e != nil {
								log.bad.Add(1)
								return
							}
							want := body
							status := 200
							if !whole {
								req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+4095))
								want = body[off : off+4096]
								status = 206
							}
							if e = signSigV4Request(req, cred, "us-east-1", emptySHA256Hex, time.Now()); e != nil {
								log.bad.Add(1)
								return
							}
							st := time.Now()
							resp, e := client.Do(req)
							if e != nil {
								if ctx.Err() == nil {
									log.bad.Add(1)
								}
								return
							}
							got, e := io.ReadAll(resp.Body)
							resp.Body.Close()
							at := time.Now()
							if e != nil || resp.StatusCode != status || !bytes.Equal(got, want) {
								if ctx.Err() == nil {
									log.bad.Add(1)
								}
								return
							}
							log.mu.Lock()
							log.rows = append(log.rows, duty858sample{at, at.Sub(st), whole})
							log.mu.Unlock()
						}
					}(i)
				}
				baseStart := time.Now()
				time.Sleep(1200 * time.Millisecond)
				baseEnd := time.Now()
				bw, br, pw, pr99 := log.take(baseStart, baseEnd)
				t.Logf("baseline readers=%d arm=%d keys=%d logical=%d pruned=%d whole_n=%d range_n=%d whole_p99=%s range_p99=%s", readers, arm, len(keys), logical, pr.VersionsPruned, bw, br, pw, pr99)
				duty := arm
				if duty < 0 {
					duty = -duty
				}
				deadline := time.Now().Add(25 * time.Second)
				begin := time.Now()
				totalRetired, totalWritten := 0, 0
				var reclaimed, netReported int64
				drained, confirming := false, false
				var passes int
				for passes < 24 && time.Now().Before(deadline) {
					opt := defaultMaintOptions()
					opt.Wait = 2 * time.Second
					opt.MaxSourcePacks = 2
					opt.Compress = true
					opt.TargetBytes = 4 << 20
					opt.MaxLivePercent = 90
					opt.DutyPercent = duty
					at := time.Now()
					rep, e := s.maintainOnline(ctx, opt)
					end := time.Now()
					if e != nil {
						cancel()
						wg.Wait()
						t.Fatal("maintenance", e)
					}
					passes++
					totalRetired += rep.PacksRetired
					totalWritten += rep.PacksWritten
					reclaimed += rep.PackBytesReclaimed
					netReported += rep.NetBytesReclaimed
					nw, nr, w99, r99 := log.take(at, end)
					// Controller sees actual recent user-perceived service, including idle gaps.
					cw, cr, cpw, cpr := log.take(maxTime858(begin, end.Add(-700*time.Millisecond)), end)
					ratio := 0.
					if cw >= 64 && cr >= 64 && pw > 0 && pr99 > 0 {
						ratio = max(float64(cpw)/float64(pw), float64(cpr)/float64(pr99))
					}
					t.Logf("controller samples whole=%d range=%d p99=%s/%s ratio=%f", cw, cr, cpw, cpr, ratio)
					t.Logf("pass readers=%d arm=%d pass=%d duty=%d wall=%s whole_n=%d range_n=%d whole_p99=%s range_p99=%s ratio=%.4f candidates=%d deferred=%d retired=%d written=%d reclaimed=%d reason=%q", readers, arm, passes, duty, end.Sub(at), nw, nr, w99, r99, ratio, rep.CandidatePacks, rep.PacksDeferred, rep.PacksRetired, rep.PacksWritten, rep.PackBytesReclaimed, rep.Deferred)
					if !rep.continuation() {
						if rep.foundNothing() {
							drained = true
							break
						}
						if confirming || rep.Deferred != "" || rep.Error != "" || rep.Canceled || rep.PacksDeferred > 0 || rep.DeadDeferred || rep.LooseDeferred > 0 {
							break
						}
						// One separate confirmation after apparent completion, never infer drained from no continuation.
						confirming = true
						continue
					}
					if arm == 0 && ratio > 0 {
						if ratio > 1.5 {
							duty = max(25, duty-10)
						} else if ratio < 1.15 {
							duty = min(75, duty+5)
						}
					}
					runner := maintRunner{opt: opt, every: 15 * time.Second}
					runner.opt.DutyPercent = duty
					stockGap := runner.continueGap(&rep)
					wall := rep.Finished.Sub(rep.Started)
					idle := min(wall, time.Duration(rep.PaceMicros+rep.YieldMicros)*time.Microsecond)
					active := wall - idle
					wanted := active / time.Duration(duty) * time.Duration(100-duty)
					accountedGap := min(runner.every, max(maintContinueMinGap, wanted-idle))
					gap := stockGap
					if arm < 0 {
						gap = accountedGap
					}
					t.Logf("pacing858 pass=%d arm=%d active=%s idle=%s wall=%s stock_gap=%s accounted_gap=%s chosen=%s", passes, arm, active, idle, wall, stockGap, accountedGap, gap)
					if left := time.Until(deadline); left > 0 {
						time.Sleep(min(gap, left))
					}
				}
				end := time.Now()
				cancel()
				wg.Wait()
				if log.bad.Load() != 0 {
					t.Fatal("foreground exact reads", log.bad.Load())
				}
				nw, nr, w99, r99 := log.take(begin, end)
				t.Logf("summary readers=%d arm=%d drained=%v passes=%d wall=%s retired=%d written=%d reclaimed=%d whole_n=%d range_n=%d whole_p99=%s range_p99=%s", readers, arm, drained, passes, end.Sub(begin), totalRetired, totalWritten, reclaimed, nw, nr, w99, r99)
				// All current logical bytes must remain exact after every maintenance lane.
				ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel2()
				for _, k := range keys {
					req, e := http.NewRequestWithContext(ctx2, "GET", svc.URL+"/b/"+k, nil)
					if e != nil {
						t.Fatal(e)
					}
					if e = signSigV4Request(req, cred, "us-east-1", emptySHA256Hex, time.Now()); e != nil {
						t.Fatal(e)
					}
					resp, e := client.Do(req)
					if e != nil {
						t.Fatal(e)
					}
					body, e := io.ReadAll(resp.Body)
					resp.Body.Close()
					if e != nil || resp.StatusCode != 200 || !bytes.Equal(body, current[k]) {
						t.Fatal("final exact native read", k, e)
					}
				}
				rr, e := s.computeReachability(false)
				if e != nil || !rr.OK() {
					t.Fatal("final reachability", e)
				}
				pending := 0
				for _, u := range s.packUsagesLive(rr.liveSet()) {
					if u.partiallyDead() {
						pending++
					}
				}
				physicalAfter := packBytes()
				t.Logf("physical lane readers=%d arm=%d before=%d after=%d net=%d pending=%d report_total_net=%d", readers, arm, physicalBefore, physicalAfter, physicalBefore-physicalAfter, pending, netReported)
				if drained && pending != 0 {
					t.Fatal("drained but partial debt remains")
				}
				if totalRetired == 0 || totalWritten == 0 || reclaimed == 0 {
					t.Fatal("no maintenance debt processed")
				}
				deep, e := s.Verify(true)
				if e != nil || !deep.OK() {
					t.Fatal("native deep", e, deep.Issues)
				}
				svc.Close()
				must(s.Close())
				reopened, e := OpenStore(clone)
				must(e)
				defer reopened.Close()
				post := int64(0)
				st := reopened.packSnap()
				for i, p := range st.packs {
					if st.isGone(uint32(i)) || p.open {
						continue
					}
					fi, e := os.Stat(p.path)
					if e != nil || fi.Size() != p.size {
						t.Fatal("reopen physical pack file", p.id, e)
					}
					post += fi.Size()
				}
				if post != physicalAfter {
					t.Fatal("reopen physical sealed bytes differ", post, physicalAfter)
				}
				t.Logf("reopen physical packs=%d", post)

			})
		}
	}
}

func maxTime858(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
