package main

import (
	"fmt"
	"testing"
)

func TestMA4040SignedProjectionGrowth(t *testing.T) {
	for _, journal := range []string{"j2", "compact2"} {
		t.Run(journal, func(t *testing.T) {
			if journal == "j2" {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
			} else {
				t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
			}
			t.Setenv("ZEROS3_JOURNAL_COMPACT", "")
			source, dest := newAuthLab(t), newAuthLab(t)
			if journal == "j2" {
				mustOK(t, source.s.ensureFeature(journalBinFeature))
				source.s.writeBinaryJournal = true
			}
			for i := range 96 {
				key := fmt.Sprintf("in/%04d", i)
				v := fmt.Appendf(nil, "base payload %04d", i)
				source.put(key, v)
				dest.put(key, v)
			}
			source.put("out/private-key", []byte("outside scope"))
			ss, sc := fb16TestServer(t, source, "source", true, true)
			_, dc := fb16TestServer(t, dest, "destination", true, true)
			cfg := namespaceReplicateConfig{Source: sc, Dest: dc, SourcePrefix: "in", DestPrefix: "in", Incremental: true, Mirror: true, Workers: 2}
			sourceScope, _ := projectionReplicationScopes(cfg)
			inspect := func() (*projectionCacheEntry, bool, uint64) {
				ss.projections.mu.Lock()
				defer ss.projections.mu.Unlock()
				e := ss.projections.entries[sourceScope]
				if e == nil {
					return nil, false, 0
				}
				return e, e.tree.sparseHashes, e.cursor.seq
			}
			plan := func(want map[string]bool) {
				objects, d, e := namespaceReplicationObjects(cfg)
				mustOK(t, e)
				if !d.active || len(d.plan.edits) != len(want) {
					t.Fatalf("not an exact signed %s plan: active=%v edits=%d want=%d", journal, d.active, len(d.plan.edits), len(want))
				}
				seen := map[string]bool{}
				wantObjects := 0
				for _, rm := range want {
					if !rm {
						wantObjects++
					}
				}
				for _, edit := range d.plan.edits {
					rm, ok := want[edit.key]
					if !ok || seen[edit.key] || rm != edit.remove {
						t.Fatalf("unexpected projected edit %q remove=%v", edit.key, edit.remove)
					}
					seen[edit.key] = true
				}
				if len(objects) != wantObjects {
					t.Fatalf("object plan %d expected %d", len(objects), wantObjects)
				}
				for _, obj := range objects {
					if len(obj.Key) < 3 || obj.Key[:3] != "in/" {
						t.Fatalf("unexpected out-of-scope object %q", obj.Key)
					}
					rm, ok := want[obj.Key[3:]]
					if !ok || rm {
						t.Fatalf("unexpected projected object %q", obj.Key)
					}
				}
			}
			plan(nil)
			orig, sparse, first := inspect()
			if orig == nil || !sparse {
				t.Fatal("narrow signed scope should start sparse")
			}
			source.put("in/0042", []byte("an updated value"))
			mustOK(t, source.s.DeleteObject("b", "in/0070"))
			source.put("out/unrelated", []byte("second outside edit"))
			changes := map[string]bool{"0042": false, "0070": true}
			plan(changes)
			entry, small, middle := inspect()
			if entry != orig || !small || middle <= first {
				t.Fatal("warm typed suffix did not update the same sparse signed scope")
			}
			for i := 96; i < 160; i++ {
				k := fmt.Sprintf("%04d", i)
				source.put("in/"+k, fmt.Appendf(nil, "new payload %d", i))
				changes[k] = false
			}
			plan(changes)
			grown, small, end := inspect()
			if grown != orig || small || end <= middle {
				t.Fatal("warm typed suffix did not promote the same signed scope")
			}
			t.Logf("MA4040 exact: signed %s overwrite/delete/growth, cursor %d to %d to %d", journal, first, middle, end)
		})
	}
}
