package main

// Exact owner test helper declarations extracted from zeros3_b4_test.go.
import (
	"bytes"
	"testing"
)

func b4OpenMaint(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	return s
}

func b4Check(t *testing.T, s *Store, want map[string][]byte) {
	t.Helper()
	for k, v := range want {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, v) {
			t.Fatalf("%s: %v (len %d want %d)", k, err, len(got), len(v))
		}
	}
}

func b4Verify(t *testing.T, dir string, want map[string][]byte) {
	t.Helper()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	b4Check(t, s, want)
	res, err := s.Verify(true)
	mustOK(t, err)
	if !res.OK() {
		t.Fatalf("deep verify after maintenance: %+v", res.Issues)
	}
}

func b4Prune(t *testing.T, s *Store) {
	t.Helper()
	zero := 0
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
}
