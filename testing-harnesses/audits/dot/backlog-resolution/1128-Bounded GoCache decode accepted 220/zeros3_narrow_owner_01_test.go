package main

// Exact owner test helper declarations extracted from zeros3_df163_test.go.
import (
	"testing"
)

func df163Open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}
