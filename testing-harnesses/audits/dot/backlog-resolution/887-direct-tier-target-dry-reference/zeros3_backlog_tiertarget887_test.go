package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu887() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTierTargetsReference887(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_887_ROOT")
	names := []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "dex111-corpus/calendar-25.dex", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"}
	var data [][]byte
	for _, f := range names {
		b, e := os.ReadFile(filepath.Join(root, f))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for _, count := range []int{128, 1024} {
		if count == 1024 && os.Getenv("ZEROS3_887_RACE_SMALL") != "" {
			continue
		}
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			dir := t.TempDir()
			old := smallObjectSegments
			smallObjectSegments = false
			defer func() { smallObjectSegments = old }()
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			wanted := map[string][]byte{}
			for i := 0; i < 4; i++ {
				s, e := OpenStore(dir)
				must(e)
				if i == 0 {
					must(s.CreateBucket("b"))
				}
				n := count
				if i == 3 {
					n = count / 4
				}
				for j := 0; j < n; j++ {
					k := fmt.Sprintf("t%d-%05d", i, j)
					size := 1024 + (j%7)*1024
					at := (j*8191 + i*7019) % (len(data[i]) - size)
					body := data[i][at : at+size]
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					must(e)
					wanted[k] = body
				}
				must(s.Close())
				if i < 3 {
					co := defaultCompactOptions()
					co.TargetBytes = 256 << 10
					co.MinBytes = 1
					co.Compress = false
					co.Tier = tier(i)
					co.PackSmall = true
					cr, e := compactStore(dir, co)
					must(e)
					if cr.PacksWritten == 0 {
						t.Fatal("real tier packs", i)
					}
					t.Logf("fixture887 tier=%d packs=%d records=%d bytes=%d", i, cr.PacksWritten, cr.ChunksPacked, cr.PackBytes)
				}
			}
			s, e := OpenStore(dir)
			must(e)
			defer s.Close()
			for j := 0; j < count; j += 17 {
				k := fmt.Sprintf("t%d-%05d", j%3, j)
				must(s.DeleteObject("b", k))
				delete(wanted, k)
			}
			keep := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			must(e)
			must(s.ApplyHistoryPrune(&pr))
			// Add retained historical data through native ordinary operations.
			k := "t0-00001"
			body := data[3][100:4900]
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			must(e)
			wanted[k] = body
			up, e := s.CreateMultipartUpload("b", "pending", "", nil)
			must(e)
			part := data[0][500 : 500+(16<<10)]
			done = s.beginOp()
			e = s.requireUpload("b", "pending", up)
			if e == nil {
				ing, e = s.ingestStream(bytes.NewReader(part), true, ingestOptions{size: int64(len(part))})
				if e == nil {
					_, e = s.commitPart("b", "pending", up, 1, ing)
				}
			}
			done()
			must(e)
			pol := tierPolicy{rules: []tierPolicyRule{
				{Scope: "current", Bucket: "b", Prefix: "t1-", Tier: "warm"},
				{Scope: "current", Bucket: "b", Prefix: "t2-", Tier: "cold"},
				{Scope: "current", Bucket: "b", Prefix: "t3-", Tier: "cold"},
			}}
			rs := pol.resolver()
			var oracle []byte
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 3; j++ {
					mode := (j + rep) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, c := time.Now(), cpu887()
					tg := &tierTargets{want: map[string]chunkWant{}}
					obs := tg.observer(rs)
					if mode == 1 {
						tg.binary887 = map[[32]byte]chunkWant{}
						obs = func(sc rootScope, bucket, key string, chunks []chunkRef) {
							target := rs.resolve(sc, bucket, key)
							for _, ch := range chunks {
								sum, e := decodeHexSHA256(ch.SHA256)
								if e != nil {
									t.Fatal("validated root digest", e)
								}
								w, ok := tg.binary887[sum]
								if !ok {
									w.t = target
								}
								w.t = min(w.t, target)
								w.mask |= 1 << target
								tg.binary887[sum] = w
							}
						}
					}
					var rr reachabilityResult
					var e error
					if mode == 2 {
						tg.binary887 = map[[32]byte]chunkWant{}
						rr, e = s.reachabilityScanOpts(reachOpts{obs887: func(sc rootScope, bucket, key string) func([32]byte) {
							target := rs.resolve(sc, bucket, key)
							return func(sum [32]byte) {
								w, ok := tg.binary887[sum]
								if !ok {
									w.t = target
								}
								w.t = min(w.t, target)
								w.mask |= 1 << target
								tg.binary887[sum] = w
							}
						}})
						if rr.ReferencedChunks != nil || rr.ChunkLength != nil {
							t.Fatal("unused maps materialized")
						}
					} else {
						rr, e = s.computeReachabilityObserved(false, obs)
					}

					must(e)
					report, e := s.rebalance(&rr, tg, rebalanceOptions{TargetBytes: 256 << 10})
					must(e)
					report.PolicyRules = len(pol.rules)
					used, wall := cpu887()-c, time.Since(at)
					runtime.ReadMemStats(&b)
					if !report.LiveSetOK || !report.DryRun || report.PacksTotal == 0 {
						t.Fatal("exact native dry plan", report)
					}
					wire, e := json.Marshal(report)
					must(e)
					var human bytes.Buffer
					printRebalanceHuman(&human, report)
					wire = append(wire, human.Bytes()...)
					if oracle == nil {
						oracle = bytes.Clone(wire)
					} else if !bytes.Equal(oracle, wire) {
						t.Fatal("native exact rebalance report", string(oracle), string(wire))
					}
					n := len(tg.want) + len(tg.binary887)
					t.Logf("tiertarget887 count=%d rep=%d mode=%d targets=%d packs=%d alloc=%d cpu=%s wall=%s", count, rep, mode, n, report.PacksTotal, b.TotalAlloc-a.TotalAlloc, used, wall)
				}
			}
			for k, w := range wanted {
				_, sm, e := s.headServed("b", k)
				must(e)
				got, e := s.readServedRange(sm, 0, int64(len(w)))
				if e != nil || !bytes.Equal(got, w) {
					t.Fatal("original complete body", k, e)
				}
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native deep", e, deep.Issues)
			}

		})
	}
}
