package main

import (
	"sync/atomic"
	"testing"
)

var g1Exempt atomic.Bool

func g1CDCSpecific(t *testing.T, class string) {
	if authCommitHook == nil {
		return
	}
	g1Exempt.Store(true)
	t.Cleanup(func() { g1Exempt.Store(false) })
}
