package main

import "testing"

func TestMA3242BucketUnionPreserved(t *testing.T) {
	s := b3Store(t, t.TempDir(), true)
	ma3236Data(t, s, 24)
	// Artificial fixture inconsistency: the old bucket-count union
	// still had a witness in the visible object view.
	s.mu.Lock()
	delete(s.buckets, "b")
	s.mu.Unlock()
	got, e := s.computeStats(statsScope{bucket: "b"})
	mustOK(t, e)
	if got.BucketCount != 1 || got.CurrentObjectCount == 0 {
		t.Fatal("lost visible-row bucket witness", got.BucketCount, got.CurrentObjectCount)
	}
}
