package main

// Exact owner test helper declarations extracted from zeros3_df85_test.go.
import (
	"context"
	"testing"
)

func df85Put(t *testing.T, s *Store, want map[string][]byte, k string, b []byte) {
	t.Helper()
	_, err := s.PutObject("b", k, b, "text/plain", nil)
	mustOK(t, err)
	want[k] = b
}

func df85Pass(t *testing.T, s *Store, opt MaintOptions) MaintReport {
	t.Helper()
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	return rep
}
