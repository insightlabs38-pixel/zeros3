package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func ma323UploadStock(cfg syncClientConfig, plan syncPlan, missing map[string]bool) (uploadedBytes int64, err error) {
	workers, err := resolveTransferWorkers(cfg.Workers)
	if err != nil {
		return 0, err
	}

	items := make([]transferWork, 0, len(plan.unique))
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
				return putSyncChunk(ctx, cfg, d.SHA256, data)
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
func ma323BulkStock(cfg syncClientConfig, pol bulkPolicy, plan syncPlan, missing map[string]bool) (uploadedBytes int64, err error) {
	workers, err := resolveTransferWorkers(cfg.Workers)
	if err != nil {
		return 0, err
	}
	var want []syncChunkDescriptor
	for _, d := range plan.unique {
		if missing[d.SHA256] {
			want = append(want, d)
			uploadedBytes += d.Length
		}
	}
	var items []transferWork
	for _, batch := range planBulkBatches(want, pol) {
		items = append(items, transferWork{
			SHA256: batch[0].SHA256,
			Length: bulkDescriptorBytes(batch),
			Do: func(ctx context.Context) error {
				size := bulkFrameSize(bulkKindData, batch)
				release, err := bulkBudget.acquire(ctx, size)
				if err != nil {
					return err
				}
				defer release()
				f, err := os.Open(cfg.LocalPath)
				if err != nil {
					return fmt.Errorf("%w: re-reading chunks for upload: %v", errSyncLocalMutation, err)
				}
				defer f.Close()
				buf := getBulkFrame(size)
				defer putBulkFrame(buf)
				frame := appendBulkHeader(buf, bulkKindData, len(batch), bulkDescriptorBytes(batch))
				for _, d := range batch {
					sum, _, err := normalizedSyncDigest(d.SHA256, d.Length)
					if err != nil {
						return err
					}
					frame = appendBulkDesc(frame, sum, int(d.Length))
					at := len(frame)
					frame = frame[:at+int(d.Length)]
					if _, err := f.ReadAt(frame[at:], plan.offsetBySHA[d.SHA256]); err != nil {
						return fmt.Errorf("%w: re-reading chunk for upload: %v", errSyncLocalMutation, err)
					}
					if sha256.Sum256(frame[at:]) != sum {
						return fmt.Errorf("%w: chunk at offset %d no longer matches its scanned digest", errSyncLocalMutation, plan.offsetBySHA[d.SHA256])
					}
				}
				return uploadBulkFrame(ctx, cfg, frame)
			},
		})
	}
	if err := firstTransferError(runTransferWorkers(context.Background(), bulkWorkers(workers), items, true)); err != nil {
		return 0, err
	}
	return uploadedBytes, nil
}
