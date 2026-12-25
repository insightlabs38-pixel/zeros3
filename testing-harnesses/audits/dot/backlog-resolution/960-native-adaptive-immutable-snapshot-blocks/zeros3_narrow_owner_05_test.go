package main

// Exact owner test helper declarations extracted from zeros3_df48_test.go.
import (
	"testing"
)

func df48Store(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	return s, dir
}
