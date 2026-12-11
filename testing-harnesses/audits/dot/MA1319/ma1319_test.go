package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"runtime"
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

// ma1319Prefix borrows only the eligible ordered rows. The same
// legacy sort is retained if a shared history does not ascend.
func ma1319Prefix(entries []*historyVersionEntry, keep *int) []*historyVersionEntry {
	n := len(entries)
	if keep != nil {
		n = max(0, n-*keep)
	}
	if n == 0 {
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
	return sorted[:n]
}

func (s *Store) ma1319Plan(opt historyPruneOptions, mode int) (HistoryPruneResult, error) {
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
	consume := func(key string, keyBytes []byte, entries []*historyVersionEntry) {
		res.KeysMatched++
		res.HistoricalExamined += len(entries)
		var selected []*historyVersionEntry
		if mode == 1 {
			selected = selectPruneVersions(entries, opt.KeepLast, cutoff)
		} else {
			selected = ma1319Prefix(entries, opt.KeepLast)
		}
		for _, e := range selected {
			if mode == 2 && cutoff != nil && !e.archivedAt.Before(*cutoff) {
				continue
			}
			if key == "" {
				key = string(keyBytes)
			}

			res.Versions = append(res.Versions, historyPruneVersion{
				Bucket: opt.Bucket, Key: key, VersionID: e.versionID, Size: e.size,
				ArchivedAt: e.archivedAt.UTC(), Reason: e.reason, seq: e.seq, manSHA: e.manifestSHA256,
			})
			res.SelectedLogicalBytes += e.size
		}
	}
	if opt.Key != "" {
		s.mu.Lock()
		l, err := s.histFind(opt.Bucket, opt.Key)
		s.mu.Unlock()
		if err != nil {
			return base, err
		}
		if len(l) > 0 {
			consume(opt.Key, nil, l)
		}
	} else {
		lo := nsKey(opt.Bucket, opt.Prefix)
		s.mu.Lock()
		gen := s.ns.gen
		view, release, err := s.nsHistoryView(lo)
		s.mu.Unlock()
		if err != nil {
			return base, err
		}
		defer release()
		prefix := []byte(lo)
		for view.next() && bytes.HasPrefix(view.key, prefix) {
			if view.from < 0 && gen != nil {
				before := len(res.Versions)
				next, n, ordered, e := projectHistoryPrune(res.Versions, view.payload, gen.strs, opt.Bucket, view.key[len(opt.Bucket)+1:], opt.KeepLast, cutoff)
				if e != nil {
					return base, s.nsFailed(e)
				}
				res.Versions = next
				if ordered {
					res.KeysMatched++
					res.HistoricalExamined += n
					for _, row := range next[before:] {
						res.SelectedLogicalBytes += row.Size
					}
					continue
				}
			}
			l, err := view.value()
			if err != nil {
				return base, s.nsFailed(err)
			}
			consume("", view.key[len(opt.Bucket)+1:], l)
		}
		if view.err != nil {
			return base, s.nsFailed(view.err)
		}
	}

	res.HistoricalSelected = len(res.Versions)
	res.HistoricalRetained = res.HistoricalExamined - res.HistoricalSelected
	return res, nil
}

func ma1319Names(t *testing.T, n int) []string {
	f, e := os.Open("../../lr430/inputs/curl-8.14.1.tar.gz")
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	tarReader := tar.NewReader(z)
	names := make([]string, 0, n)
	for len(names) < n {
		h, e := tarReader.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag == tar.TypeReg {
			names = append(names, fmt.Sprintf("tenant-%02d/%s", len(names)%4, h.Name))
		}
	}
	if len(names) != n {
		t.Fatal("not enough real names", len(names), n)
	}
	return names
}
func ma1319Mixed(t *testing.T, keys []string) (string, *Store) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i, key := range keys {
		for j := 0; j < 2+(i%9); j++ {
			_, e = s.PutObject("b", key, []byte(fmt.Sprintf("metadata holdout %d/%d", i, j)), "text/plain", nil)
			mustOK(t, e)
		}
	}
	return root, s
}
func TestMA1319LazyOverlayPrune(t *testing.T) {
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
				want := ma1298ReferenceSelect(rows, keep, cut)
				got := selectPruneVersions(rows, keep, cut)
				if !slices.Equal(got, want) {
					t.Fatal("selector changed", seqs, keep, cut)
				}
			}
		}
	}
	for _, dist := range []struct {
		name           string
		keys, versions int
	}{{"wide-4096", 4096, 3}, {"deep", 56, 20}, {"curl-names", 256, 10}} {
		t.Run(dist.name, func(t *testing.T) {
			keys := make([]string, dist.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/data/object-%05d", i%4, i)
			}
			var root string
			var s *Store
			if dist.name == "curl-names" {
				keys = ma1319Names(t, dist.keys)
				root, s = ma1319Mixed(t, keys)
			} else {
				root, s = pruneFixture(t, keys, dist.versions)
			}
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
							for j := 0; j < 3; j++ {
								if mode == 0 {
									r, err = s.PlanHistoryPrune(lane.o)
								} else {
									r, err = s.ma1319Plan(lane.o, mode)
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
