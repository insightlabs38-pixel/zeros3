//go:build race

package main

// testRace reports a race-detector build. Timing bounds that assume uninstrumented speed get a race-specific
// bound there, and only there; exactness and progress assertions are the same in both builds.
const testRace = true
