package main

import (
	"crypto/sha256"
	"slices"
)

func ma1443StockContext(batch []compactCandidate, read func([32]byte) ([]byte, error), comp *packCompressor) *packDict {
	small := make([]compactCandidate, 0, len(batch))
	for _, c := range batch {
		if c.size > 0 && c.size <= packPresetMaxRecord {
			small = append(small, c)
		}
	}
	if len(small) < smallContextMinRecords {
		return nil
	}
	// Split by digest, not position: batches interleave kinds (a chunk, its manifest).
	train, held := make([]compactCandidate, 0, len(small)/2+1), make([]compactCandidate, 0, len(small)/2+1)
	for _, c := range small {
		if c.sum[31]&1 == 0 {
			train = append(train, c)
		} else {
			held = append(held, c)
		}
	}
	sample := func(from []compactCandidate, k int) [][]byte {
		k = min(k, len(from))
		out := make([][]byte, 0, k)
		for i := range k {
			if data, err := read(from[i*len(from)/k].sum); err == nil {
				out = append(out, data)
			}
		}
		return out
	}
	data := coverPackDict(sample(train, smallContextSample), smallContextBytes)
	if data == nil {
		return nil
	}
	copied := append([]byte(packDictCopyMagic), data...)
	d := &packDict{sha: sha256.Sum256(data), copySHA: sha256.Sum256(copied), data: data}
	if slices.ContainsFunc(batch, func(c compactCandidate) bool { return c.sum == d.sha || c.sum == d.copySHA }) {
		return nil // a pack names each digest once
	}
	plains := sample(held, smallContextPrice)
	comp.blk = d
	saved := 0
	for _, p := range plains {
		incumbent, _ := comp.encodeIndependent(p)
		if offered := comp.encodePreset(p, len(incumbent)); offered != nil {
			saved += len(incumbent) - len(offered)
		}
	}
	comp.blk = nil
	// The held-out records are an unbiased sample of the batch's small records;
	// the estimate must repay both stored copies with a quarter to spare.
	cost := int64(len(data) + len(copied) + 2*packRecordBytes)
	if len(plains) == 0 || int64(saved)*int64(len(small))*4 <= 5*cost*int64(len(plains)) {
		return nil
	}
	return d
}
func ma1443IndexContext(batch []compactCandidate, read func([32]byte) ([]byte, error), comp *packCompressor) *packDict {
	// Count rows without copying them. Sample the same indices from each
	// digest partition in the same input order, using at most 256/512 reads.
	var count [2]int
	for i := range batch {
		c := &batch[i]
		if c.size > 0 && c.size <= packPresetMaxRecord {
			count[c.sum[31]&1]++
		}
	}
	total := count[0] + count[1]
	if total < smallContextMinRecords {
		return nil
	}
	sample := func(parity byte, k int) [][]byte {
		all := count[parity]
		k = min(all, k)
		if k == 0 {
			return nil
		}
		out := make([][]byte, 0, k)
		row, pick := 0, 0
		for i := range batch {
			c := &batch[i]
			if c.size <= 0 || c.size > packPresetMaxRecord || c.sum[31]&1 != parity {
				continue
			}
			if row == pick*all/k {
				if data, err := read(c.sum); err == nil {
					out = append(out, data)
				}
				pick++
				if pick == k {
					break
				}
			}
			row++
		}
		return out
	}
	data := coverPackDict(sample(0, smallContextSample), smallContextBytes)
	if data == nil {
		return nil
	}
	copied := append([]byte(packDictCopyMagic), data...)
	d := &packDict{sha: sha256.Sum256(data), copySHA: sha256.Sum256(copied), data: data}
	if slices.ContainsFunc(batch, func(c compactCandidate) bool { return c.sum == d.sha || c.sum == d.copySHA }) {
		return nil // a pack names each digest once
	}
	plains := sample(1, smallContextPrice)
	comp.blk = d
	saved := 0
	for _, p := range plains {
		incumbent, _ := comp.encodeIndependent(p)
		if offered := comp.encodePreset(p, len(incumbent)); offered != nil {
			saved += len(incumbent) - len(offered)
		}
	}
	comp.blk = nil
	// The held-out records are an unbiased sample of the batch's small records;
	// the estimate must repay both stored copies with a quarter to spare.
	cost := int64(len(data) + len(copied) + 2*packRecordBytes)
	if len(plains) == 0 || int64(saved)*int64(total)*4 <= 5*cost*int64(len(plains)) {
		return nil
	}
	return d
}
