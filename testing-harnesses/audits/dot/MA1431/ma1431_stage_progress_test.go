package main

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func TestMA1431StageProgress(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, size := range []int{8192, 24576} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			root := t.TempDir()
			seed := b4OpenMaint(t, root)
			mustOK(t, seed.CreateBucket("b"))
			want := map[string][]byte{}
			for group := range 2 {
				for i := range 96 {
					k := fmt.Sprintf("g%d/k%04d", group, i)
					body := df72Text(2000+group*1000+i, size)
					_, e := seed.PutObject("b", k, body, "application/octet-stream", nil)
					mustOK(t, e)
					want[k] = body
				}
				seed.sealSegments()
			}
			for i := range 96 {
				k := fmt.Sprintf("g0/k%04d", i)
				mustOK(t, seed.DeleteObject("b", k))
				delete(want, k)
			}
			zero := 0
			prune, e := seed.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
			mustOK(t, e)
			mustOK(t, seed.ApplyHistoryPrune(&prune))
			uses := df72Usages(t, seed)
			if len(uses) != 2 {
				t.Fatal("expected two independent source packs", len(uses))
			}
			dead, live := 0, 0
			for _, p := range uses {
				if p.fullyDead() {
					dead++
				}
				if p.rawCandidate() {
					live++
				}
			}
			if dead != 1 || live != 1 {
				t.Fatal("fixture requires one dead and one live raw pack", dead, live)
			}
			mustOK(t, seed.Close())
			var physical int64
			for _, lane := range []string{"roomy", "floor", "cap-fit", "cap-fail"} {
				t.Run(lane, func(t *testing.T) {
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					s := b4OpenMaint(t, dir)
					opt := df72TestOpts()
					var allowed int64
					s.space.floor = 0 // test-only; never fill or reconfigure the host volume
					switch lane {
					case "floor":
						allowed = physical + (32 << 10)
						s.space.floor = 64 << 20
						s.space.statfs = func(string) (int64, int64, error) { return (16 << 20) + allowed, 1 << 30, nil }
					case "cap-fit":
						allowed = physical + (32 << 10)
						opt.MaxStageBytes = allowed
					case "cap-fail":
						allowed = 16 << 10
						opt.MaxStageBytes = allowed
					}
					r, e := s.maintainOnline(context.Background(), opt)
					mustOK(t, e)
					switch lane {
					case "roomy":
						if r.PacksWritten != 1 || r.PacksRetired != 2 || r.Deferred != "" {
							t.Fatalf("roomy control: %+v", r)
						}
						physical = r.BytesWritten
						if physical <= 16<<10 {
							t.Fatal("too-small live replacement")
						}
					case "floor":
						if r.SpaceDeferred != 1 || r.PacksWritten != 0 || r.PacksRetired != 1 || r.Deferred != "" {
							t.Fatalf("reserved floor control: %+v", r)
						}
					case "cap-fit":
						if r.PacksWritten != 1 || r.PacksRetired != 2 || r.BytesWritten != physical || r.BytesWritten > allowed {
							t.Fatalf("actual staged bytes should fit: %+v", r)
						}
					case "cap-fail":
						if r.Deferred == "" || r.PacksWritten != 0 || r.PacksRetired != 0 {
							t.Fatalf("dead retirement not blocked as expected: %+v", r)
						}
					}
					temps, e := filepath.Glob(filepath.Join(tierTmpDir(dir, tierHot), "pack-*.tmp"))
					mustOK(t, e)
					if len(temps) > 0 {
						t.Fatal("abandoned current stage files retain bytes", temps)
					}
					t.Logf("MA1431 size=%d lane=%s allowance=%d written=%d retired=%d bytes_written=%d reclaimed=%d stage_deferred=%t floor_deferred=%d",
						size, lane, allowed, r.PacksWritten, r.PacksRetired, r.BytesWritten, r.NetBytesReclaimed, r.Deferred != "", r.SpaceDeferred)
					if lane == "cap-fail" {
						opt.Repack = false
						gc, e := s.maintainOnline(context.Background(), opt)
						mustOK(t, e)
						if gc.PacksRetired != 1 || gc.PacksWritten != 0 || gc.NetBytesReclaimed <= 0 || gc.Deferred != "" {
							t.Fatalf("dead-only fallback: %+v", gc)
						}
						t.Logf("MA1431 fallback size=%d reclaim=%d", size, gc.NetBytesReclaimed)
					}
					mustOK(t, s.Close())
					v, e := OpenStore(dir)
					mustOK(t, e)
					defer v.Close()
					proof, e := v.Verify(true)
					mustOK(t, e)
					if !proof.OK() {
						t.Fatalf("deep reopen: %+v", proof)
					}
					for k, d := range want {
						_, got, e := v.GetObject("b", k)
						mustOK(t, e)
						if !bytes.Equal(got, d) {
							t.Fatal("retained object changed", k)
						}
					}
				})
			}
		})
	}
}
