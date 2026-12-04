package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func ma23StockPlan(chunks []syncLocalChunk, total int64) syncPlan {
	plan := syncPlan{ordered: chunks, offsetBySHA: make(map[string]int64, len(chunks)), logicalBytes: total}
	seen := make(map[string]bool, len(chunks))
	for _, c := range chunks {
		if seen[c.SHA256] {
			continue
		}
		seen[c.SHA256] = true
		plan.unique = append(plan.unique, syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length})
		plan.offsetBySHA[c.SHA256] = c.Offset
	}
	return plan
}
func ma23StockDesc(kind byte, descs []syncChunkDescriptor) ([]byte, error) {
	b := appendBulkHeader(make([]byte, 0, bulkFrameSize(kind, descs)), kind, len(descs), bulkDescriptorBytes(descs))
	for _, d := range descs {
		sum, _, err := normalizedSyncDigest(d.SHA256, d.Length)
		if err != nil {
			return nil, err
		}
		b = appendBulkDesc(b, sum, int(d.Length))
	}
	return b, nil
}
func ma23StockFetch(ctx context.Context, cfg syncClientConfig, descs []syncChunkDescriptor, emit func(i int, data []byte) error, keep *bytes.Buffer) error {
	req, err := ma23StockDesc(bulkKindFetch, descs)
	if err != nil {
		return err
	}
	resp, err := cfg.signAndDoStream(ctx, http.MethodPost, zeros3BulkFetchPath, req, map[string]string{"Content-Type": "application/octet-stream"})
	if err != nil {
		return fmt.Errorf("bulk fetch request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return bulkStatusError("bulk fetch", resp)
	}
	var body io.Reader = io.LimitReader(resp.Body, bulkFrameSize(bulkKindData, descs)+1)
	if keep != nil {
		body = io.TeeReader(body, keep)
	}
	br, err := newBulkReader(body, bulkKindData, bulkBatchLimits)
	if err != nil {
		return fmt.Errorf("bulk fetch response: %w", err)
	}
	if int(br.left) != len(descs) || br.total != uint64(bulkDescriptorBytes(descs)) {
		return bulkFramingError("bulk fetch response does not describe the requested %d chunks", len(descs))
	}
	scratch := make([]byte, maxSyncChunkBytes)
	for i, d := range descs {
		rec, err := br.next(scratch)
		if err != nil {
			if err == io.EOF {
				err = bulkFramingError("response ended after %d of %d chunks", i, len(descs))
			}
			return fmt.Errorf("bulk fetch response: %w", err)
		}
		if hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {
			return bulkFramingError("bulk fetch response record %d is not the requested chunk %s", i, d.SHA256)
		}
		if emit != nil {
			if err := emit(i, rec.payload); err != nil {
				return err
			}
		}
	}
	if err := br.finish(); err != nil {
		return fmt.Errorf("bulk fetch response: %w", err)
	}
	return nil
}
