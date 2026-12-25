package main

// Exact owner test helper declarations extracted from zeros3_df35_test.go.
import (
	"os"
	"crypto/sha256"
)

func df35Batch(recs [][]byte) ([]compactCandidate, func([32]byte) ([]byte, error)) {
	m := map[[32]byte][]byte{}
	var batch []compactCandidate
	for _, d := range recs {
		sum := sha256.Sum256(d)
		if _, dup := m[sum]; dup {
			continue
		}
		m[sum] = d
		batch = append(batch, compactCandidate{sum: sum, size: int64(len(d))})
	}
	return batch, func(sum [32]byte) ([]byte, error) {
		if d, ok := m[sum]; ok {
			return d, nil
		}
		return nil, os.ErrNotExist
	}
}
