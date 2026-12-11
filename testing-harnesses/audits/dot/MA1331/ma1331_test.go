package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA1331CurrentRootHoldout(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name                   string
		keys, versions, target int
	}{
		{"curl-wide", 1024, 6, pruneFrameTargetBytes},
		{"short-control", 24, 6, pruneFrameTargetBytes},
	} {
		t.Run(lane.name, func(t *testing.T) {
			keys := make([]string, lane.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/archive/object-%05d", i%7, i)
			}
			if lane.name == "curl-wide" {
				keys = ma1331Names(t, lane.keys)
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
							e = copyStore.applyHistoryPrune(&got, lane.target)
						} else {
							e = copyStore.ma1331Apply(&got, lane.target)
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

func ma1331Names(t *testing.T, n int) []string {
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
