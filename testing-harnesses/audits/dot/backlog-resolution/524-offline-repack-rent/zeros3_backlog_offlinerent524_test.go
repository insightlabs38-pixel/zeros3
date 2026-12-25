package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func rent524CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogOfflineRent524(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, family := range []struct{ name, file string }{{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		data, e := os.ReadFile(filepath.Join(root, family.file))
		if e != nil {
			t.Fatal(e)
		}
		if len(data) < 64*32768 {
			t.Fatalf("corpus too short %d", len(data))
		}
		for _, c := range []struct {
			name string
			dead int
			days float64
		}{{"10pct-fresh", 7, .5}, {"10pct-old", 7, 28}, {"20pct-old", 13, 14}, {"40pct-fresh", 26, .5}} {
			for _, useRent := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/rent%v", family.name, c.name, useRent), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					body := func(i int) []byte { return data[i*32768 : i*32768+16384] }
					for i := 0; i < 64; i++ {
						p := body(i)
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), sink: looseSink{s.newCASBatch()}})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprintf("k/%03d", i), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					_, e = compactStore(dir, compactOptions{Tier: tierHot, TargetBytes: 2 << 20, MinBytes: 1, Compress: false, PackSmall: false, Layout: layoutLocality})
					if e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for i := 0; i < c.dead; i++ {
						if e = s.DeleteObject("b", fmt.Sprintf("k/%03d", i)); e != nil {
							t.Fatal(e)
						}
					}
					keep := 0
					pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
					if e != nil || len(pr.Versions) != c.dead {
						t.Fatalf("prune %v n=%d", e, len(pr.Versions))
					}
					if e = s.ApplyHistoryPrune(&pr); e != nil {
						t.Fatal(e)
					}
					rr, e := s.reachabilityScan(false, nil)
					if e != nil || !rr.OK() {
						t.Fatal("ordinary reachability", e)
					}
					us := s.packUsagesLive(rr.liveSet())
					var u packUsage
					var initial int64
					var dataPacks int
					for _, p := range us {
						initial += p.Size
						if p.LiveManifestRecords == 0 && p.LiveRecords > 0 && p.partiallyDead() {
							u = p
							dataPacks++
						} else if p.Size > 0 && !p.fullyDead() && p.partiallyDead() && p.Utilization*100 >= 75 {
							t.Fatalf("unexpected additional threshold-sensitive pack %v", p)
						}
					}
					if dataPacks != 1 {
						t.Fatalf("expected one partly live data pack %v", us)
					}
					// Controlled logical observation ages, not genuine historical age or load.
					now := time.Now().UTC()
					ledger := s.packFacts(us)
					f := ledger.of(u.ID)
					f.accrue(float64(u.Reclaimable), now.Add(-time.Duration(c.days*24*float64(time.Hour))))
					f.accrue(float64(u.Reclaimable), now)
					ledger.dirty[u.ID] = true
					ledger.save(dir)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					rr, e = s.reachabilityScan(false, nil)
					if e != nil || !rr.OK() {
						t.Fatal("reopen mark", e)
					}
					us = s.packUsagesLive(rr.liveSet())
					same := false
					for _, p := range us {
						if p.ID == u.ID && p.Reclaimable == u.Reclaimable {
							same = true
						}
					}
					if !same {
						t.Fatal("changed current data-pack liveness")
					}
					fact := s.packFacts(us).m[u.ID]
					if fact == nil || fact.rent == 0 {
						t.Fatal("native ledger did not persist")
					}
					price := realizeDays * float64(u.Size)
					eligible := fact.rent >= price && float64(u.Reclaimable) >= max(realizeMin*float64(u.Size), realizeBytes)
					pct := 75
					if useRent && eligible {
						pct = 100
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					opt := repackOptions{Tier: "hot", TargetBytes: 2 << 20, MaxLivePercent: pct, Compress: false}
					opt.DryRun = true
					dry, e := repackStore(dir, opt)
					if e != nil {
						t.Fatal(e)
					}
					opt.DryRun = false
					cpu, at := rent524CPU(), time.Now()
					r, e := repackStore(dir, opt)
					if e != nil {
						t.Fatal(e)
					}
					elapsed, spent := time.Since(at), rent524CPU()-cpu
					if r.PacksSelected != dry.PacksSelected {
						t.Fatal("selection changed", r.PacksSelected, dry.PacksSelected)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					for i := c.dead; i < 64; i++ {
						ent, m, e := s.headServed("b", fmt.Sprintf("k/%03d", i))
						if e != nil || ent.size != int64(len(body(i))) {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, 0, ent.size)
						if e != nil || !bytes.Equal(got, body(i)) {
							t.Fatal("body exact", i, e)
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native deep", e, v.Issues)
					}
					rr, e = s.reachabilityScan(false, nil)
					if e != nil || !rr.OK() {
						t.Fatal("post mark", e)
					}
					var final int64
					for _, p := range s.packUsagesLive(rr.liveSet()) {
						final += p.Size
					}
					t.Logf("family=%s cohort=%s rent_arm=%v data_pack_before=%d live=%d reclaim_est=%d observed_days=%.2f rent=%.0f price=%.0f eligible=%v selected=%d threshold=%d dry_reclaimed=%d actual_reclaimed=%d physical_delta=%d bytes_written=%d bytes_read=%d cpu=%s wall=%s verified=%d", family.name, c.name, useRent, u.Size, u.LiveBytes, u.Reclaimable, c.days, fact.rent, price, eligible, r.PacksSelected, pct, dry.BytesReclaimed, r.BytesReclaimed, initial-final, r.BytesWritten, r.BytesRead, spent, elapsed, 64-c.dead)
				})
			}
		}
	}
}
