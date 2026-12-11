package main

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func TestMA1434WarmPrune(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	type state struct {
		written, retired, declined int
		net, probe                 int64
	}
	var changes, deltaControls, memoControls int
	original := liveGraphOn
	defer func() { liveGraphOn = original; ma1425On.Store(false) }()
	for _, graph := range []bool{true} {
		liveGraphOn = graph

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
						var results [3]state
						for mode := range 3 {
							t.Run(fmt.Sprintf("mode=%d", mode), func(t *testing.T) {
								dir := t.TempDir()
								copyTreeT(t, root, dir)
								s := b4OpenMaint(t, dir)
								ma1425On.Store(mode == 2)
								ma1425Invalidated.Store(0)
								ma1425DeltaPass.Store(0)

								before := s.packSnap()
								if len(before.packs) != 1 || before.packs[0].deflated != 0 {
									t.Fatal("expected exactly one fully raw source pack")
								}
								id := before.packs[0].id
								ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
								defer cancel()
								opt := defaultMaintOptions()
								opt.MaxRewriteBytes = 1
								opt.reuse = true
								first, e := s.maintainOnline(ctx, opt)
								mustOK(t, e)
								if first.RawProbeBytes == 0 || first.PacksWritten != 0 {
									t.Fatalf("sampling pass not confined to planning: %+v", first)
								}
								warm, e := s.maintainOnline(ctx, opt)
								mustOK(t, e)
								if warm.GraphMark != "delta" || s.usage == nil || warm.PacksWritten != 0 || warm.RawProbeBytes != 0 {
									t.Fatalf("stationary mark did not prime usage safely: %+v", warm)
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
								if rep.RawCandidateBytes == 0 || (rep.RawProbeBytes > 0) != (mode != 0) {
									t.Fatalf("second pass did not reach planned stale/fresh raw screen: %+v", rep)
								}
								if graph && mode == 2 && ma1425DeltaPass.Load() > 0 && ma1425Invalidated.Load() > 0 {
									deltaControls++
								}
								results[mode] = state{rep.PacksWritten, rep.PacksRetired, rep.RawDeclined, rep.NetBytesReclaimed, rep.RawProbeBytes}
								if mode == 2 && rep.PacksWritten == 0 {
									earlier := ma1425DeltaPass.Load()
									unchanged, e := s.maintainOnline(ctx, opt)
									mustOK(t, e)
									if graph && ma1425DeltaPass.Load() > earlier && unchanged.RawCandidateBytes > 0 {
										if unchanged.RawProbeBytes != 0 {
											t.Fatal("unchanged exact graph mark re-probed raw payload")
										}
										memoControls++
									}
								}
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
								t.Logf("MA1434 width=%d text=%d drop=%d graph=%t mode=%d invalidated=%d delta_passes=%d written=%d retired=%d declined=%d net=%d probe=%d",
									width, coded, drop, graph, mode, ma1425Invalidated.Load(), ma1425DeltaPass.Load(), rep.PacksWritten, rep.PacksRetired, rep.RawDeclined, rep.NetBytesReclaimed, rep.RawProbeBytes)
							})
						}
						if results[1] != results[2] {
							t.Fatalf("candidate disagreed with fresh-sample planning: fresh=%+v candidate=%+v", results[1], results[2])
						}
						if results[0].written != results[1].written || results[0].declined != results[1].declined {
							changes++
							t.Logf("MA1434 changed width=%d text=%d drop=%d cached=%+v fresh=%+v", width, coded, drop, results[0], results[1])
						}
					})
				}
			}
		}
	}
	t.Logf("MA1434 changes=%d exercised_graph_delta=%d memo_controls=%d", changes, deltaControls, memoControls)
	if deltaControls == 0 || memoControls == 0 {
		t.Fatal("no exact graph-delta invalidate/reuse controls executed")
	}
}
