package main

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestConsolidationOrderedPrunePublishedPlans(t *testing.T) {
	keys := make([]string, 128)
	for i := range keys {
		keys[i] = fmt.Sprintf("protected/%05d", i)
	}
	dir, s := pruneFixture(t, keys, 5)
	// A mixed keep window must validate shallow protected rows
	// and decode deeper rows that actually contribute retirements.
	for i := 0; i < len(keys); i += 4 {
		mustPutObject(t, s, "b", keys[i], []byte("deeper/6"), "text/plain", nil)
		mustPutObject(t, s, "b", keys[i], []byte("deeper/7"), "text/plain", nil)
	}
	var before []HistoryPruneResult
	options := []historyPruneOptions{
		{Bucket: "b", Prefix: "protected/", KeepLast: pruneKeep(9)},
		{Bucket: "b", Prefix: "protected/", KeepLast: pruneKeep(3)},
		{Bucket: "b", Prefix: "protected/", KeepLast: pruneKeep(0), OlderThan: time.Hour, Now: time.Now().Add(2 * time.Hour)},
		{Bucket: "b", Key: keys[0], KeepLast: pruneKeep(9)},
		{Bucket: "b", Prefix: "protected/", KeepLast: pruneKeep(6)},
	}
	for _, opt := range options {
		before = append(before, mustPrunePlan(t, s, opt))
	}
	if before[0].HistoricalExamined != 704 || before[0].HistoricalSelected != 0 || before[1].HistoricalSelected != 320 || before[2].HistoricalSelected != 704 || before[4].HistoricalSelected != 32 {
		t.Fatal("wrong protected/mixed/dense results")
	}
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	if s.ns.gen == nil || !s.ns.gen.meta.Published {
		t.Fatal("missing durable table")
	}
	for i, opt := range options {
		got := mustPrunePlan(t, s, opt)
		if !reflect.DeepEqual(got, before[i]) {
			t.Fatal("published count/selection differs", i)
		}
	}
	t.Log("MA3362 exact published protected, mixed, dense and single-key plans")
}

func TestConsolidationOrderedPrunePinnedCounts(t *testing.T) {
	_, s := pruneFixture(t, []string{"p/0", "p/1", "p/2"}, 5)
	defer s.Close()
	mustOK(t, s.nsConsolidate(true))
	started, released, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-released:
		default:
			close(released)
		}
		select {
		case <-finished:
		case <-time.After(10 * time.Second):
		}
	}()
	type receipt struct {
		err          error
		count        map[string]int
		materialized bool
	}
	complete := make(chan receipt, 1)
	go func() {
		defer close(finished)
		r := receipt{count: map[string]int{}}
		r.err = s.walkHistoryPruneRows("b", "p/", new(8), func(key []byte, entries []*historyVersionEntry, n int) {
			if len(entries) != 0 {
				r.materialized = true
			}
			if len(r.count) == 0 {
				close(started)
				<-released
			}
			r.count[string(key)] = n
		})
		complete <- r
	}()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("reader didn't pin published generation")
	}
	mustPutObject(t, s, "b", "p/2", []byte("next real version"), "text/plain", nil)
	mustOK(t, s.nsConsolidate(true))
	close(released)
	select {
	case r := <-complete:
		mustOK(t, r.err)
		if r.materialized || !reflect.DeepEqual(r.count, map[string]int{"p/0": 5, "p/1": 5, "p/2": 5}) {
			t.Fatal("old count changed on generation swap", r)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("pinned reader did not finish")
	}
	got := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", Prefix: "p/", KeepLast: pruneKeep(8)})
	if got.HistoricalExamined != 16 || got.HistoricalSelected != 0 {
		t.Fatal("active generation did not show new version")
	}
	t.Log("MA3362 exact old count-only snapshot and live counts after concurrent generation swap")
}

func TestConsolidationOrderedPruneCountMatchesFullDecode(t *testing.T) {
	for n := 1; n <= 32; n++ {
		var rows []*historyVersionEntry
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("12345678-1234-4321-8765-%012x", i)
			version := id
			arch := time.Unix(int64(i)-9, 12345).UTC()
			tag := "0123456789abcdef0123456789abcdef"
			if i%3 == 1 {
				arch = arch.In(time.FixedZone("persisted-offset", 3600))
				id = fmt.Sprintf("legacy-inline-manifest %d", i)
				tag = "legacy etag"
			}
			if i%4 == 3 {
				version = fmt.Sprintf("non-canonical archived-ID/%d", i)
			}
			rows = append(rows, &historyVersionEntry{seq: uint64(i + 1), manifestUUID: id, versionID: version, etag: tag, archivedAt: arch, size: int64(27 + i), reason: "replaced", contentType: "text/plain"})
		}
		dict := newNSDict(nil)
		payload, err := dict.appendHistory(nil, rows)
		mustOK(t, err)
		g := nsGen{strs: dict.strs}
		got, err := g.decodeHistory(payload)
		mustOK(t, err)
		var scratch [36]byte
		for _, keep := range []int{n, n + 1, n + 1024} {
			seen, _, ok := countProtectedHistoryRow(payload, g.strs, keep, scratch[:0])
			if !ok || seen != len(got) {
				t.Fatalf("count %d for n=%d keep=%d, ok=%t", seen, n, keep, ok)
			}
		}
		if _, _, ok := countProtectedHistoryRow(payload, g.strs, n-1, scratch[:0]); ok {
			t.Fatalf("selected rows incorrectly elided for n=%d", n)
		}
	}
}
