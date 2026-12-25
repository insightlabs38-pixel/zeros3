package main

import (
	"fmt"
	"path/filepath"
)

func (s *Store) computeStatsStock1011(sel statsScope) (StatsResult, error) {
	bucketSet := map[string]bool{}
	if err := s.statsCurrentBuckets(bucketSet); err != nil {
		return StatsResult{}, err
	}
	// A bucket can be visible with zero objects; make sure it still
	// counts toward bucket_count even though it contributes no
	// namespaceObject rows above.
	for _, name := range s.bucketNames() {
		bucketSet[name] = true
	}

	res := StatsResult{ScopeBucket: sel.bucket, ScopePrefix: sel.prefix, ScopeKey: sel.key}
	if sel.bucket == "" {
		res.BucketCount = len(bucketSet)
	} else if bucketSet[sel.bucket] {
		res.BucketCount = 1
	}

	// One scan serves both halves of stats: the live sets and, through the current
	// root callback, the per-object chunk accounting. Every current manifest is
	// read once (the serial version read each twice), from storage.
	type scopeFlags = uint8
	const flagIn, flagOut scopeFlags = 1, 2
	obsTbl := newDigestTable(1024)
	var obsFlags []scopeFlags
	var scanErr error
	rr, err := s.reachabilityScanOpts(reachOpts{dependencies: true, cur: func(bucket, key string, size int64, m *reachManifest, why string) {
		if m == nil {
			if scanErr == nil {
				scanErr = fmt.Errorf("stats: reading manifest for %s/%s: %w: %s", bucket, key, errManifestUnavailable, why)
			}
			return
		}
		inScope := sel.matches(bucket, key)
		if inScope {
			res.CurrentObjectCount++
			res.LogicalCurrentBytes += size
		}
		var prev int64
		for i := range m.ends {
			length := m.ends[i] - prev
			prev = m.ends[i]
			idx, isNew := obsTbl.add([32]byte(m.sums[i*32:i*32+32]), length)
			if isNew {
				obsFlags = append(obsFlags, 0)
			}
			if inScope {
				obsFlags[idx] |= flagIn
				res.LogicalChunkReferenceBytes += length
				res.LogicalChunkReferenceCount++
			} else {
				obsFlags[idx] |= flagOut
			}
		}
	}})
	if err != nil {
		return StatsResult{}, fmt.Errorf("stats: %w", err)
	}
	if scanErr != nil {
		return StatsResult{}, scanErr
	}

	count, bytes, err := s.statsHistoryTotals(sel)
	if err != nil {
		return StatsResult{}, err
	}
	res.HistoricalVersionCount, res.HistoricalVersionLogicalBytes = count, bytes
	for _, up := range s.snapshotUploads() {
		if !sel.matches(up.bucket, up.key) {
			continue
		}
		res.ActiveMultipartUploadCount++
		for _, p := range up.parts {
			res.ActiveMultipartLogicalBytes += p.size
		}
	}
	res.VersionCount = res.CurrentObjectCount + int(res.HistoricalVersionCount)
	res.LogicalVersionBytes = res.LogicalCurrentBytes + res.HistoricalVersionLogicalBytes

	for i, fl := range obsFlags {
		if fl&flagIn != 0 {
			length := obsTbl.lens[i]
			res.ScopeUniqueChunkBytes += length
			res.ScopeUniqueChunkCount++
			if fl&flagOut != 0 {
				res.ScopeSharedChunkBytes += length
			} else {
				res.ScopeExclusiveChunkBytes += length
			}
		}
	}

	if res.LogicalChunkReferenceBytes > 0 {
		res.DedupAvoidedBytes = res.LogicalChunkReferenceBytes - res.ScopeUniqueChunkBytes
		res.DedupReduction = float64(res.DedupAvoidedBytes) / float64(res.LogicalChunkReferenceBytes)
		res.UniqueToLogicalRatio = float64(res.ScopeUniqueChunkBytes) / float64(res.LogicalChunkReferenceBytes)
	}

	for _, length := range rr.tbl.lens {
		res.UniqueReachableChunkBytes += length
	}

	chunkScan, err := s.scanChunkFilesTbl(rr.tbl)
	if err != nil {
		return StatsResult{}, fmt.Errorf("stats: scanning chunks: %w", err)
	}
	manifestScan, err := s.scanManifestFiles(rr.ReferencedManifests)
	if err != nil {
		return StatsResult{}, fmt.Errorf("stats: scanning manifests: %w", err)
	}
	journalBytes, err := fileSizeOrZero(filepath.Join(s.root, "journal", "visibility.log"))
	if err != nil {
		return StatsResult{}, fmt.Errorf("stats: scanning journal: %w", err)
	}
	tmpBytes, err := s.tmpBytes()
	if err != nil {
		return StatsResult{}, fmt.Errorf("stats: scanning tmp: %w", err)
	}
	formatBytes, err := fileSizeOrZero(filepath.Join(s.root, "FORMAT.json"))
	if err != nil {
		return StatsResult{}, fmt.Errorf("stats: scanning FORMAT.json: %w", err)
	}

	res.PackSummary = summarizePacks(s.packUsagesLive(rr.liveSet()))
	s.fillSegmentSummary(&res.PackSummary)
	// Inline manifests are records of segments and packs: their bytes are manifest
	// bytes, not chunk payload. Only manifests a live root names can be told apart
	// from chunks; an unreferenced inline manifest counts as a dead record.
	// The 16-byte header of an open segment is attributed to them as well.
	inlineManifestBytes := int64(res.OpenSegments) * packHeaderSize
	pst := s.packSnap()
	for _, sha := range rr.ManifestSHA {
		if loc, ok := pst.lookup(sha); ok {
			inlineManifestBytes += int64(loc.stored) + pst.locEntry(sha, loc).recHdr()
		}
	}
	res.LooseChunkCount = chunkScan.totalCount
	res.LooseChunkFileBytes = chunkScan.totalBytes
	res.ChunkStoreFileBytes = chunkScan.totalBytes + res.PackFileBytes + res.OpenSegmentBytes - inlineManifestBytes
	res.ManifestFileBytes = manifestScan.totalBytes + inlineManifestBytes
	if st := s.journal.log.st.Load(); st != nil {
		res.JournalLogicalBytes = journalBytes
		res.JournalSealedBytes = allocatedSize(filepath.Join(s.root, "journal", journalSealDesc))
		for _, m := range st.desc.Segs {
			res.JournalSealedBytes += m.Size
		}
		journalBytes = allocatedBytes(filepath.Join(s.root, "journal", "visibility.log")) + res.JournalSealedBytes
	}
	res.JournalFileBytes = journalBytes
	res.TemporaryFileBytes = tmpBytes
	res.ActualStoreFileBytes = res.ChunkStoreFileBytes + res.ManifestFileBytes + journalBytes + tmpBytes + formatBytes
	// Every extra chunk/manifest byte here is exactly classified: it
	// belongs to a file whose digest/UUID is not in the reachable set
	// computed above, not a naive "store bytes minus unique bytes"
	// subtraction (STATS_SPEC.md's explicit warning against that
	// shortcut). Dead records inside a partly live pack are not counted:
	// only repack reclaims them (PackRepackReclaimBytes); packs with no
	// live record go with gc. tmp/ is always reclaimable: it is same-store
	// staging space only, never referenced by any committed manifest/journal
	// record (see STORAGE_MODEL.md's publication model).
	res.ReclaimableBytes = chunkScan.unreachableBytes + manifestScan.unreachableBytes + tmpBytes + res.PackWholeReclaimBytes

	res.RepresentationRootCount = rr.RepRoots
	res.RepresentationObjectCount = rr.RepObjects
	res.RepresentationComponentCount = rr.RepComponents
	res.RepresentationComponentLogicalBytes = rr.RepLogicalBytes
	res.RepresentationReachableChunkCount = rr.RepChunkCount
	res.RepresentationReachableChunkBytes = rr.RepChunkBytes
	res.RepresentationOrphanRootCount = len(rr.RepOrphanRoots)
	rootBytes, _ := s.repRootBytes()
	res.RepresentationMetadataFileBytes = rootBytes
	res.ActualStoreFileBytes += rootBytes
	res.ReclaimableBytes += s.repOrphanRootBytes(rr.RepOrphanRoots)

	if rr.AuthFiles > 0 || rr.AuthFaults > 0 {
		authority, err := s.authorityStorage(rr)
		if err != nil {
			return StatsResult{}, fmt.Errorf("stats: authority storage: %w", err)
		}
		res.Authority = &authority
		res.ActualStoreFileBytes += authority.RecordFileBytes
		res.ReclaimableBytes += authority.OrphanFileBytes
	}
	return res, nil
}
