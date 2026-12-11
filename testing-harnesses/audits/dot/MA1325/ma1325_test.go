package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func ma1298ReferenceSelect(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
	sorted := append([]*historyVersionEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].seq < sorted[j].seq })
	eligible := len(sorted)
	if keepLast != nil {
		eligible = max(0, len(sorted)-*keepLast)
	}
	var out []*historyVersionEntry
	for _, e := range sorted[:eligible] {
		if cutoff == nil || e.archivedAt.Before(*cutoff) {
			out = append(out, e)
		}
	}
	return out
}

func (s *Store) ma1298ReferencePlan(opt historyPruneOptions) (HistoryPruneResult, error) {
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

	snap, err := s.ma1298ReferenceRows(opt.Bucket, opt.Prefix, opt.Key)
	if err != nil {
		return res, err
	}
	keys := slices.Sorted(maps.Keys(snap))
	for _, key := range keys {
		entries := snap[key]
		res.KeysMatched++
		res.HistoricalExamined += len(entries)
		for _, e := range ma1298ReferenceSelect(entries, opt.KeepLast, cutoff) {
			res.Versions = append(res.Versions, historyPruneVersion{
				Bucket: opt.Bucket, Key: key, VersionID: e.versionID, Size: e.size,
				ArchivedAt: e.archivedAt.UTC(), Reason: e.reason, seq: e.seq, manSHA: e.manifestSHA256,
			})
			res.SelectedLogicalBytes += e.size
		}
	}
	res.HistoricalSelected = len(res.Versions)
	res.HistoricalRetained = res.HistoricalExamined - res.HistoricalSelected
	return res, nil
}

func (s *Store) ma1298ReferenceRows(bucket, prefix, only string) (map[string][]*historyVersionEntry, error) {
	out := map[string][]*historyVersionEntry{}
	if only != "" {
		if !strings.HasPrefix(only, prefix) {
			return out, nil
		}
		s.mu.Lock()
		l, err := s.histFind(bucket, only)
		s.mu.Unlock()
		if len(l) > 0 {
			out[only] = l
		}
		return out, err
	}
	lo := nsKey(bucket, prefix)
	s.mu.Lock()
	v, release, err := s.nsHistoryView(lo)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	defer release()
	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		l, err := v.value()
		if err != nil {
			return nil, s.nsFailed(err)
		}
		out[string(v.key[len(bucket)+1:])] = l
	}
	return out, s.nsFailed(v.err)
}

func TestMA1298PrunePlanAndReplay(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, d := range []struct{ keys, versions int }{{72, 3}, {12, 20}} {
		t.Run(fmt.Sprint(d.versions), func(t *testing.T) {
			keys := make([]string, d.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("scope-%02d/object-%05d", i%4, i)
			}
			root, s := pruneFixture(t, keys, d.versions)
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			s, e := OpenStore(root)
			mustOK(t, e)
			// Mix a post-checkpoint overlay with a genuinely persisted prefix.
			_, e = s.PutObject("b", keys[0], []byte("post checkpoint change"), "text/plain", nil)
			mustOK(t, e)
			var selected HistoryPruneResult
			for i, opt := range []historyPruneOptions{
				{Bucket: "b", KeepLast: pruneKeep(1)},
				{Bucket: "b", Prefix: "scope-02/", KeepLast: pruneKeep(0), OlderThan: 30 * time.Minute, Now: time.Now().UTC().Add(time.Hour)},
				{Bucket: "b", Key: keys[0], KeepLast: pruneKeep(2)},
				{Bucket: "b", KeepLast: pruneKeep(d.versions + 2)},
			} {
				expected, e := s.ma1298ReferencePlan(opt)
				mustOK(t, e)
				got, e := s.PlanHistoryPrune(opt)
				mustOK(t, e)
				if !reflect.DeepEqual(got, expected) {
					t.Fatal("prune plan changed", i)
				}
				old, e := buildPruneFrames(expected.Versions, pruneTestFrameTarget)
				mustOK(t, e)
				newer, e := buildPruneFrames(got.Versions, pruneTestFrameTarget)
				mustOK(t, e)
				if len(old) != len(newer) {
					t.Fatal("frame count changed")
				}
				for j := range old {
					if !bytes.Equal(old[j], newer[j]) {
						t.Fatal("frame bytes changed", i, j)
					}
				}
				if i == 0 {
					selected = got
				}
			}
			mustOK(t, s.ApplyHistoryPrune(&selected))
			if selected.VersionsPruned != selected.HistoricalSelected {
				t.Fatal("durable removal differs", selected.VersionsPruned, selected.HistoricalSelected)
			}
			mustOK(t, s.Close())
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			for _, key := range keys {
				versions, _, e := s.ListVersions("b", key)
				mustOK(t, e)
				if len(versions) != 1 {
					t.Fatal("durable survivor count", key, len(versions))
				}
			}
		})
	}
}
