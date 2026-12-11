package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func ma1294Select(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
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
// ma1294Project reads the existing history encoding, preserving the
// original decoder's field validation. It exposes results only if the
// ordering permits selecting the eligible prefix directly.
func ma1294Project(payload []byte, strs []string, bucket, key string, keep *int, cutoff *time.Time) (list []historyPruneVersion, count int, ordered bool, err error) {
	r := nsReader{b: payload, strs: strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, 0, false, errNSCorrupt
	}
	eligible := int(n)
	if keep != nil {
		eligible = max(0, eligible-*keep)
	}
	ordered = true
	var seq uint64
	for i := range int(n) {
		fl := r.take(1)
		if r.err != nil {
			return nil, 0, false, r.err
		}
		flags := fl[0]
		prev := seq
		seq += r.uv()
		if i > 0 && seq <= prev {
			ordered = false
		}
		var archived time.Time
		if flags&nsFlagUTC != 0 {
			sec, k := binary.Varint(r.b)
			if k < 1 {
				return nil, 0, false, errNSCorrupt
			}
			r.b = r.b[k:]
			archived = time.Unix(sec, int64(r.uv())).UTC()
		} else if e := archived.UnmarshalBinary(r.lenBytes()); e != nil {
			return nil, 0, false, e
		}
		selected := ordered && i < eligible && (cutoff == nil || archived.Before(*cutoff))
		var reason string
		if selected {
			reason = r.ref()
		} else {
			r.skipRef()
		}
		r.skipRef()
		digest := r.take(sha256.Size)
		size := int64(r.uv())
		var uuid []byte
		if flags&nsFlagUUID != 0 {
			uuid = r.take(16)
		} else {
			uuid = r.lenBytes()
		}
		if flags&nsFlagETag != 0 {
			r.take(16)
		} else {
			r.lenBytes()
		}
		var raw []byte
		binaryID := false
		switch {
		case flags&nsFlagVersionID == 0:
			raw = uuid
			binaryID = flags&nsFlagUUID != 0
		case flags&nsFlagIDUUID != 0:
			raw = r.take(16)
			binaryID = true
		default:
			raw = r.lenBytes()
		}
		if r.err != nil || size < 0 {
			return nil, 0, false, errNSCorrupt
		}
		if selected {
			var id string
			if binaryID {
				var scratch [36]byte
				id = string(nsAppendUUID(scratch[:0], raw))
			} else {
				id = string(raw)
			}
			v := historyPruneVersion{Bucket: bucket, Key: key, VersionID: id, Size: size, ArchivedAt: archived.UTC(), Reason: reason, seq: seq}
			copy(v.manSHA[:], digest)
			list = append(list, v)
		}
	}
	if len(r.b) != 0 {
		return nil, 0, false, errNSCorrupt
	}
	if !ordered {
		return nil, int(n), false, nil
	}
	return list, int(n), true, nil
}

// ma1291Project reads the existing history encoding, preserving the
// original decoder's field validation. It exposes results only if the
// ordering permits selecting the eligible prefix directly.
func ma1294Direct(dst []historyPruneVersion, payload []byte, strs []string, bucket string, key []byte, keep *int, cutoff *time.Time) (list []historyPruneVersion, count int, ordered bool, err error) {
	list = dst
	start := len(dst)
	var keyStr string

	r := nsReader{b: payload, strs: strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, 0, false, errNSCorrupt
	}
	eligible := int(n)
	if keep != nil {
		eligible = max(0, eligible-*keep)
	}
	ordered = true
	var seq uint64
	for i := range int(n) {
		fl := r.take(1)
		if r.err != nil {
			return nil, 0, false, r.err
		}
		flags := fl[0]
		prev := seq
		seq += r.uv()
		if i > 0 && seq <= prev {
			ordered = false
		}
		var archived time.Time
		if flags&nsFlagUTC != 0 {
			sec, k := binary.Varint(r.b)
			if k < 1 {
				return nil, 0, false, errNSCorrupt
			}
			r.b = r.b[k:]
			archived = time.Unix(sec, int64(r.uv())).UTC()
		} else if e := archived.UnmarshalBinary(r.lenBytes()); e != nil {
			return nil, 0, false, e
		}
		selected := ordered && i < eligible && (cutoff == nil || archived.Before(*cutoff))
		var reason string
		if selected {
			reason = r.ref()
		} else {
			r.skipRef()
		}
		r.skipRef()
		digest := r.take(sha256.Size)
		size := int64(r.uv())
		var uuid []byte
		if flags&nsFlagUUID != 0 {
			uuid = r.take(16)
		} else {
			uuid = r.lenBytes()
		}
		if flags&nsFlagETag != 0 {
			r.take(16)
		} else {
			r.lenBytes()
		}
		var raw []byte
		binaryID := false
		switch {
		case flags&nsFlagVersionID == 0:
			raw = uuid
			binaryID = flags&nsFlagUUID != 0
		case flags&nsFlagIDUUID != 0:
			raw = r.take(16)
			binaryID = true
		default:
			raw = r.lenBytes()
		}
		if r.err != nil || size < 0 {
			return nil, 0, false, errNSCorrupt
		}
		if selected {
			var id string
			if binaryID {
				var scratch [36]byte
				id = string(nsAppendUUID(scratch[:0], raw))
			} else {
				id = string(raw)
			}
			if keyStr == "" {
				keyStr = string(key)
			}
			v := historyPruneVersion{Bucket: bucket, Key: keyStr, VersionID: id, Size: size, ArchivedAt: archived.UTC(), Reason: reason, seq: seq}
			copy(v.manSHA[:], digest)
			list = append(list, v)
		}
	}
	if len(r.b) != 0 {
		return nil, 0, false, errNSCorrupt
	}
	if !ordered {
		clear(list[start:])
		return list[:start], int(n), false, nil
	}
	return list, int(n), true, nil
}

func (s *Store) ma1294Plan(opt historyPruneOptions, mode int) (HistoryPruneResult, error) {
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
		for _, e := range ma1294Select(entries, opt.KeepLast, cutoff) {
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
		gen := s.ns.gen
		view, release, err := s.nsHistoryView(lo)
		s.mu.Unlock()
		if err != nil {
			return base, err
		}
		defer release()
		prefix := []byte(lo)
		for view.next() && bytes.HasPrefix(view.key, prefix) {
			if mode == 4 && view.from < 0 && gen != nil {
				before := len(res.Versions)
				next, n, ordered, e := ma1294Direct(res.Versions, view.payload, gen.strs, opt.Bucket, view.key[len(opt.Bucket)+1:], opt.KeepLast, cutoff)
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
			if mode == 3 && view.from < 0 && gen != nil {
				key := string(view.key[len(opt.Bucket)+1:])
				selected, n, ordered, e := ma1294Project(view.payload, gen.strs, opt.Bucket, key, opt.KeepLast, cutoff)
				if e != nil {
					return base, s.nsFailed(e)
				}
				if ordered {
					res.KeysMatched++
					res.HistoricalExamined += n
					for _, row := range selected {
						res.SelectedLogicalBytes += row.Size
					}
					res.Versions = append(res.Versions, selected...)
					continue
				}
			}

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

func ma1294Names(t *testing.T, n int) []string {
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
func ma1294Mixed(t *testing.T, keys []string) (string, *Store) {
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
func TestMA1294ProjectedPruneDirect(t *testing.T) {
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
				got := ma1294Select(rows, keep, cut)
				if !slices.Equal(got, want) {
					t.Fatal("selector changed", seqs, keep, cut)
				}
			}
		}
	}
	for _, dist := range []struct {
		name           string
		keys, versions int
	}{{"wide", 512, 3}, {"deep", 56, 20}, {"curl-names", 256, 10}} {
		t.Run(dist.name, func(t *testing.T) {
			keys := make([]string, dist.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/data/object-%05d", i%4, i)
			}
			var root string
			var s *Store
			if dist.name == "curl-names" {
				keys = ma1294Names(t, dist.keys)
				root, s = ma1294Mixed(t, keys)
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
							for j := 0; j < 8; j++ {
								if mode == 0 {
									r, err = s.PlanHistoryPrune(lane.o)
								} else {
									r, err = s.ma1294Plan(lane.o, mode+2)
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
