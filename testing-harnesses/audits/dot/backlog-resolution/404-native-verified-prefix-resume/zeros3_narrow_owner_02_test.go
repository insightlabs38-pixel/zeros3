package main

// Exact owner test helper declarations extracted from zeros3_authority_test.go.
import (
	"sync/atomic"
	"io"
	"testing"
)

var _ = io.EOF

var g1Exempt atomic.Bool

func g1CDCSpecific(t *testing.T, class string) {
	if authCommitHook == nil {
		return
	}
	g1Exempt.Store(true)
	t.Cleanup(func() { g1Exempt.Store(false) })
}
