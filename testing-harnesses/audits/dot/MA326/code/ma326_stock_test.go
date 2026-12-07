package main

import (
	"fmt"
	"os"
)

func ma326SyncStock(cfg syncClientConfig) (syncStats, error) {
	before, err := os.Stat(cfg.LocalPath)
	if err != nil {
		return syncStats{}, fmt.Errorf("sync: %w", err)
	}

	discovery, derr := discoverZeroS3Sync(cfg)
	if derr != nil {
		if cfg.Out != nil {
			fmt.Fprintf(cfg.Out, "zeros3 sync: delta sync unavailable (%v); falling back to a full PutObject\n", derr)
		}
		return doPlainPutFallback(cfg)
	}

	exists, etag, herr := headSyncDestination(cfg)
	if herr != nil {
		return syncStats{}, fmt.Errorf("sync: %w", herr)
	}

	chunks, total, serr := scanLocalFileStock321(cfg.LocalPath)
	if serr != nil {
		return syncStats{}, fmt.Errorf("sync: scanning local file: %w", serr)
	}
	plan := buildSyncPlanStock322(chunks, total)

	missing, nerr := negotiateSyncMissing(cfg, discovery, plan.unique)
	if nerr != nil {
		return syncStats{}, fmt.Errorf("sync: %w", nerr)
	}

	uploadedBytes, uerr := ma326TransferStock(cfg, discovery, plan, missing)
	if uerr != nil {
		return syncStats{}, fmt.Errorf("sync: %w", uerr)
	}

	// syncTestHookBeforeMutationCheck is nil (a no-op) in every real code
	// path, exactly like testHook (section: test-only failure injection
	// seam, above) -- only zeros3_test.go ever assigns it, to
	// deterministically mutate the local file between upload and the
	// mutation check below without a timing-dependent race.
	if syncTestHookBeforeMutationCheck != nil {
		syncTestHookBeforeMutationCheck(cfg)
	}

	// B3: local mutation detection. A practical, honestly-documented,
	// stdlib-only guarantee -- comparing size+modification time observed
	// before scanning against a fresh stat taken immediately before
	// commit -- not a filesystem snapshot: an in-place rewrite that
	// happens to preserve both size and mtime exactly is not detected.
	// See STATUS.md.
	after, aerr := os.Stat(cfg.LocalPath)
	if aerr != nil {
		return syncStats{}, fmt.Errorf("%w: %v", errSyncLocalMutation, aerr)
	}
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		return syncStats{}, errSyncLocalMutation
	}

	pre := syncPrecondition{expectAbsent: !exists, expectedETag: etag}
	if _, cerr := commitSyncObject(cfg, plan, pre); cerr != nil {
		return syncStats{}, fmt.Errorf("sync: %w", cerr)
	}

	missingOccur := 0
	for _, c := range plan.ordered {
		if missing[c.SHA256] {
			missingOccur++
		}
	}
	stats := syncStats{
		LogicalBytes:         total,
		TotalChunks:          len(plan.ordered),
		MissingChunkOccur:    missingOccur,
		ChunksReused:         len(plan.ordered) - missingOccur,
		UniqueChunksUploaded: len(missing),
		UploadedBytes:        uploadedBytes,
		BytesAvoided:         total - uploadedBytes,
	}
	if cfg.Out != nil {
		printSyncStats(cfg.Out, stats)
	}
	return stats, nil
}
func ma326TransferStock(cfg syncClientConfig, discovery syncDiscoveryResponse, plan syncPlan, missing map[string]bool) (int64, error) {
	if caps, ok := bulkCapsOf(discovery); ok {
		return ma323BulkStock(cfg, bulkPolicyFor(caps), plan, missing)
	}
	return ma323UploadStock(cfg, plan, missing)
}
