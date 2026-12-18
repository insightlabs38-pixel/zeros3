package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestConsolidationStreamPruneErrorAfterCommit(t *testing.T) {
	dir, s := pruneFixture(t, []string{"a"}, 5)
	plan := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", Key: "a", KeepLast: pruneKeep(2)})
	if len(plan.Versions) < 3 {
		t.Fatal("needs three distinct removals")
	}
	initial := pruneHistoryIDs(t, s, "b", "a")
	if initial[0] != plan.Versions[0].VersionID {
		t.Fatal("original sequence mismatch")
	}
	plan.Versions[1].VersionID = "bad\xff"
	_, expected := parsePruneHistoryPayload([]byte("{\"entries\":[{\"bucket\":\"b\",\"key\":\"a\",\"version_ids\":[\"bad\ufffd\"]}]}"))
	start := s.journal.nextSeq
	err := s.applyHistoryPrune(&plan, 1)
	if expected == nil || fmt.Sprint(err) != fmt.Sprint(expected) || plan.Applied || plan.JournalFrames != 1 || plan.VersionsPruned != 1 || s.journal.nextSeq != start+1 {
		t.Fatalf("error/frame differs: %v / %v, seq %d vs %d, plan %+v", err, expected, s.journal.nextSeq, start, plan)
	}
	if !slices.Equal(pruneHistoryIDs(t, s, "b", "a"), initial[1:]) {
		t.Fatal("wrong live prefix after error")
	}
	s.Close()
	got, e := OpenStore(dir)
	mustOK(t, e)
	defer got.Close()
	if !slices.Equal(pruneHistoryIDs(t, got, "b", "a"), initial[1:]) {
		t.Fatal("wrong replay prefix after error")
	}
	t.Log("MA3343 exact malformed second frame writes only first; live and replay match")
}
