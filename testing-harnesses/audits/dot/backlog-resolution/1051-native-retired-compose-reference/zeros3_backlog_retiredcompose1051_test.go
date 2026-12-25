package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogRetiredCompose1051(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1051_ROOT")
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
			defer stock.Close()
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
			t.Logf("retiredcompose1051 migration family=%d admitted=%d records=%d byform=%v added=%d cdc=%d ns=%d", fi, rep.Admitted, st.Records, st.ByForm, rep.AddedBytes, rep.CDCBytes, time.Since(start))
			targets := 0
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
					name string
					s    *Store
				}{{"ordinary", stock}, {"delta", ret}} {
					dest := "view-" + key
					size := int64(len(expected))
					sha := fmt.Sprintf("%x", sha256.Sum256(expected))
					req := ComposeRequest{Bucket: "b", Key: dest, Sources: []ComposeSource{{Bucket: "b", Key: key}}, Ranges: rng, Size: &size, SHA256: sha, CutAtRanges: true}
					start = time.Now()
					r, e := arm.s.Compose(context.Background(), req)
					if e != nil {
						t.Fatal(e)
					}
					_, actual, e := arm.s.GetObject("b", dest)
					if e != nil || !bytes.Equal(actual, expected) {
						t.Fatalf("view %s exact read %v", arm.name, e)
					}
					_, view, e := arm.s.HeadObject("b", dest)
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
					t.Logf("retiredcompose1051 family=%d source=%s form=%s chunks=%d view_%s bytes=%d reused=%d original_chunk_bytes=%d new_chunk_identity_bytes=%d ns=%d", fi, key, plan.Form, len(rng), arm.name, len(expected), r.Reused, referenced, int64(len(expected))-referenced, time.Since(start))
					v, e := arm.s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatalf("deep %s %+v %v", arm.name, v, e)
					}
				}
				// Current source keys replaced, not actual reclamation, so a prior retained source history may remain.
				if e = ret.DeleteObject("b", key); e != nil {
					t.Fatal(e)
				}
				ret.Close()
				ret = nil
				ret, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				_, got, e := ret.GetObject("b", "view-"+key)
				if e != nil || !bytes.Equal(got, expected) {
					t.Fatalf("reopen view %v", e)
				}
				v, e := ret.Verify(true)
				if e != nil || !v.OK() {
					t.Fatalf("reopen deep %+v %v", v, e)
				}
			}
			t.Logf("retiredcompose1051 family=%d delta_targets=%d", fi, targets)
			// Preserve non-admission as evidence; do not fabricate a successful delta.
		})
	}
}
