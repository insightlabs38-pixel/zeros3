package main

// Exact owner test helper declarations extracted from zeros3_df124_test.go.
import (
	"testing"
	"time"
)

func df124FastRetry(t *testing.T) {
	old := peerRetryDelay
	peerRetryDelay = time.Millisecond
	t.Cleanup(func() { peerRetryDelay = old })
}
