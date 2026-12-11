package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func ma1289Select(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
	eligible := len(entries)
	if keepLast != nil {
		eligible = max(0, eligible-*keepLast)
	}
	if eligible == 0 {
		return nil
	}
	sorted := entries
	for i := 1; i < len(entries); i++ {
		if entries[i-1].seq >= entries[i].seq {
			sorted = append([]*historyVersionEntry(nil), entries...)
			sort.Slice(sorted, func(i, j int) bool { return sorted[i].seq < sorted[j].seq })
			break
		}
	}
	if cutoff == nil {
		return append([]*historyVersionEntry(nil), sorted[:eligible]...)
	}
	var out []*historyVersionEntry
	for _, e := range sorted[:eligible] {
		if cutoff == nil || e.archivedAt.Before(*cutoff) {
			out = append(out, e)
		}
	}
	return out
}

// PlanHistoryPrune computes the exact set of history rows opt retires. It
// reads a consistent copy of the history and mutates nothing. The bucket
// need not currently exist: history outlives bucket deletion.
func (s *Store) ma1289Plan(opt historyPruneOptions, mode int) (HistoryPruneResult, error) {
	res := HistoryPruneResult{Bucket: opt.Bucket, Prefix: opt.Prefix, Key: opt.Key, KeepLast: opt.KeepLast, Versions: []historyPruneVersion{}}
	switch {
	case opt.Bucket == "":
		return res, errors.New("a bucket is required")
	case opt.Key != "" && opt.Prefix != "":
		return res, errors.New("-key and -prefix are mutually exclusive")
	case opt.KeepLast == nil && opt.OlderThan == 0:
		return res, errors.New("a retention criterion (-keep-last and/or -older-than) is required")
	case opt.KeepLast != nil && *opt.KeepLast < 0:
		return res, errors.New("-keep-last must not be negative")
	case opt.OlderThan < 0:
		return res, errors.New("-older-than must be positive")
	}
	var cutoff *time.Time
	if opt.OlderThan > 0 {
		now := opt.Now
		if now.IsZero() {
			now = time.Now()
		}
		c := now.UTC().Add(-opt.OlderThan)
		cutoff = &c
		res.OlderThan = opt.OlderThan.String()
		res.Cutoff = c.Format(time.RFC3339Nano)
	}

	base := res
	consume := func(key string, entries []*historyVersionEntry) {
		res.KeysMatched++
		res.HistoricalExamined += len(entries)
		for _, e := range ma1289Select(entries, opt.KeepLast, cutoff) {
			res.Versions = append(res.Versions, historyPruneVersion{
				Bucket: opt.Bucket, Key: key, VersionID: e.versionID, Size: e.size,
				ArchivedAt: e.archivedAt.UTC(), Reason: e.reason, seq: e.seq, manSHA: e.manifestSHA256,
			})
			res.SelectedLogicalBytes += e.size
		}
	}
	if mode == 1 {
		snap, err := s.historyRows(opt.Bucket, opt.Prefix, opt.Key)
		if err != nil {
			return base, err
		}
		for _, key := range slices.Sorted(maps.Keys(snap)) {
			consume(key, snap[key])
		}
	} else if opt.Key != "" {
		s.mu.Lock()
		l, err := s.histFind(opt.Bucket, opt.Key)
		s.mu.Unlock()
		if err != nil {
			return base, err
		}
		if len(l) > 0 {
			consume(opt.Key, l)
		}
	} else {
		lo := nsKey(opt.Bucket, opt.Prefix)
		s.mu.Lock()
		view, release, err := s.nsHistoryView(lo)
		s.mu.Unlock()
		if err != nil {
			return base, err
		}
		defer release()
		prefix := []byte(lo)
		for view.next() && bytes.HasPrefix(view.key, prefix) {
			l, err := view.value()
			if err != nil {
				return base, s.nsFailed(err)
			}
			consume(string(view.key[len(opt.Bucket)+1:]), l)
		}
		if view.err != nil {
			return base, s.nsFailed(view.err)
		}
	}

	res.HistoricalSelected = len(res.Versions)
	res.HistoricalRetained = res.HistoricalExamined - res.HistoricalSelected
	return res, nil
}

func TestMA1289HistoryPlan(t *testing.T) {
	g1CDCSpecific(t, "layout")
	// Edge cases keep unsorted/tied journal order and age filtering exact.
	base := time.Unix(1000, 0).UTC()
	for _, seqs := range [][]uint64{{1, 2, 3, 4}, {4, 3, 2, 1}, {4, 1, 1, 3}} {
		var rows []*historyVersionEntry
		for i, seq := range seqs {
			rows = append(rows, &historyVersionEntry{seq: seq, versionID: fmt.Sprint(i), archivedAt: base.Add(time.Duration((i+2)%4) * time.Hour)})
		}
		at := base.Add(2 * time.Hour)
		for _, keep := range []*int{nil, pruneKeep(0), pruneKeep(2), pruneKeep(4), pruneKeep(9)} {
			for _, cut := range []*time.Time{nil, &at} {
				want := selectPruneVersions(rows, keep, cut)
				got := ma1289Select(rows, keep, cut)
				if !slices.Equal(got, want) {
					t.Fatal("selector changed", seqs, keep, cut)
				}
			}
		}
	}
	for _, dist := range []struct {
		name           string
		keys, versions int
	}{{"wide", 512, 3}, {"deep", 56, 20}} {
		t.Run(dist.name, func(t *testing.T) {
			keys := make([]string, dist.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/data/object-%05d", i%4, i)
			}
			root, s := pruneFixture(t, keys, dist.versions)
			for _, phase := range []string{"live", "reopen"} {
				if phase == "reopen" {
					mustOK(t, s.nsConsolidate(true))
					mustOK(t, s.Close())
					var e error
					s, e = OpenStore(root)
					mustOK(t, e)
					s.mu.Lock()
					v, release, e := s.nsHistoryView(nsKey("b", ""))
					s.mu.Unlock()
					mustOK(t, e)
					if !v.next() || v.from >= 0 {
						release()
						t.Fatal("reopen fixture did not exercise persisted history rows")
					}
					release()
				}
				now := time.Now().UTC().Add(time.Hour)
				for _, lane := range []struct {
					name string
					o    historyPruneOptions
				}{
					{"all", historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)}},
					{"prefix-age", historyPruneOptions{Bucket: "b", Prefix: "tenant-02/", KeepLast: pruneKeep(0), OlderThan: 30 * time.Minute, Now: now}},
					{"point", historyPruneOptions{Bucket: "b", Key: keys[0], KeepLast: pruneKeep(1)}},
					{"none", historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(dist.versions + 1)}},
				} {
					w, e := s.PlanHistoryPrune(lane.o)
					mustOK(t, e)
					if w.KeysMatched < 1 || w.HistoricalExamined < 1 {
						t.Fatal("missing history", dist.name, phase, lane.name)
					}
					wf, e := buildPruneFrames(w.Versions, pruneTestFrameTarget)
					mustOK(t, e)
					for pair := range 5 {
						for slot := range 3 {
							mode := (pair + slot) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							var r HistoryPruneResult
							var err error
							for j := 0; j < 8; j++ {
								if mode == 0 {
									r, err = s.PlanHistoryPrune(lane.o)
								} else {
									r, err = s.ma1289Plan(lane.o, mode)
								}
								mustOK(t, err)
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							if !reflect.DeepEqual(r, w) {
								t.Fatal("plan changed", dist.name, phase, lane.name, mode)
							}
							rf, e := buildPruneFrames(r.Versions, pruneTestFrameTarget)
							mustOK(t, e)
							if len(rf) != len(wf) {
								t.Fatal("frame count differs")
							}
							for i := range rf {
								if !bytes.Equal(rf[i], wf[i]) {
									t.Fatal("frame bytes differ", i)
								}
							}
							t.Logf("dist=%s phase=%s lane=%s pair=%d mode=%d keys=%d examined=%d selected=%d frames=%d wall=%d alloc=%d mallocs=%d", dist.name, phase, lane.name, pair, mode, r.KeysMatched, r.HistoricalExamined, r.HistoricalSelected, len(rf), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
						}
					}
				}
			}
			mustOK(t, s.Close())
		})
	}
}
