package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogSnapBase437(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	pairs := []struct{ name, a, b string }{
		{"Go", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"ELF", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"},
		{"DLL", "clr112-corpus/newtonsoft.json-13.0.3.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll"},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(root, p.a))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, p.b))
			if e != nil {
				t.Fatal(e)
			}
			baseID, targetID := sha256.Sum256(a), sha256.Sum256(b)
			t.Logf("family=%s base=%x target=%x bytes=%d/%d", p.name, baseID, targetID, len(a), len(b))
			for _, arm := range []string{"no-snapshot", "snapshot", "snapshot-optimized"} {
				t.Run(arm, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					s.writeBinaryManifests = true
					if e = s.ensureFeature(agFeature); e != nil {
						t.Fatal(e)
					}
					put := func(key string, raw []byte) {
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					place := func() {
						if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
							t.Fatal(e)
						}
					}
					snap := ""
					put("lineage", a)
					if arm != "no-snapshot" {
						ent, e := s.captureSnapshotEntries("b", "")
						if e != nil || len(ent) != 1 {
							t.Fatal(e, len(ent))
						}
						d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "", Entries: ent}
						if e = s.publishSnapshot(d); e != nil {
							t.Fatal(e)
						}
						snap = d.SnapshotID
					}
					put("lineage", b)
					zero := 0
					q, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "lineage", KeepLast: &zero})
					if e != nil {
						t.Fatal(e)
					}
					if len(q.Versions) == 0 {
						t.Fatal("missing archived base")
					}
					if e = s.ApplyHistoryPrune(&q); e != nil {
						t.Fatal(e)
					}
					hist, cur, e := s.ListVersions("b", "lineage")
					if e != nil || cur == nil || len(hist) != 0 {
						t.Fatal("base not pruned from ordinary history", e, len(hist))
					}
					place()
					read := func() {
						o437Check(t, s, "lineage", b)
						if snap != "" {
							v, e := s.SnapshotOpenFile(snap, "lineage")
							if e != nil {
								t.Fatal(e)
							}
							raw := make([]byte, len(a))
							n, e := v.ReadAt(raw, 0)
							if e != nil || n != len(a) || !bytes.Equal(raw, a) {
								t.Fatal("snapshot bytes", n, e)
							}
						}
						o437Deep(t, s)
					}
					read()
					beforeL, beforeP := o437Bytes(t, dir)
					if arm != "snapshot" {
						at := time.Now()
						r, e := s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true})
						if e != nil || r.Failed != 0 {
							t.Fatal(e, r.Failed)
						}
						t.Logf("plan arm=%s live=%d nodes=%d current=%d planned=%d deltas=%d changes=%+v wall=%s", arm, r.Live, r.Nodes, r.Current.Bytes, r.Planned.Bytes, r.Planned.Deltas, r.Changes, time.Since(at))
						place()
					}
					read()
					rec, e := s.authLoad(targetID)
					if e != nil {
						t.Fatal(e)
					}
					usesBase := false
					if rec != nil {
						for _, r := range rec.Bases {
							usesBase = usesBase || r.SHA == baseID
						}
					}
					afterL, afterP := o437Bytes(t, dir)
					t.Logf("retained arm=%s base_dependency=%t before_logical=%d before_allocated=%d after_logical=%d after_allocated=%d", arm, usesBase, beforeL, beforeP, afterL, afterP)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					read()
					if snap != "" {
						if e = s.deleteSnapshot(snap); e != nil {
							t.Fatal(e)
						}
						snap = ""
						place()
						read()
						l, p := o437Bytes(t, dir)
						t.Logf("released arm=%s logical=%d allocated=%d", arm, l, p)
						r, e := s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true})
						if e != nil || r.Failed != 0 {
							t.Fatal(e, r.Failed)
						}
						place()
						read()
						l, p = o437Bytes(t, dir)
						t.Logf("released_replan arm=%s current=%d planned=%d logical=%d allocated=%d", arm, r.Current.Bytes, r.Planned.Bytes, l, p)
					}
				})
			}
		})
	}
}
