package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func (store *Store) ma1303CollectReadOnly(rr reachabilityResult, inventory []packUsage) (GCResult, error) {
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

	usages := inventory
	if usages == nil {
		usages = store.packUsagesLive(live)
	}
	res.PackSummary = summarizePacks(usages)
	store.fillSegmentSummary(&res.PackSummary)

	tmpBytes, err := store.tmpBytes()
	if err != nil {
		return res, fmt.Errorf("gc: scanning tmp: %w", err)
	}
	res.ReclaimableDiskBytes = res.ReclaimablePayloadBytes + tmpBytes + res.PackWholeReclaimBytes

	return res, nil
}

func (s *Store) ma1303DryRepack(rr reachabilityResult, opt repackOptions, us []packUsage) (RepackResult, error) {
	if !opt.DryRun {
		return RepackResult{}, errors.New("diagnostic dry run only")
	}
	defer s.purgeServingCaches()
	s.sealSegments() // pack maintenance sees sealed packs only (section 4d)
	res := RepackResult{DryRun: opt.DryRun, LiveSetOK: rr.OK(), Issues: rr.Issues}
	if opt.TargetBytes <= 0 || opt.MaxLivePercent < 0 || opt.MaxLivePercent > 100 {
		return res, errors.New("repack: pack size must be positive and the live threshold between 0 and 100")
	}
	if opt.MaxSourcePacks < 0 {
		return res, errors.New("repack: source pack limit must be nonnegative")
	}
	if opt.VerifiedRaw && (opt.Compress || opt.BlockLog != 0 || len(opt.Prefix) != 0) {
		return res, errors.New("repack: sealed raw carry requires -compression off and no block or preset encoding")
	}
	if len(opt.Prefix) > packDictMaxBytes || len(opt.Prefix) > 0 && !opt.Compress {
		return res, errors.New("repack: preset dictionaries require compression and at most 32 KiB of context")
	}
	if opt.PackFormat != 0 && (opt.PackFormat != 2 || packWriteV1()) {
		return res, errors.New("repack: -pack-format accepts only 2 (and not with ZEROS3_PACK_FORMAT=1)")
	}
	if opt.PackFormat == 2 && !opt.DryRun {
		// The fence is durable before the first format 2 pack is staged.
		for _, f := range []string{packHeaderV2Feature, segHeaderV2Feature} {
			if err := s.ensureFeature(f); err != nil {
				return res, fmt.Errorf("repack: recording store feature %s: %w", f, err)
			}
		}
		fireTestHook(hookPackFormatFence)
	}
	if !opt.DryRun {
		ag, err := s.agCompact(true)
		if err != nil {
			return res, fmt.Errorf("repack: record groups: %w", err)
		}
		res.RecordGroups = &ag
	}
	live := rr.liveSet()
	if us == nil {
		us = s.packUsagesLive(live)
	}
	sum := summarizePacks(us)
	res.PackCount, res.PackedChunkCount, res.PackFileBytes = sum.PackCount, sum.PackedChunkCount, sum.PackFileBytes
	sel := selectRepackPacks(us, opt.MaxLivePercent, opt.Compress && opt.Recompress)
	if opt.PackFormat == 2 {
		chosen := map[int32]bool{}
		for _, u := range sel {
			chosen[u.idx] = true
		}
		for _, u := range us {
			if !u.v2 && u.LiveRecords > 0 && !chosen[u.idx] {
				sel = append(sel, u)
			}
		}
	}
	if opt.Recompress && len(opt.Prefix) > 0 {
		sel = slices.Clone(us)
	} else if opt.Compress && opt.Recompress && opt.BlockLog > 0 {
		sel = s.selectReblockable(us, sel, live, opt.BlockLog)
	}
	if opt.MinBenefit > 0 {
		sel = s.screenRepackBenefit(sel, live, opt, &res)
	}
	if opt.ConsolidateBelow > 0 && opt.ConsolidateMin > 0 {
		sel = consolidateSmallPacks(us, sel, opt.ConsolidateBelow, opt.ConsolidateMin, &res)
	}
	enc := opt.encoding()
	if opt.Layout == layoutRecon {
		plan, err := s.planRecon(live, false)
		if err != nil {
			return res, fmt.Errorf("repack: reconstruction layout: %w", err)
		}
		res.Recon = plan
		sel = plan.selectPacks(us, sel)
		enc.order = plan.order
	}
	if opt.Tier != "" && opt.Tier != "all" {
		sel = slices.DeleteFunc(sel, func(u packUsage) bool { return u.Tier != opt.Tier })
	}
	if rr.deletionSafe() { // section 13d3: packs holding a damaged live chunk stay as they are
		held := s.heldPacks(rr.damagedDigests())
		sel = slices.DeleteFunc(sel, func(u packUsage) bool {
			if held[[2]string{u.Tier, u.ID}] && !u.fullyDead() {
				res.HeldPacks++
				return true
			}
			return false
		})
	}
	if opt.MaxSourcePacks > 0 && len(sel) > opt.MaxSourcePacks {
		// A fully live, incompressible pack can be selected repeatedly by
		// recompression. Prefer actual reclamation when bounding a pass.
		slices.SortStableFunc(sel, func(a, b packUsage) int {
			return cmp.Compare(b.Reclaimable, a.Reclaimable)
		})
		res.PacksDeferred = len(sel) - opt.MaxSourcePacks
		sel = sel[:opt.MaxSourcePacks]
	}
	res.Selected = sel
	res.PacksSelected = len(sel)
	var oldBytes, liveBytes, liveLogical int64
	var liveRecords int
	for _, u := range sel {
		oldBytes += u.Size
		if u.fullyDead() {
			res.PacksFullyDead++
			continue
		}
		res.PacksRewritten++
		liveRecords += u.LiveRecords
		liveBytes += u.LiveBytes
		liveLogical += u.LiveLogicalBytes
	}

	if opt.DryRun {
		if liveRecords > 0 {
			res.RecordsCopied, res.BytesRead = liveRecords, liveLogical
			res.BytesWritten = liveBytes + int64(liveRecords)*s.newPackRecordBytes() + packFixedBytes
			res.PacksWritten = int((res.BytesWritten + opt.TargetBytes - 1) / opt.TargetBytes)
			res.BytesWritten += int64(res.PacksWritten-1) * packFixedBytes
		}
		res.PacksDeleted, res.BytesDeleted = len(sel), oldBytes
		res.BytesReclaimed = oldBytes - res.BytesWritten
		return res, nil
	}
	return res, errors.New("unexpected non-dry stage")
}

func TestMA1303SharedDryRunUsage(t *testing.T) {
	g1CDCSpecific(t, "layout")
	saved := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = saved })
	for _, lane := range []string{"loose", "packed-pruned", "mixed", "many-packs"} {
		t.Run(lane, func(t *testing.T) {
			n := 80
			if lane == "many-packs" {
				n = 320
			}
			keys := make([]string, n)
			for i := range keys {
				keys[i] = fmt.Sprintf("scope-%02d/root-%04d", i%4, i)
			}
			root, s := pruneFixture(t, keys, 4)
			s.sealSegments()
			mustOK(t, s.Close())
			if lane != "loose" {
				size := int64(512 << 10)
				if lane == "many-packs" {
					size = 8 << 10
				}
				c, e := compactStore(root, compactOptions{Tier: tierCold, TargetBytes: size, MinBytes: 1, PackSmall: true})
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
				for arm := range 3 {
					mode := (pair + arm) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var gc GCResult
					var rep RepackResult
					for j := 0; j < 8; j++ {
						var rr reachabilityResult
						var inventory []packUsage
						var err error
						if mode == 0 {
							gc, err = s.gcOffline(false)
							mustOK(t, err)
							rr, err = s.reachabilityScan(false, nil)
							mustOK(t, err)
						} else {
							rr, err = s.reachabilityScan(false, nil)
							mustOK(t, err)
							if mode == 2 {
								inventory = s.packUsagesLive(rr.liveSet())
							}
							gc, err = s.ma1303CollectReadOnly(rr, inventory)
							mustOK(t, err)
						}
						if mode == 2 {
							rep, err = s.ma1303DryRepack(rr, opt, inventory)
						} else {
							rep, err = s.repack(rr, opt)
						}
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
					if lane == "many-packs" && rep.PackCount < 4 {
						t.Fatal("multi-pack control not exercised", rep.PackCount)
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
