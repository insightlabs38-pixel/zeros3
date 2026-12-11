package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func (s *Store) ma1317BufferedApply(res *HistoryPruneResult, frameTarget int) error {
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
	frames, err := buildPruneFrames(res.Versions, frameTarget)
	if err != nil {
		return err
	}
	fireTestHook(hookPruneBeforeFormat)
	if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
		return fmt.Errorf("upgrading store format: %w", err)
	}
	fireTestHook(hookPruneAfterFormat)
	for _, payload := range frames {
		p, err := parsePruneHistoryPayload(payload)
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

func TestMA1317ReuseProductionFrame(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name                   string
		keys, versions, target int
	}{
		{"production", 768, 46, pruneFrameTargetBytes},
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
			for pair := range 6 {
				for slot := range 3 {
					mode := (pair + slot) % 3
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
						var firstHeap uint64
						calibration := pair >= 4
						saved := testHook
						if calibration {
							runtime.GC()
							runtime.GC()
							runtime.ReadMemStats(&a)
							testHook = func(where string) {
								if where == hookPruneBeforeFrame && firstHeap == 0 {
									runtime.GC()
									runtime.GC()
									var m runtime.MemStats
									runtime.ReadMemStats(&m)
									firstHeap = m.HeapAlloc
								}
							}
						}
						start := time.Now()
						if mode == 0 {
							e = copyStore.ma1317BufferedApply(&got, lane.target)
						} else if mode == 1 {
							e = copyStore.ma1317OwnedStreamApply(&got, lane.target)
						} else {
							e = copyStore.applyHistoryPrune(&got, lane.target)
						}
						elapsed := time.Since(start)
						testHook = saved
						if calibration && firstHeap == 0 {
							t.Fatal("missing first durable frame hook")
						}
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
						t.Logf("lane=%s keys=%d ids=%d frames=%d pair=%d mode=%d wall=%d alloc=%d mallocs=%d calibration=%t heap_delta=%d",
							lane.name, lane.keys, got.VersionsPruned, got.JournalFrames, pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, calibration, int64(firstHeap)-int64(a.HeapAlloc))
					}()
				}
			}
		})
	}
}

func (s *Store) ma1317OwnedStreamApply(res *HistoryPruneResult, frameTarget int) error {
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
	// A frame contains only strings and slices of strings; encoding it
	// needs no user-defined marshaler. Keep only the current wire frame
	// live as the journal commits each of them in the original order.
	started := false
	err := visitPruneFrames(res.Versions, frameTarget, func(payload []byte) error {
		if !started {
			fireTestHook(hookPruneBeforeFormat)
			if err := s.ensureStoreFormat(storeFormatVersionHistoryPrune); err != nil {
				return fmt.Errorf("upgrading store format: %w", err)
			}
			fireTestHook(hookPruneAfterFormat)
			started = true
		}
		p, err := parsePruneHistoryPayload(payload)
		if err != nil {
			return err
		}
		fireTestHook(hookPruneBeforeFrame)
		if err := s.applyPruneFrame(res, p, payload); err != nil {
			return err
		}
		res.JournalFrames++
		fireTestHook(hookPruneAfterFrame)
		return nil
	})
	if err != nil {
		return err
	}
	res.Applied = true
	return nil
}
