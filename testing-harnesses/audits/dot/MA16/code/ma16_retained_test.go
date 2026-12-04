package main

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
)

func TestMA16RetainedWindow(t *testing.T) {
	t.Setenv("ZEROS3_MAINT_WORKERS", "4")
	s := ma16Store(t)
	const n, size = 256, 65536
	batch := make([]compactCandidate, n)
	ids := make(map[[32]byte]int, n)
	for i := range batch {
		key := sha256.Sum256(ma16Data(i, size))
		batch[i] = compactCandidate{sum: key, size: size}
		ids[key] = i
	}
	reader := func(k [32]byte) ([]byte, error) {
		i, ok := ids[k]
		if !ok {
			return nil, fmt.Errorf("absent fixture digest")
		}
		return ma16Data(i, size), nil
	}
	skip := func(_ compactCandidate, e error) error { return e }
	c := newBlockCompressor(true, 0)
	runtime.GC()
	var before, paused runtime.MemStats
	runtime.ReadMemStats(&before)
	seen := false
	path, entries, err := s.stagePackWithin(tierHot, batch, reader, skip, c, -1, func() error {
		if !seen {
			seen = true
			// First fully prepared window, before starting the next one.
			runtime.GC()
			runtime.ReadMemStats(&paused)
		}
		return nil
	}, nil)
	if err != nil || len(entries) != n || !seen {
		t.Fatal(err, len(entries), seen)
	}
	if _, _, e := verifyPackFile(path); e != nil {
		t.Fatal(e)
	}
	t.Logf("RETAINED before=%d paused=%d delta=%d sourceWindow=%d", before.HeapAlloc, paused.HeapAlloc, int64(paused.HeapAlloc)-int64(before.HeapAlloc), stageWindowRecords*size)
}
