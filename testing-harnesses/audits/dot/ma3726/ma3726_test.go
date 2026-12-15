package main

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"
)

func ma3726OldFromSnapshot(t *testing.T, s *Store, bucket, prefix string, keep *int, until time.Time) HistoryPruneResult {
	t.Helper()
	var cutoff *time.Time
	if !until.IsZero() {
		cutoff = &until
	}
	snap, e := s.historyRows(bucket, prefix, "")
	mustOK(t, e)
	res := HistoryPruneResult{Bucket: bucket, Prefix: prefix, KeepLast: keep, Versions: []historyPruneVersion{}}
	for _, k := range slices.Sorted(maps.Keys(snap)) {
		rows := snap[k]
		res.KeysMatched++
		res.HistoricalExamined += len(rows)
		for _, v := range selectPruneVersions(rows, keep, cutoff) {
			res.Versions = append(res.Versions, historyPruneVersion{Bucket: bucket, Key: k, VersionID: v.versionID, Size: v.size, ArchivedAt: v.archivedAt.UTC(), Reason: v.reason, seq: v.seq, manSHA: v.manifestSHA256})
			res.SelectedLogicalBytes += v.size
		}
	}
	res.HistoricalSelected = len(res.Versions)
	res.HistoricalRetained = res.HistoricalExamined - res.HistoricalSelected
	return res
}
func TestMA3726ColdAndOverlay(t *testing.T) {
	for _, cap := range []string{"", "0"} {
		t.Run("namespace-cache="+cap, func(t *testing.T) {
			t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB", cap)
			ma3726Exercise(t)
		})
	}
}
func ma3726Exercise(t *testing.T) {
	useProductionLayout(t)
	d := t.TempDir()
	s, e := OpenStore(d)
	mustOK(t, e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	const keys = 384
	for i := 0; i < keys; i++ {
		prefix := "archive/"
		if i%9 == 0 {
			prefix = "unrelated/"
		}
		name := fmt.Sprintf("%s%04d", prefix, i)
		for j := 0; j < 12; j++ {
			_, e = s.PutObject("b", name, []byte(fmt.Sprintf("body:%d:%d", i, j)), "text/plain", nil)
			mustOK(t, e)
		}
	}
	s.ns.wg.Wait()
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	mustOK(t, s.Close())
	s = nil
	s, e = OpenStore(d)
	mustOK(t, e)
	for i := 1; i < 70; i++ {
		if i%9 == 0 {
			continue
		}
		_, e = s.PutObject("b", fmt.Sprintf("archive/%04d", i), []byte("fresh-overlay"), "text/plain", nil)
		mustOK(t, e)
	}
	lo := nsKey("b", "archive/")
	s.mu.Lock()
	v, release, e := s.nsHistoryView(lo)
	s.mu.Unlock()
	mustOK(t, e)
	disk, overlay := 0, 0
	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		if v.from < 0 {
			disk++
		} else {
			overlay++
		}
	}
	mustOK(t, v.err)
	release()
	if disk < 200 || overlay < 10 {
		t.Fatalf("projection fixture disk=%d overlay=%d", disk, overlay)
	}
	before := journalBytes(t, d)
	keepLow, keepHigh := 1, 10
	if t.Name() == "TestMA3726ColdAndOverlay/namespace-cache=0" {
		g := v.base.t.g
		pageBefore := g.reads.Load()
		all, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keepLow})
		mustOK(t, e)
		if all.HistoricalSelected <= 2048 {
			t.Fatal("no substantial segmented population")
		}
		want := uint64(len(v.base.t.dir.Len))
		if got := g.reads.Load() - pageBefore; got != want || got < 2 {
			t.Fatalf("one-pass invariant checked=%d pages=%d", got, want)
		}
		t.Logf("MA3726 one-pass checked=%d selected=%d", want, all.HistoricalSelected)
	}
	for _, prefix := range []string{"", "archive/", "unrelated/", "absent/"} {
		for _, keep := range []*int{nil, &keepLow, &keepHigh} {
			at := time.Time{}
			opt := historyPruneOptions{Bucket: "b", Prefix: prefix, KeepLast: keep}
			if keep == nil {
				opt.Now = time.Now().UTC().Add(2 * time.Hour)
				opt.OlderThan = time.Hour
				at = opt.Now.Add(-opt.OlderThan)
			}
			got, e := s.PlanHistoryPrune(opt)
			mustOK(t, e)
			expected := ma3726OldFromSnapshot(t, s, "b", prefix, keep, at)
			if !at.IsZero() {
				expected.OlderThan = opt.OlderThan.String()
				expected.Cutoff = at.Format(time.RFC3339Nano)
			}
			if !reflect.DeepEqual(got, expected) {
				t.Fatalf("actual checkpoint+overlay plan differs prefix=%s keep=%v", prefix, keep)
			}
		}
	}
	if !bytes.Equal(before, journalBytes(t, d)) {
		t.Fatal("read-only prune planning mutated the journal")
	}
	t.Logf("MA3726 exact: %d persisted and %d overlaid archive keys, scope/order/counts and unchanged journal", disk, overlay)
}
