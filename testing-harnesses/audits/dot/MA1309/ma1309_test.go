package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
	"unicode/utf8"
	"uuid"
)

func ma1309Parse(payload []byte) (journalPruneHistoryPayload, error) {
	var p journalPruneHistoryPayload
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return p, fmt.Errorf("prune-history: %w", err)
	}
	if dec.More() || len(p.Entries) == 0 {
		return p, errors.New("prune-history: trailing data or no entries")
	}
	for _, e := range p.Entries {
		if e.Bucket == "" || e.Key == "" || !utf8.ValidString(e.Bucket) || !utf8.ValidString(e.Key) || len(e.VersionIDs) == 0 {
			return p, errors.New("prune-history: malformed entry")
		}
		for _, id := range e.VersionIDs {
			if u, err := uuid.Parse(id); err != nil || u.String() != id {
				return p, fmt.Errorf("prune-history: malformed version ID %q", id)
			}
		}
	}
	return p, nil
}

func ma1309Frames(vs []historyPruneVersion, target int) ([][]byte, error) {
	var frames [][]byte
	var cur journalPruneHistoryPayload
	size := 0
	flush := func() error {
		if len(cur.Entries) == 0 {
			return nil
		}
		b, err := json.Marshal(cur)
		if err != nil {
			return err
		}
		frames = append(frames, b)
		cur, size = journalPruneHistoryPayload{}, 0
		return nil
	}
	for _, v := range vs {
		n := len(cur.Entries)
		if n == 0 || cur.Entries[n-1].Bucket != v.Bucket || cur.Entries[n-1].Key != v.Key {
			cur.Entries = append(cur.Entries, journalPruneHistoryEntry{Bucket: v.Bucket, Key: v.Key})
			size += len(v.Bucket) + len(v.Key) + 64
			n++
		}
		cur.Entries[n-1].VersionIDs = append(cur.Entries[n-1].VersionIDs, v.VersionID)
		size += len(v.VersionID) + 4
		if size >= target {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return frames, nil
}

func (s *Store) ma1309LegacyApply(res *HistoryPruneResult, frameTarget int) error {
	defer s.purgeServingCaches()
	defer func() { // whether or not every frame applied: forgetting only makes the next mark read more
		shas := make([][32]byte, 0, len(res.Versions))
		for _, v := range res.Versions {
			shas = append(shas, v.manSHA)
		}
		s.markMemoForget(shas)
	}()
	if len(res.Versions) == 0 {
		res.Applied = true
		return nil
	}
	frames, err := ma1309Frames(res.Versions, frameTarget)
	if err != nil {
		return err
	}
	fireTestHook(hookPruneBeforeFormat)
	if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
		return fmt.Errorf("upgrading store format: %w", err)
	}
	fireTestHook(hookPruneAfterFormat)
	for _, payload := range frames {
		p, err := ma1309Parse(payload)
		if err != nil {
			return err
		}
		fireTestHook(hookPruneBeforeFrame)
		if err := s.applyPruneFrame(res, p, payload); err != nil {
			return err
		}
		res.JournalFrames++
		fireTestHook(hookPruneAfterFrame)
	}
	res.Applied = true
	return nil
}

func TestMA1309DurablePruneFramePortfolio(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name                   string
		keys, versions, target int
	}{
		{"wide", 512, 3, 48 << 10}, {"dense", 96, 22, 48 << 10}, {"narrow", 12, 6, 120},
	} {
		t.Run(lane.name, func(t *testing.T) {
			keys := make([]string, lane.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/archive/object-%05d", i%7, i)
			}
			root, s := pruneFixture(t, keys, lane.versions)
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			r, e := OpenStore(root)
			mustOK(t, e)
			plan, e := r.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
			mustOK(t, e)
			if plan.HistoricalSelected != lane.keys*(lane.versions-1) {
				t.Fatal("wrong width", plan.HistoricalSelected)
			}
			mustOK(t, r.Close())
			journalBefore := len(journalBytes(t, root))
			var expected HistoryPruneResult
			var expectedJournal [32]byte
			for pair := range 5 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					dst, e := os.MkdirTemp("../tmp", "witness-")
					mustOK(t, e)
					func() {
						defer os.RemoveAll(dst)
						copyTreeT(t, root, dst)
						copyStore, e := OpenStore(dst)
						mustOK(t, e)
						got := plan
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						if mode == 0 {
							e = copyStore.ma1309LegacyApply(&got, lane.target)
						} else {
							e = copyStore.applyHistoryPrune(&got, lane.target)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&b)
						mustOK(t, e)
						mustOK(t, copyStore.Close())
						journalWire := journalBytes(t, dst)
						if len(journalWire) <= journalBefore {
							t.Fatal("fixture did not write prune frames to compared journal")
						}
						journal := sha256.Sum256(journalWire)
						if pair == 0 && slot == 0 {
							expected, expectedJournal = got, journal
						}
						if !reflect.DeepEqual(got, expected) {
							t.Fatal("prune summary differs", pair, mode)
						}
						if journal != expectedJournal {
							t.Fatal("durable bytes differ", pair, mode, fmt.Sprintf("%x/%x", journal, expectedJournal))
						}
						if got.VersionsPruned != plan.HistoricalSelected {
							t.Fatal("prune count differs")
						}
						reopened, e := OpenStore(dst)
						mustOK(t, e)
						defer reopened.Close()
						for _, key := range keys {
							vs, _, e := reopened.ListVersions("b", key)
							mustOK(t, e)
							if len(vs) != 1 {
								t.Fatal("survivor count changed", key, len(vs))
							}
						}
						t.Logf("lane=%s keys=%d ids=%d frames=%d pair=%d mode=%d wall=%d alloc=%d mallocs=%d",
							lane.name, lane.keys, got.VersionsPruned, got.JournalFrames, pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}()
				}
			}
		})
	}
}
