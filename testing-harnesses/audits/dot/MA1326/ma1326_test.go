package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func (s *Store) ma1326PreviousApply(res *HistoryPruneResult, frameTarget int) error {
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
	err := visitPruneFramesBorrowed(res.Versions, frameTarget, func(_ journalPruneHistoryPayload, payload []byte) error {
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

func TestMA1326TypedFrameRestore(t *testing.T) {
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
							e = copyStore.ma1326PreviousApply(&got, lane.target)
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

func TestMA1326TypedFrameEquivalence(t *testing.T) {
	ids := []string{"00112233-4455-6677-8899-aabbccddeeff", "ffeeddcc-bbaa-9988-7766-554433221100"}
	for _, name := range []string{"normal/object", "utf8/世界/<>&", "quotes/" + string(rune(92)) + "/hello" + string(rune(10)), "unicode/" + string(rune(0x2028)), "legacy-byte/" + string([]byte{0xfe})} {
		seq := []historyPruneVersion{
			{Bucket: "b", Key: name, VersionID: ids[0]},
			{Bucket: "b", Key: name, VersionID: ids[1]},
			{Bucket: "b", Key: "another/key", VersionID: ids[0]},
		}
		for _, target := range []int{40, 80, 32768} {
			owned, e := buildPruneFrames(seq, target)
			mustOK(t, e)
			at := 0
			mustOK(t, visitPruneFramesBorrowed(seq, target, func(p journalPruneHistoryPayload, b []byte) error {
				if !bytes.Equal(owned[at], b) {
					t.Fatal("journal encoding changed")
				}
				got, e := resolveGeneratedPruneFrame(p, b)
				mustOK(t, e)
				ref, e := parsePruneHistoryPayload(b)
				mustOK(t, e)
				if !reflect.DeepEqual(got, ref) {
					t.Fatalf("%q: typed validation or JSON normalization mismatch", name)
				}
				at++
				return nil
			}))
			if at != len(owned) {
				t.Fatal("frame count changed")
			}
		}
	}
	for _, id := range []string{"", strings.Repeat("g", 32), "00112233445566778899AABBCCDDEEFF", "00112233-4455-6677-8899-AABBCCDDEEFF"} {
		seq := []historyPruneVersion{{Bucket: "b", Key: "key", VersionID: id}}
		mustOK(t, visitPruneFramesBorrowed(seq, 32768, func(p journalPruneHistoryPayload, b []byte) error {
			_, a := resolveGeneratedPruneFrame(p, b)
			_, z := parsePruneHistoryPayload(b)
			if a == nil || z == nil || a.Error() != z.Error() {
				t.Fatal("ordinary ID validation differed", a, z)
			}
			return nil
		}))
	}
}
