package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type ma882FileBytes struct{ sizes, blocks, files int64 }

func ma882TotalFiles(t *testing.T, root string) ma882FileBytes {
	t.Helper()
	var out ma882FileBytes
	seen := map[[2]uint64]bool{}
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		if d.IsDir() {
			if rel == "tmp" || strings.HasPrefix(rel, "tmp"+string(filepath.Separator)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		s := f.Sys().(*syscall.Stat_t)
		key := [2]uint64{uint64(s.Dev), uint64(s.Ino)}
		if seen[key] {
			return nil
		}
		seen[key] = true
		out.sizes += f.Size()
		out.blocks += s.Blocks * 512
		out.files++
		return nil
	})
	mustOK(t, e)
	return out
}

func TestMA882BoundedRepackPayback(t *testing.T) {
	history := map[string][]string{}
	list, e := os.ReadFile("../inputs.tsv")
	mustOK(t, e)
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		a := strings.Split(line, "\t")
		if len(a) != 4 {
			t.Fatal("bad input ledger")
		}
		history[a[0]] = append(history[a[0]], a[2])
	}
	for _, fam := range []string{"jq", "nginx", "curl"} {
		tags := history[fam]
		if len(tags) != 3 {
			t.Fatal("need all three versions")
		}
		for _, sz := range []int{16384} {
			for _, mode := range []string{"cdc", "future-price"} {
				t.Run(fam+"/"+strconv.Itoa(sz)+"/"+mode, func(t *testing.T) {
					l := newAuthLab(t)
					var payload int64
					for _, tag := range tags {
						b, e := os.ReadFile(fmt.Sprintf("../data/%s_%s_%d.sst", fam, tag, sz))
						mustOK(t, e)
						l.put(tag, b)
						payload += int64(len(b))
					}
					l.reclaim()
					report := func(phase string) {
						z := ma882TotalFiles(t, l.dir)
						s := repStoreBytes(t, l.s)
						a, e := l.s.AuthorityStatus()
						mustOK(t, e)
						t.Logf("MA882 family=%s block=%d mode=%s phase=%s n=%d input=%d files=%d apparent=%d ext4=%d chunk=%d authority=%d raw=%d compressed=%d packed_live=%d packed_dead=%d", fam, sz, mode, phase, len(l.want), payload, z.files, z.sizes, z.blocks, s.ChunkStoreFileBytes, a.Records, s.PackedRawRecords, s.PackedCompressedRecs, s.PackedLiveBytes, s.PackedDeadBytes)
					}
					report("baseline")
					if mode != "cdc" {
						p := l.migrate(AuthPolicy{AllowRep: true, AllowDelta: false, MinSaving: .01, PriceCurrentStorage: mode == "current-price"})
						t.Logf("MA882 policy family=%s block=%d mode=%s model=%s admitted=%d candidates=%d cdc=%d added=%d", fam, sz, mode, p.StorageCostModel, p.Admitted, p.Objects, p.CDCBytes, p.AddedBytes)
					}
					l.reclaim()
					l.exact("all retained")
					l.verifyOK("all retained")
					report("full")
     l.offline(func(){
      var totalWritten int64
      for pass:=1;pass<=6;pass++ {
       rr,e:=repackStore(l.dir,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,MaxSourcePacks:1,Compress:true,Recompress:true,KeepUnchanged:true,MinBenefit:.01})
       mustOK(t,e)
       if !rr.LiveSetOK || rr.PacksSelected>1 {t.Fatalf("bounded repack selected %d packs, live set %v",rr.PacksSelected,rr.LiveSetOK)}
       totalWritten+=rr.BytesWritten
       z:=ma882TotalFiles(t,l.dir)
       t.Logf("MA882 budget family=%s mode=%s pass=%d selected=%d rewritten=%d kept=%d wrote=%d deleted=%d cumulative_write=%d ext4=%d",fam,mode,pass,rr.PacksSelected,rr.PacksRewritten,rr.PacksKeptUnchanged,rr.BytesWritten,rr.BytesDeleted,totalWritten,z.blocks)
       if rr.PacksRewritten==0 {break}
      }
     })
     l.exact("bounded endpoint")
     l.verifyOK("bounded endpoint")
     report("bounded")
					l.offline(func() {
						rr, e := repackStore(l.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
						mustOK(t, e)
						t.Logf("MA882 recompress family=%s mode=%s selected=%d rewritten=%d kept=%d", fam, mode, rr.PacksSelected, rr.PacksRewritten, rr.PacksKeptUnchanged)
						if _, e = gcCollect(l.dir, true); e != nil {
							t.Fatal(e)
						}
					})
					l.exact("all retained after cold recompress")
					l.verifyOK("after explicit cold recompress")
					report("cold")
					for _, key := range tags[:2] {
						mustOK(t, l.s.DeleteObject("b", key))
						payload -= int64(len(l.want[key]))
						delete(l.want, key)
					}
					keep := 0
					hp, e := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
					mustOK(t, e)
					if hp.HistoricalSelected != 2 {
						t.Fatalf("expected two old roots, planned %d", hp.HistoricalSelected)
					}
					mustOK(t, l.s.ApplyHistoryPrune(&hp))
					if hp.VersionsPruned != 2 {
						t.Fatalf("expected two actual history removals, got %d", hp.VersionsPruned)
					}
					l.reclaim()
					l.offline(func() {
						_, e := repackStore(l.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
						mustOK(t, e)
						if _, e = gcCollect(l.dir, true); e != nil {
							t.Fatal(e)
						}
					})
					l.exact("after cold retained root expiration")
					l.verifyOK("retained after cold reclamation")
					report("latest-cold")
				})
			}
		}
	}
}
