package main

// Exact owner test helper declarations extracted from zeros3_df142_test.go.
import (
	"testing"
)

func df142Move(t *testing.T, src, dst string) HandoffReport {
	t.Helper()
	rep, err := HandoffMove(src, dst, false)
	if err != nil {
		t.Fatalf("move %s to %s: %v", src, dst, err)
	}
	if rep.State != handoffOwner {
		t.Fatalf("move: %+v", rep)
	}
	return rep
}
