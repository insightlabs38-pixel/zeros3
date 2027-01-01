package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func disk5041(p string) (int64, error) {
	var n int64
	e := filepath.WalkDir(p, func(s string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if st, ok := i.Sys().(*syscall.Stat_t); ok {
			n += st.Blocks * 512
		}
		return nil
	})
	return n, e
}
func TestGenerationLifecycleRepack5041(t *testing.T) {
	ctx := context.Background()
	arms := []string{"default", "delta", "full"}
	if os.Getenv("ZS_DELTA5041_ONLY") == "1" {
		arms = []string{"delta"}
	}
	for _, arm := range arms {
		t.Run(arm, func(t *testing.T) {
			root := os.Getenv("ZS_SYNC5032")
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			type head struct {
				kind, id string
				gen      uint64
				commit   [32]byte
			}
			var heads []head
			for _, p := range []struct {
				project string
				vs      []string
			}{{"pip", []string{"26.2.1", "26.2.2"}}, {"setuptools", []string{"80.9.0", "80.10.1"}}} {
				h, e := s.FileTreeCreate()
				must(e)
				for _, v := range p.vs {
					w, e := s.FileTreeOpen(h.Tree, h.Gen)
					must(e)
					_, e = w.SyncDir(filepath.Join(root, "trees", p.project, v), "", FileTreeSyncOptions{Checksum: true})
					must(e)
					h, e = w.Commit()
					must(e)
					must(w.Close())
				}
				heads = append(heads, head{"tree", h.Tree, h.Gen, h.commit})
			}
			r, e := s.RecordsCreate("lifecycle actual records")
			must(e)
			for _, label := range []string{"base", "settled", "epoch9", "epoch10", "epoch11"} {
				f, e := os.Open(filepath.Join(os.Getenv("ZS_SQLITE5003"), label+".jsonl.gz"))
				must(e)
				gz, e := gzip.NewReader(f)
				must(e)
				sc := bufio.NewScanner(gz)
				batch := RecordBatch{Expect: r.Gen, Note: label}
				for sc.Scan() {
					var x struct {
						Key   string
						Value *string
					}
					must(json.Unmarshal(sc.Bytes(), &x))
					op := RecordOp{Key: x.Key, Op: "delete"}
					if x.Value != nil {
						op.Op = "put"
						op.Value = []byte(*x.Value)
					}
					batch.Ops = append(batch.Ops, op)
				}
				must(sc.Err())
				must(gz.Close())
				must(f.Close())
				a, e := s.RecordsCommit(r.ID, &batch)
				must(e)
				r = a.Root
			}
			heads = append(heads, head{"records", r.ID, r.Gen, r.commit})
			verify := func() {
				t.Helper()
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatalf("verify %+v", v)
				}
				for _, h := range heads {
					var gen uint64
					var sum [32]byte
					if h.kind == "tree" {
						r, e := s.FileTreeRootAt(h.id, 0)
						must(e)
						gen, sum = r.Gen, r.commit
					} else {
						r, e := s.RecordsRootAt(h.id, 0)
						must(e)
						gen, sum = r.Gen, r.commit
					}
					if gen != h.gen || sum != h.commit {
						t.Fatal("head changed")
					}
				}
			}
			verify()
			s.sealSegments()
			pre, e := s.reachabilityScan(false, nil)
			must(e)
			if !pre.OK() {
				t.Fatal(pre.Issues)
			}
			old := map[[2]string]int64{}
			var baselineLive int
			for _, p := range s.packUsagesLive(pre.liveSet()) {
				old[[2]string{p.Tier, p.ID}] = p.DeadBytes
				baselineLive += p.LiveRecords
			}
			if baselineLive == 0 {
				t.Fatal("native binary premark contains no live pack records")
			}
			before, e := disk5041(dir)
			must(e)
			b, e := json.Marshal(GenRules{Format: genRulesFormat, Version: genRulesVersion, Rules: []GenRule{{ID: "history", Days: 1}}})
			must(e)
			g, e := parseGenRules(b)
			must(e)
			must(s.SetGenRules(g))
			run, e := s.RunGenLifecycle(ctx, nil, time.Now().Add(72*time.Hour), 0)
			must(e)
			if len(run.Removed) == 0 {
				t.Fatal("no expired history")
			}
			after, e := s.reachabilityScan(false, nil)
			must(e)
			if !after.OK() {
				t.Fatal(after.Issues)
			}
			delta := map[[2]string]int64{}
			var newly int64
			for _, p := range s.packUsagesLive(after.liveSet()) {
				k := [2]string{p.Tier, p.ID}
				if n, ok := old[k]; ok && p.DeadBytes > n {
					delta[k] = p.DeadBytes - n
					newly += p.DeadBytes - n
				}
			}
			gc, e := s.gcOffline(true)
			must(e)
			if !gc.LiveSetOK {
				t.Fatal("gc live set")
			}
			postGC, e := disk5041(dir)
			must(e)
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			threshold := 50
			if arm == "full" {
				threshold = 100
			}
			if arm == "delta" {
				lifecycleDelta5041 = delta
			}
			res, e := s.repack(&rr, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: threshold, sealProof: true})
			lifecycleDelta5041 = nil
			must(e)
			verify()
			for _, h := range heads {
				var gens []uint64
				if h.kind == "tree" {
					gens, e = s.FileTreeGenerations(h.id)
				} else {
					gens, e = s.RecordsGenerations(h.id)
				}
				must(e)
				if len(gens) != 1 || gens[0] != h.gen {
					t.Fatal("retained histories", gens, h.gen)
				}
			}
			final, e := disk5041(dir)
			must(e)
			t.Logf("arm=%s removed=%d newly_dead_packs=%d newly_dead_bytes=%d before_disk=%d post_gc_disk=%d final_disk=%d selected=%d carry_read=%d written=%d reclaimed=%d exact=true", arm, len(run.Removed), len(delta), newly, before, postGC, final, res.PacksSelected, res.BytesRead, res.BytesWritten, res.BytesReclaimed)
		})
	}
}
