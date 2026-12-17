package main

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestMA4808SignedNativeRestore(t *testing.T) {
	old := restoreMapWindowMA4808
	restoreMapWindowMA4808 = true
	defer func() { restoreMapWindowMA4808 = old }()
	t.Run("paged-and-legacy-conflict-and-delete", TestDF121RestoreDifferential)
	t.Run("existing-snapshot-session-controls", TestDF121RestoreSnapshotReads)
}

func TestMA4808WindowRetention(t *testing.T) {
	var got []string
	calls, maps := 0, 0
	pos := runRestoreMappedMA4808(8, 3, func(i int) (nsBatchEntry, error) {
		maps++
		src := fmt.Sprint(i)
		if i == 2 {
			return nsBatchEntry{Source: src}, errors.New("mapping")
		}
		return nsBatchEntry{Source: src, Dest: "out/" + src}, nil
	}, func(w []nsBatchEntry) (nsBatchReply, error) {
		calls++
		src := []string{}
		for _, entry := range w {
			src = append(src, entry.Source)
		}
		got = append(got, fmt.Sprint(src))
		switch calls {
		case 1:
			return nsBatchReply{Items: []nsBatchOutcome{{Stage: "done"}, {Stage: "skip"}}}, nil
		case 2:
			return nsBatchReply{Items: []nsBatchOutcome{{Stage: "done"}}}, nil
		case 3:
			return nsBatchReply{}, errors.New("lost ordinary reply")
		case 4:
			return nsBatchReply{}, errNSBatchUnsupported
		default:
			t.Fatal("unexpected extra window")
			return nsBatchReply{}, nil
		}
	}, func(item nsBatchEntry, o nsBatchOutcome) { got = append(got, "settle "+item.Source) }, func(item nsBatchEntry, e error) {
		got = append(got, "fail "+item.Source+" "+e.Error())
	})
	want := []string{"[0 1]", "settle 0", "[1]", "settle 1", "fail 2 mapping", "[3 4 5]",
		"fail 3 namespace batch outcome unknown: lost ordinary reply",
		"fail 4 namespace batch outcome unknown: lost ordinary reply",
		"fail 5 namespace batch outcome unknown: lost ordinary reply", "[6 7]"}
	if !reflect.DeepEqual(got, want) || pos != 6 || maps != 8 {
		t.Fatalf("got %v %d %d", got, pos, maps)
	}
	maps = 0
	pos = runRestoreMappedMA4808(1000000, 64, func(i int) (nsBatchEntry, error) {
		maps++
		return nsBatchEntry{Source: "src", Dest: "out"}, nil
	}, func(w []nsBatchEntry) (nsBatchReply, error) {
		if len(w) != 64 {
			t.Fatalf("wrong first width %d", len(w))
		}
		return nsBatchReply{}, errNSBatchUnsupported
	}, func(nsBatchEntry, nsBatchOutcome) { t.Fatal("unexpected settlement") }, func(nsBatchEntry, error) { t.Fatal("unexpected failure") })
	if pos != 0 || maps != 64 {
		t.Fatalf("unbounded first work: %d / %d", pos, maps)
	}
	t.Log("MA4808 actual mapper invoked 64 not one million times on initial clean refusal")
}
