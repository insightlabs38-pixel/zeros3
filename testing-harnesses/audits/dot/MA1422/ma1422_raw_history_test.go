package main

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func TestMA1422RawHistory(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	type state struct {
		written, retired, declined int
		net, probe                 int64
	}
	var changes int
	for _, width := range []int{1024, 2048, 5000, 10000} {
		for _, coded := range []int{12, 24, 40} {
			for _, drop := range []int{12, 18} {
				t.Run(fmt.Sprintf("width=%d/text=%d/drop=%d", width, coded, drop), func(t *testing.T) {
					const n = 128
					root := t.TempDir()
					seed, e := OpenStore(root)
					mustOK(t, e)
					mustOK(t, seed.CreateBucket("b"))
					want := make([][]byte, n)
					lose := make([]bool, n)
					order := rand.New(rand.NewPCG(uint64(width), uint64(coded))).Perm(n)
					for i, k := range order {
						if k < coded {
							want[i] = df72Text(8000+k, width)
						} else {
							want[i] = b4Body(8000+k, width)
							lose[i] = k < coded+drop
						}
						_, e = seed.PutObject("b", fmt.Sprintf("k%04d", i), want[i], "application/octet-stream", nil)
						mustOK(t, e)
					}
					seed.sealSegments()
					mustOK(t, seed.Close())
					var results [2]state
					for mode := range 2 {
						t.Run(fmt.Sprintf("mode=%d", mode), func(t *testing.T) {
							dir := t.TempDir()
							copyTreeT(t, root, dir)
							s := b4OpenMaint(t, dir)
							before := s.packSnap()
							if len(before.packs) != 1 || before.packs[0].deflated != 0 {
								t.Fatal("expected exactly one fully raw source pack")
							}
							id := before.packs[0].id
							ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
							defer cancel()
							opt := defaultMaintOptions()
							opt.MaxRewriteBytes = 1
							first, e := s.maintainOnline(ctx, opt)
							mustOK(t, e)
							if first.RawProbeBytes == 0 || first.PacksWritten != 0 {
								t.Fatalf("sampling pass not confined to planning: %+v", first)
							}
							for i, dead := range lose {
								if dead {
									mustOK(t, s.DeleteObject("b", fmt.Sprintf("k%04d", i)))
								}
							}
							k := 0
							prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
							mustOK(t, e)
							mustOK(t, s.ApplyHistoryPrune(&prune))
							now := s.packSnap()
							if len(now.packs) != 1 || now.packs[0].id != id {
								t.Fatal("pruning changed immutable source pack identity")
							}
							if mode == 1 {
								s.maintRawSaving = nil
							}
							opt.MaxRewriteBytes = 0
							rep, e := s.maintainOnline(ctx, opt)
							mustOK(t, e)
							if rep.RawCandidateBytes == 0 || (rep.RawProbeBytes > 0) != (mode == 1) {
								t.Fatalf("second pass did not reach planned stale/fresh raw screen: %+v", rep)
							}
							results[mode] = state{rep.PacksWritten, rep.PacksRetired, rep.RawDeclined, rep.NetBytesReclaimed, rep.RawProbeBytes}
							mustOK(t, s.Close())
							r, e := OpenStore(dir)
							mustOK(t, e)
							defer r.Close()
							got, e := r.Verify(true)
							mustOK(t, e)
							if !got.OK() {
								t.Fatalf("deep reopen: %+v", got)
							}
							for i, body := range want {
								_, data, e := r.GetObject("b", fmt.Sprintf("k%04d", i))
								if lose[i] {
									if e == nil {
										t.Fatal("deleted object visible", i)
									}
									continue
								}
								mustOK(t, e)
								if !bytes.Equal(data, body) {
									t.Fatal("surviving bytes changed", i)
								}
							}
							t.Logf("MA1422 width=%d text=%d drop=%d fresh=%t written=%d retired=%d declined=%d net=%d probe=%d",
								width, coded, drop, mode == 1, rep.PacksWritten, rep.PacksRetired, rep.RawDeclined, rep.NetBytesReclaimed, rep.RawProbeBytes)
						})
					}
					if results[0].written != results[1].written || results[0].declined != results[1].declined {
						changes++
						t.Logf("MA1422 changed width=%d text=%d drop=%d cached=%+v fresh=%+v", width, coded, drop, results[0], results[1])
					}
				})
			}
		}
	}
	t.Logf("MA1422 changes=%d", changes)
}
