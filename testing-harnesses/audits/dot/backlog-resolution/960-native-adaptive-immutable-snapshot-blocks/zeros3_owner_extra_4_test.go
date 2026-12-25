package main

import (
	"sync/atomic"
	"testing"
)

// Exact owner source helpers 6d04d735d9716e02a4ab1e7d793e5759c43fc4a0, e82db10dbb119169462438b3bfbfb34e5cf8157e.
func b4OpenMaint(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	return s
}

var g1Exempt atomic.Bool

func g1CDCSpecific(t *testing.T, class string) {
	if authCommitHook == nil {
		return
	}
	g1Exempt.Store(true)
	t.Cleanup(func() { g1Exempt.Store(false) })
}
