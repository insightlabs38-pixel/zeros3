package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogRetiredRecode1056(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1056_ROOT")
	corp := [][]string{{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"}, {"elf116-corpus/zstd-1.5.5.elf", "elf116-corpus/zstd-1.5.6.elf", "elf116-corpus/zstd-1.5.7.elf"}, {"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}}
	for fi, files := range corp {
		t.Run(fmt.Sprint(fi), func(t *testing.T) {
			ds := make(map[string][]byte)
			keys := make(map[string]string)
			for i, p := range files {
				b, e := os.ReadFile(filepath.Join(w, p))
				if e != nil {
					t.Fatal(e)
				}
				id := fmt.Sprintf("%x", sha256.Sum256(b))
				ds[id] = b
				keys[id] = fmt.Sprint(i)
				t.Logf("source %s sha=%s bytes=%d", p, id, len(b))
			}
			put := func(dir string) *Store {
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				for i := range files {
					key := fmt.Sprint(i)
					for id, k := range keys {
						if k == key {
							if _, e = s.PutObject("b", k, ds[id], "", nil); e != nil {
								t.Fatal(e)
							}
						}
					}
				}
				return s
			}
			dir := t.TempDir()
			ret := put(dir)
			defer func() {
				if ret != nil {
					ret.Close()
				}
			}()
			ctrlDir := t.TempDir()
			stock := put(ctrlDir)
			defer func() {
				if stock != nil {
					stock.Close()
				}
			}()
			type footprint struct{ total, payload int64 }
			measure := func(dir string) footprint {
				var f footprint
				err := filepath.WalkDir(dir, func(path string, ent fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if ent.Type().IsRegular() {
						st, e := ent.Info()
						if e != nil {
							return e
						}
						f.total += st.Size()
						if rel, e := filepath.Rel(dir, path); e == nil && len(rel) > 7 && rel[:7] == "chunks/" {
							f.payload += st.Size()
						}
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				return f
			}
			settle := func(sp **Store, dir string) footprint {
				(*sp).Close()
				*sp = nil
				if _, e := gcCollect(dir, true); e != nil {
					t.Fatal(e)
				}
				if _, e := repackStore(dir, repackOptions{Tier: "all", TargetBytes: 16 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
					t.Fatal(e)
				}
				if _, e := gcCollect(dir, true); e != nil {
					t.Fatal(e)
				}
				newStore, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				*sp = newStore
				v, e := newStore.Verify(true)
				if e != nil || !v.OK() {
					t.Fatalf("settled deep %+v %v", v, e)
				}
				return measure(dir)
			}

			p := AuthPolicy{Order: "oldest", AllowDelta: true, AllowRep: false, Strategy: "forced", NoZN7: true, MaxBases: 1, Candidates: 4, MaxDepth: 2, MinSaving: .05, Apply: true, Workers: 1}
			start := time.Now()
			rep, e := ret.AuthorityMigrate(p)
			if e != nil {
				t.Fatal(e)
			}
			st, e := ret.AuthorityStatus()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("retiredrecode1056 migration family=%d admitted=%d records=%d byform=%v added=%d cdc=%d ns=%d", fi, rep.Admitted, st.Records, st.ByForm, rep.AddedBytes, rep.CDCBytes, time.Since(start))
			priorStock := settle(&stock, ctrlDir)
			priorRet := settle(&ret, dir)
			st, e = ret.AuthorityStatus()
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("settled baseline ordinary=%+v delta=%+v records=%d byform=%v", priorStock, priorRet, st.Records, st.ByForm)
			targets := 0
			views := map[string][]byte{}
			for _, plan := range rep.Plans {
				t.Logf("plan sha=%s form=%s bases=%v added=%d cdc=%d reason=%s", plan.SHA, plan.Form, plan.Bases, plan.AddedBytes, plan.CDCBytes, plan.Reason)
				if plan.Form != "delta" {
					continue
				}
				want, ok := ds[plan.SHA]
				if !ok {
					t.Fatal("unexpected target")
				}
				key := keys[plan.SHA]
				targets++
				// Exact recorded chunk boundaries from the conventional source, before retirement.
				_, man, e := stock.HeadObject("b", key)
				if e != nil {
					t.Fatal(e)
				}
				if len(man.Chunks) < 4 {
					t.Fatal("need multiple recorded ranges")
				}
				var rng []ComposeRange
				var expected []byte
				offset := int64(0)
				source := 0
				for j, c := range man.Chunks {
					n := c.Length
					if j%3 == 1 {
						length := n
						rng = append(rng, ComposeRange{Source: &source, Offset: offset, Length: &length})
						expected = append(expected, want[offset:offset+n]...)
					}
					offset += n
				}
				if len(expected) == 0 || offset != int64(len(want)) {
					t.Fatal("range geometry")
				}
				for _, arm := range []struct {
					name  string
					sp    **Store
					dir   string
					prior *footprint
				}{{"ordinary", &stock, ctrlDir, &priorStock}, {"delta", &ret, dir, &priorRet}} {
					dest := "view-" + key
					size := int64(len(expected))
					sha := fmt.Sprintf("%x", sha256.Sum256(expected))
					req := ComposeRequest{Bucket: "b", Key: dest, Sources: []ComposeSource{{Bucket: "b", Key: key}}, Ranges: rng, Size: &size, SHA256: sha, CutAtRanges: true}
					start = time.Now()
					r, e := (*arm.sp).Compose(context.Background(), req)
					if e != nil {
						t.Fatal(e)
					}
					_, actual, e := (*arm.sp).GetObject("b", dest)
					if e != nil || !bytes.Equal(actual, expected) {
						t.Fatalf("view %s exact read %v", arm.name, e)
					}
					_, view, e := (*arm.sp).HeadObject("b", dest)
					if e != nil {
						t.Fatal(e)
					}
					var referenced int64
					orig := map[string]bool{}
					for _, c := range man.Chunks {
						orig[c.SHA256] = true
					}
					for _, c := range view.Chunks {
						if orig[c.SHA256] {
							referenced += c.Length
						}
					}
					t.Logf("retiredrecode1056 family=%d source=%s form=%s chunks=%d view_%s bytes=%d reused=%d original_chunk_bytes=%d new_chunk_identity_bytes=%d ns=%d", fi, key, plan.Form, len(rng), arm.name, len(expected), r.Reused, referenced, int64(len(expected))-referenced, time.Since(start))
					v, e := (*arm.sp).Verify(true)
					if e != nil || !v.OK() {
						t.Fatalf("deep %s %+v %v", arm.name, v, e)
					}
					before := *arm.prior
					after := settle(arm.sp, arm.dir)
					*arm.prior = after
					_, reopened, e := (*arm.sp).GetObject("b", dest)
					if e != nil || !bytes.Equal(reopened, expected) {
						t.Fatalf("settled view %s %v", arm.name, e)
					}
					t.Logf("settled physical family=%d key=%s mode=%s before_total=%d after_total=%d added_total=%d before_chunkfiles=%d after_chunkfiles=%d added_chunkfiles=%d", fi, key, arm.name, before.total, after.total, after.total-before.total, before.payload, after.payload, after.payload-before.payload)

				}

				views["view-"+key] = append([]byte(nil), expected...)
			}
			// Try existing normal native authority migration AFTER the exact views, with the same configured
			// depth/savings/native proof controls. No new body kind or changed admission.
			hashes := map[string]string{}
			for key, v := range views {
				hashes[fmt.Sprintf("%x", sha256.Sum256(v))] = key
			}
			before := priorRet
			start = time.Now()
			post, e := ret.AuthorityMigrate(p)
			if e != nil {
				t.Fatal(e)
			}
			found := 0
			admitted := 0
			for _, plan := range post.Plans {
				if name, ok := hashes[plan.SHA]; ok {
					found++
					if plan.Form == "delta" {
						admitted++
					}
					t.Logf("retiredrecode1056 view family=%d key=%s form=%s bases=%v depth=%d cdc=%d added=%d reason=%s", fi, name, plan.Form, plan.Bases, plan.Depth, plan.CDCBytes, plan.AddedBytes, plan.Reason)
				}
			}
			after := settle(&ret, dir)
			for key, v := range views {
				_, got, e := ret.GetObject("b", key)
				if e != nil || !bytes.Equal(got, v) {
					t.Fatalf("recode view %s %v", key, e)
				}
			}
			// Range/whole are reads of the unchanged object identity, not standalone unauthenticated slices.
			t.Logf("retiredrecode1056 family=%d views=%d plans=%d admitted_views=%d total_admitted=%d prior_total=%d after_total=%d reduction=%d ns=%d", fi, len(views), found, admitted, post.Admitted, before.total, after.total, before.total-after.total, time.Since(start))
			// Delete only our local current source keys; historical roots are untouched.
			for _, arm := range []struct {
				sp  **Store
				dir string
			}{{&stock, ctrlDir}, {&ret, dir}} {
				for name := range views {
					key := name[len("view-"):]
					if e := (*arm.sp).DeleteObject("b", key); e != nil {
						t.Fatal(e)
					}
				}
				_ = settle(arm.sp, arm.dir)
				for name, expected := range views {
					_, got, e := (*arm.sp).GetObject("b", name)
					if e != nil || !bytes.Equal(got, expected) {
						t.Fatalf("after delete %s %v", name, e)
					}
				}
			}
			t.Logf("retiredrecode1056 family=%d delta_targets=%d", fi, targets)
			// Preserve non-admission as evidence; do not fabricate a successful delta.
		})
	}
}
