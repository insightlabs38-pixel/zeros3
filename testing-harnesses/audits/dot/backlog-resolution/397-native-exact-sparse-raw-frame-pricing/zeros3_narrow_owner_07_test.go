package main

// Exact owner test helper declarations extracted from zeros3_df85_test.go.
import (
	"testing"
)

func df85Put(t *testing.T, s *Store, want map[string][]byte, k string, b []byte) {
	t.Helper()
	_, err := s.PutObject("b", k, b, "text/plain", nil)
	mustOK(t, err)
	want[k] = b
}
