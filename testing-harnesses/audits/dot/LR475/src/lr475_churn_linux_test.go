package main

import (
	"bytes"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestLR475Churn(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, rich := range []bool{false, true} {
		t.Run(fmt.Sprint("rich=", rich), func(t *testing.T) {
			const keys = 1200
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make(map[string][]byte, keys)
			for rev := range 3 {
				for i := range keys {
					k := fmt.Sprintf("tenant-%d/p-%06d", i%5, i/5)
					width := 4096
					if i%3 == 0 {
						width = 1024
					}
					payload := df72Text(i+rev*10000, width)
					var fields map[string]string
					if rich {
						fields = map[string]string{"note": string(bytes.Repeat([]byte("category-value "), 40))}
					}
					_, e = s.PutObject("b", k, payload, "text/plain", fields)
					mustOK(t, e)
					want[k] = payload
				}
				s.sealSegments()
			}
			mustOK(t, s.Close())
			defer lr473ClusterMetadata.Store(false)
			for pair := range 2 {
				for slot := range 2 {
					rank := (pair+slot)%2 == 1
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					lr473ClusterMetadata.Store(rank)
					for _, phase := range []string{"all-versions", "pruned"} {
						if phase == "pruned" {
							p, e := OpenStore(dir)
							mustOK(t, e)
							keep := 0
							pending, e := p.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
							mustOK(t, e)
							if pending.HistoricalSelected != keys*2 {
								t.Fatal("unexpected prune selection", pending.HistoricalSelected)
							}
							mustOK(t, p.ApplyHistoryPrune(&pending))
							if pending.VersionsPruned != keys*2 {
								t.Fatal("unexpected durable removal", pending.VersionsPruned)
							}
							mustOK(t, p.Close())
							reopened, e := OpenStore(dir)
							mustOK(t, e)
							again, e := reopened.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
							mustOK(t, e)
							if again.HistoricalSelected != 0 {
								t.Fatal("prune did not persist", again.HistoricalSelected)
							}
							mustOK(t, reopened.Close())
							_, e = gcCollect(dir, true)
							mustOK(t, e)
						}
						opt := repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 2 << 20, Compress: true}
						start := time.Now()
						r, e := repackStore(dir, opt)
						mustOK(t, e)
						dt := time.Since(start)
						if r.PacksWritten == 0 && phase != "pruned" {
							t.Fatal("fixture did not activate writer", phase)
						}
						now, e := OpenStore(dir)
						mustOK(t, e)
						v, e := now.Verify(true)
						mustOK(t, e)
						if !v.OK() {
							t.Fatal("verify", phase)
						}
						ps := now.packSnap()
						var logical, physical int64
						for _, p := range ps.packs {
							inf, e := os.Stat(p.path)
							mustOK(t, e)
							logical += inf.Size()
							physical += inf.Sys().(*syscall.Stat_t).Blocks * 512
						}
						for k, b := range want {
							_, got, e := now.GetObject("b", k)
							mustOK(t, e)
							if !bytes.Equal(got, b) {
								t.Fatal("visible object changed", k)
							}
						}
						page, e := now.ListObjectsV2("b", "", "", "", 1000)
						mustOK(t, e)
						times, reads, readBytes, e := lr474ReadPage(now, page, 3)
						mustOK(t, e)
						h := &packHandles{fds: &now.fds}
						for i, x := range page.contents {
							tm, e := now.manifestCreatedAt(x.entry, h)
							mustOK(t, e)
							if !tm.Equal(times[i]) {
								t.Fatal("range timestamp changed")
							}
						}
						h.close()
						t.Logf("LR475 rich=%t rank=%t phase=%s pair=%d packs=%d logical=%d physical=%d copied=%d retired=%d written=%d ns=%d calls=%d bytes=%d", rich, rank, phase, pair, len(ps.packs), logical, physical, r.RecordsCopied, r.PacksDeleted, r.PacksWritten, dt.Nanoseconds(), reads, readBytes)
						mustOK(t, now.Close())
					}
				}
			}
		})
	}
}
