package main

// Exact owner test helper declarations extracted from zeros3_b4_test.go.
import (
	"testing"
)

func b4OpenMaint(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	return s
}
