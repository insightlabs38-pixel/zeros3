package main

import "testing"

// df167OneObject makes offloads stage one object after the other.
func df167OneObject(t *testing.T) {
	old := remoteOffloadObjects
	remoteOffloadObjects = 1
	t.Cleanup(func() { remoteOffloadObjects = old })
}
