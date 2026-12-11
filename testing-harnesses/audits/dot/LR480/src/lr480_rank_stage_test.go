package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestLR480RankStage(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, lane := range []struct{ n, limit int }{{8192, 0}, {16384, 1}} {
		t.Run(fmt.Sprintf("%d-%d", lane.n, lane.limit), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range lane.n {
				key := fmt.Sprintf("tenant-%d/k-%06d", i%4, i/4)
				_, e = s.PutObject("b", key, df72Text(i+600, 1024), "text/plain", nil)
				mustOK(t, e)
				if lane.limit > 0 && (i+1)%1024 == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			defer lr473ClusterMetadata.Store(false)
			lr477Projected.Store(true)
			defer lr477Projected.Store(false)
			defer lr478ReuseRanks.Store(false)
			defer lr479Decorate.Store(false)
			defer lr480InMark.Store(false)
			lr473ClusterMetadata.Store(true)
			for pair := range 4 {
				var ids []string
				for slot := range 2 {
					projected := (pair+slot)%2 == 1
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					lr478ReuseRanks.Store(true)
					lr479Decorate.Store(true)
					lr480InMark.Store(projected)
					opts := repackOptions{TargetBytes: 2 << 20, MaxSourcePacks: lane.limit, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, Compress: true}
					before := lr477Slots.Load()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					report, e := repackStore(dir, opts)
					dt := time.Since(start)
					lr478ReuseRanks.Store(false)
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if lane.limit > 0 && (report.RecordsCopied >= lane.n || report.PacksSelected != 1) {
						t.Fatal("source-limited control did not isolate a subset", report.RecordsCopied, report.PacksSelected)
					}
					if report.PacksWritten == 0 {
						t.Fatal("no native repack")
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("verify after ranked repack")
					}
					pids := []string{}
					for _, f := range st.packSnap().packs {
						pids = append(pids, filepath.Base(f.path))
					}
					slices.Sort(pids)
					if slot == 0 {
						ids = pids
					} else if !slices.Equal(ids, pids) {
						t.Fatal("ranked pack bytes changed", ids, pids)
					}
					for i := 0; i < lane.n; i += 7 {
						k := fmt.Sprintf("tenant-%d/k-%06d", i%4, i/4)
						_, got, e := st.GetObject("b", k)
						mustOK(t, e)
						if !bytes.Equal(got, df72Text(i+600, 1024)) {
							t.Fatal("current object changed", k)
						}
					}
					mustOK(t, st.Close())
					t.Logf("LR480 n=%d source_limit=%d mark=%t pair=%d temp_rank_slots=%d ns=%d alloc=%d copies=%d packs=%d", lane.n, lane.limit, projected, pair, lr477Slots.Load()-before, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, report.RecordsCopied, len(pids))
				}
			}
		})
	}
}
