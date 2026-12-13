package main

import (
	"crypto/sha256"
	"slices"
	"testing"
)

// DF91: grouped authority records are the native publication default.

// TestDF91GroupedDefault: with ZEROS3_RECORD_GROUPS unset, publication groups records and durably records
// "recgroup" in FORMAT.json before the first frame is written; the store reopens, reads exactly, answers
// misses and verifies. A store holding only legacy record files keeps them and its format floor through
// maintenance (no migration without a publication); its first new publication raises the feature, after
// which repack regroups the files. Older builds refusing such a store: TestB9OldBinaryRefuses.
func TestDF91GroupedDefault(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // premise: puts stay CDC-authoritative, so only the migrations below publish records
	for _, c := range []struct {
		env              string
		wanted, explicit bool
	}{{"", true, false}, {"0", false, false}, {"1", true, true}} {
		if w, e := agEnvWanted(c.env); w != c.wanted || e != c.explicit {
			t.Fatalf("ZEROS3_RECORD_GROUPS=%q: wanted %v explicit %v", c.env, w, e)
		}
	}
	df91Default := func(t *testing.T) {
		w, e, tb := agWanted, agExplicit, agTargetBytes
		agWanted, agExplicit = agEnvWanted("")
		agTargetBytes = 4 << 10 // several groups, some sealed
		t.Cleanup(func() { agWanted, agExplicit, agTargetBytes = w, e, tb })
	}

	t.Run("new-store", func(t *testing.T) {
		df91Default(t)
		l := newAuthLab(t)
		b9SmallHistory(l, 91, 10, 3)
		l.reclaim()
		if slices.Contains(readFeatures(t, l.dir), agFeature) && len(b9Groups(t, l.dir)) == 0 {
			t.Fatal("recgroup raised before any grouped record")
		}
		frames := 0
		testHook = func(p string) {
			if p == hookAGFrameWritten {
				frames++
				if !slices.Contains(readFeatures(t, l.dir), agFeature) {
					t.Errorf("a group frame was written before FORMAT.json recorded %q", agFeature)
				}
			}
		}
		l.migrate(AuthPolicy{MinSaving: 0.01, MaxDepth: 2})
		testHook = nil
		files, err := l.s.authFiles()
		mustOK(t, err)
		if frames == 0 || len(files) < 6 || b9LegacyFiles(t, l.s) != 0 || len(b9Groups(t, l.dir)) == 0 {
			t.Fatalf("default publication: %d frames, %d records, %d record files, %d groups", frames, len(files), b9LegacyFiles(t, l.s), len(b9Groups(t, l.dir)))
		}
		l.close()
		if !slices.Contains(readFeatures(t, l.dir), agFeature) {
			t.Fatal("recgroup missing from the durable format")
		}
		l.open()
		l.exact("reopened")
		for _, sha := range files {
			if !authInLog(t, l.s, sha) {
				t.Fatalf("record %x is not grouped", sha[:4])
			}
		}
		if r, err := l.s.authLoad(sha256.Sum256([]byte("df91 absent content"))); r != nil || err != nil {
			t.Fatalf("negative lookup: %+v %v", r, err)
		}
		l.verifyOK("reopened")
		l.reclaim() // gc retires superseded records by tombs; compaction rewrites groups below the live fraction
		l.close()
		l.open()
		l.exact("reclaimed")
		l.verifyOK("reclaimed")
	})

	t.Run("legacy-store", func(t *testing.T) {
		authLegacyLayout(t) // records published by a build that predates the default
		l := newAuthLab(t)
		b9SmallHistory(l, 92, 10, 3)
		l.reclaim()
		l.migrate(AuthPolicy{MinSaving: 0.01, MaxDepth: 2})
		legacy := b9LegacyFiles(t, l.s)
		if legacy < 6 || len(b9Groups(t, l.dir)) != 0 {
			t.Fatalf("legacy fixture: %d record files, %d groups", legacy, len(b9Groups(t, l.dir)))
		}
		l.close()
		_, before := readFormatVersion(t, l.dir)
		df91Default(t)
		l.open()
		l.exact("legacy read by the grouping default")
		l.reclaim() // gc, repack (regroups only on a grouped store) and compaction
		l.close()
		f, after := readFormatVersion(t, l.dir)
		if slices.Contains(f.Features, agFeature) || after != before {
			t.Fatalf("maintenance changed the format of a legacy store: %v level %d -> %d", f.Features, before, after)
		}
		l.open()
		if b9LegacyFiles(t, l.s) != legacy || len(b9Groups(t, l.dir)) != 0 {
			t.Fatalf("maintenance migrated a legacy store: %d record files, %d groups", b9LegacyFiles(t, l.s), len(b9Groups(t, l.dir)))
		}
		l.verifyOK("legacy kept")
		// the first new publication is grouped and raises the feature; the files keep reading beside it
		b9SmallHistory(l, 93, 10, 2)
		l.reclaim()
		l.migrate(AuthPolicy{MinSaving: 0.01, MaxDepth: 2})
		if !slices.Contains(l.s.formatSnapshot().Features, agFeature) || len(b9Groups(t, l.dir)) == 0 || b9LegacyFiles(t, l.s) == 0 {
			t.Fatalf("mixed store: %d record files, %d groups, features %v", b9LegacyFiles(t, l.s), len(b9Groups(t, l.dir)), l.s.formatSnapshot().Features)
		}
		l.exact("mixed")
		l.verifyOK("mixed")
		l.reclaim() // the store is grouped now: repack regroups the remaining files
		if n := b9LegacyFiles(t, l.s); n != 0 {
			t.Fatalf("%d record files after repack of a grouped store", n)
		}
		l.close()
		l.open()
		l.exact("regrouped")
		l.verifyOK("regrouped")
	})
}
