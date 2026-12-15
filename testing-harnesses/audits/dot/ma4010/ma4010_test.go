package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestMA4010ProjectionReplayGenerations(t *testing.T) {
	for _, c := range []struct {
		name, journal, compact string
		puts                   [3]int
		deletes                [2]int
	}{
		{"json", "", "off", [3]int{384, 0, 0}, [2]int{16, 0}},
		{"compact1", "", "put", [3]int{0, 384, 0}, [2]int{16, 0}},
		{"compact2", "", "", [3]int{0, 0, 384}, [2]int{0, 16}},
		{"grouped", "j2", "", [3]int{0, 384, 0}, [2]int{16, 0}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", c.journal)
			t.Setenv("ZEROS3_JOURNAL_COMPACT", c.compact)
			l := newAuthLab(t)
			if c.journal == "j2" {
				mustOK(t, l.s.ensureFeature(journalBinFeature))
				l.s.writeBinaryJournal = true
			}
			from := l.s.projectionCursor()
			all, selected := map[string]bool{}, map[string]bool{}
			for i := range 384 {
				prefix := "eligible/"
				if i%2 != 0 {
					prefix = "other/"
				}
				key := fmt.Sprintf("%s%03d", prefix, (i/2)%64)
				_, e := l.s.PutObject("b", key, fmt.Appendf(nil, "valid fixture revision %d", i), "application/octet-stream", nil)
				mustOK(t, e)
				all[key] = true
				if i%2 == 0 {
					selected[key] = true
				}
			}
			for i := range 16 {
				mustOK(t, l.s.DeleteObject("b", fmt.Sprintf("eligible/%03d", i)))
			}
			to := l.s.projectionCursor()
			for _, reopen := range []bool{false, true} {
				if reopen {
					l.close()
					l.open()
				}
				var puts [3]int
				var deletes [2]int
				end, seq, n, appErr, e := replayJournalRange(l.s.journal.log, from.offset, to.offset, from.seq, false, func(rec journalRecord) error {
					switch rec.recType {
					case recordTypePutObjectRoot, recordTypePutObjectRootV2:
						if bytes.HasPrefix(rec.payload, []byte(journalBinPut2)) {
							puts[2]++
						} else if journalIsBinPut(rec.payload) {
							puts[1]++
						} else {
							puts[0]++
						}
					case recordTypeDeleteObjectRoot, recordTypeDeleteObjectRootV2:
						if bytes.HasPrefix(rec.payload, []byte(journalBinDelete)) {
							deletes[1]++
						} else {
							deletes[0]++
						}
					}
					return nil
				})
				mustOK(t, e)
				mustOK(t, appErr)
				if end != to.offset || seq != to.seq || n != 400 || puts != c.puts || deletes != c.deletes {
					t.Fatalf("wrong persisted shapes: %d:%d (%d), puts %v deletes %v", end, seq, n, puts, deletes)
				}
				for _, q := range []struct {
					prefix string
					want   []string
				}{
					{"", slices.Sorted(maps.Keys(all))},
					{"eligible/", slices.Sorted(maps.Keys(selected))},
					{"absent/", nil},
				} {
					got, e := projectionChangedKeys(l.s.journal.log, projectionScope{bucket: "b", prefix: q.prefix}, from, to)
					mustOK(t, e)
					if !slices.Equal(got, q.want) || (got == nil) != (q.want == nil) {
						t.Fatalf("scope %q differs", q.prefix)
					}
				}
				stale := to
				stale.seq += 1
				if _, e := projectionChangedKeys(l.s.journal.log, projectionScope{bucket: "b"}, from, stale); !errors.Is(e, errProjectionStale) {
					t.Fatalf("stale boundary: %v", e)
				}
			}
			t.Logf("MA4010 exact: %s PUT %v DELETE %v in process and reopened", c.name, c.puts, c.deletes)
		})
	}
}
