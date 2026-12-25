package main

import "testing"

// Equivalent local test-harness adapter for the owner's testing.TB fatal check.
// Extracted owner test bodies and other reachable helper declarations are unchanged.
func mustOKTB(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
