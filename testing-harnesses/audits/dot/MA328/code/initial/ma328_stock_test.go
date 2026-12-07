package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func ma328StockUpload(cfg syncClientConfig, plan syncPlan, missing map[string]bool) (uploadedBytes int64, err error) {
	workers, err := resolveTransferWorkers(cfg.Workers)
	if err != nil {
		return 0, err
	}

	if len(missing) == 0 {
		return 0, nil
	}
	items := make([]transferWork, 0, min(len(plan.unique), len(missing)))
	for _, d := range plan.unique {
		if !missing[d.SHA256] {
			continue
		}
		items = append(items, transferWork{
			SHA256: d.SHA256,
			Length: d.Length,
			Do: func(ctx context.Context) error {
				data, rerr := readSyncFileRange(cfg.LocalPath, plan.offsetBySHA[d.SHA256], d.Length)
				if rerr != nil {
					return fmt.Errorf("%w: re-reading chunk for upload: %v", errSyncLocalMutation, rerr)
				}
				sum := sha256.Sum256(data)
				if hex.EncodeToString(sum[:]) != d.SHA256 {
					return fmt.Errorf("%w: chunk at offset %d no longer matches its scanned digest", errSyncLocalMutation, plan.offsetBySHA[d.SHA256])
				}
				return putVerifiedSyncChunk327(ctx, cfg, d.SHA256, data, sum)
			},
		})
	}

	results := runTransferWorkers(context.Background(), workers, items, true)
	if err := firstTransferError(results); err != nil {
		return 0, err
	}

	// Every worker succeeded: sum Length over the exact same items just
	// transferred -- a pure function of plan/missing, independent of
	// completion order (B1.12), exactly like executeReplicationPlan's own
	// relayedBytes.
	for _, item := range items {
		uploadedBytes += item.Length
	}
	return uploadedBytes, nil
}
