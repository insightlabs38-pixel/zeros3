package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func (store *Store) ma1301CollectReadOnly(rr reachabilityResult) (GCResult, error) {
	live := rr.liveSet()

	res := GCResult{
		CurrentRootCount:    rr.CurrentRootCount,
		HistoricalRootCount: rr.HistoricalRootCount,
		MultipartRootCount:  rr.MultipartRootCount,
		SnapshotRootCount:   rr.SnapshotRootCount,
		LiveSetOK:           rr.OK(),
		Issues:              rr.Issues,
		Damage:              damageClass(rr),
	}

	var unreachableChunkPaths, unreachableManifestPaths []string
	scanErr := filepath.WalkDir(filepath.Join(store.root, "chunks"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		res.ChunksScanned++
		if sum, ok := hexDigest(d.Name()); ok && rr.tbl.has(sum) {
			res.ChunksReachable++
			res.ReachablePayloadBytes += info.Size()
			return nil
		}
		res.ChunksUnreachable++
		res.ReclaimablePayloadBytes += info.Size()
		unreachableChunkPaths = append(unreachableChunkPaths, path)
		return nil
	})
	if scanErr != nil && !os.IsNotExist(scanErr) {
		return res, fmt.Errorf("gc: scanning chunks: %w", scanErr)
	}

	scanErr = filepath.WalkDir(filepath.Join(store.root, "manifests"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		res.ManifestsScanned++
		uuid := strings.TrimSuffix(d.Name(), ".json")
		if rr.ReferencedManifests[uuid] {
			return nil
		}
		res.ManifestsUnreachable++
		res.ReclaimablePayloadBytes += info.Size()
		unreachableManifestPaths = append(unreachableManifestPaths, path)
		return nil
	})
	if scanErr != nil && !os.IsNotExist(scanErr) {
		return res, fmt.Errorf("gc: scanning manifests: %w", scanErr)
	}

	res.RepresentationOrphanRoots = len(rr.RepOrphanRoots)
	res.AuthorityOrphanBodies = len(rr.AuthOrphans)
	orphanRootBytes := store.repOrphanRootBytes(rr.RepOrphanRoots)
	res.ReclaimablePayloadBytes += orphanRootBytes

	usages := store.packUsagesLive(live)
	res.PackSummary = summarizePacks(usages)
	store.fillSegmentSummary(&res.PackSummary)

	tmpBytes, err := store.tmpBytes()
	if err != nil {
		return res, fmt.Errorf("gc: scanning tmp: %w", err)
	}
	res.ReclaimableDiskBytes = res.ReclaimablePayloadBytes + tmpBytes + res.PackWholeReclaimBytes

	return res, nil
}

func TestMA1301SharedDryRunMark(t *testing.T) {
	g1CDCSpecific(t, "layout")
	saved := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = saved })
	for _, lane := range []string{"loose", "packed-pruned", "mixed"} {
		t.Run(lane, func(t *testing.T) {
			n := 80
			keys := make([]string, n)
			for i := range keys {
				keys[i] = fmt.Sprintf("scope-%02d/root-%04d", i%4, i)
			}
			root, s := pruneFixture(t, keys, 4)
			s.sealSegments()
			mustOK(t, s.Close())
			if lane != "loose" {
				c, e := compactStore(root, compactOptions{Tier: tierCold, TargetBytes: 512 << 10, MinBytes: 1, PackSmall: true})
				mustOK(t, e)
				t.Logf("owned fixture compact: %+v", c)
				pr, e := pruneHistoryStore(root, historyPruneOptions{Bucket: "b", Prefix: "scope-02/", KeepLast: pruneKeep(1)}, true)
				mustOK(t, e)
				if pr.VersionsPruned <= 0 {
					t.Fatal("no dead history")
				}
				if lane == "mixed" {
					temp, e := OpenStore(root)
					mustOK(t, e)
					for i := 0; i < 12; i++ {
						_, e = temp.PutObject("b", keys[i], genRandomBytes(int64(130100+i), 32000), "application/octet-stream", nil)
						mustOK(t, e)
					}
					temp.sealSegments()
					mustOK(t, temp.nsConsolidate(true))
					mustOK(t, temp.Close())
				}
			}
			before := journalBytes(t, root)
			s, e := OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			s.sealSegments()
			opt := repackOptions{Tier: "all", TargetBytes: 512 << 10, MaxLivePercent: 100, DryRun: true}
			var goldGC GCResult
			var goldRepack RepackResult
			for pair := range 7 {
				for arm := range 2 {
					mode := (pair + arm) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var gc GCResult
					var rep RepackResult
					for j := 0; j < 8; j++ {
						var rr reachabilityResult
						var err error
						if mode == 0 {
							gc, err = s.gcOffline(false)
							mustOK(t, err)
							rr, err = s.reachabilityScan(false, nil)
							mustOK(t, err)
						} else {
							rr, err = s.reachabilityScan(false, nil)
							mustOK(t, err)
							gc, err = s.ma1301CollectReadOnly(rr)
							mustOK(t, err)
						}
						rep, err = s.repack(rr, opt)
						mustOK(t, err)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if pair == 0 && arm == 0 {
						goldGC, goldRepack = gc, rep
					}
					if !reflect.DeepEqual(gc, goldGC) || !reflect.DeepEqual(rep, goldRepack) {
						t.Fatal("report differs", lane, mode)
					}
					if gc.Applied || !rep.DryRun || gc.CurrentRootCount != n || gc.HistoricalRootCount < 1 {
						t.Fatal("fixture incomplete", lane, gc, rep)
					}
					if lane != "loose" && rep.PackCount == 0 {
						t.Fatal("packed case missing")
					}
					t.Logf("lane=%s pair=%d mode=%d roots=%d history=%d packs=%d wall=%d alloc=%d mallocs=%d",
						lane, pair, mode, gc.CurrentRootCount, gc.HistoricalRootCount, rep.PackCount, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			if !bytes.Equal(before, journalBytes(t, root)) {
				t.Fatal("dry-run changed visibility journal")
			}
		})
	}
}
