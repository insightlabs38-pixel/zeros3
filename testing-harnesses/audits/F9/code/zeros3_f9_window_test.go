//go:build f9win && df25bench

package main

// F9 windowed-path probe (audit harness): the DF25 lanes with the windowed single-base codec forced on objects
// above F9_WINDOW_MIN bytes (default 1 MiB) instead of 32 MiB, so a family that fits the XD envelope is coded the
// way an object above 32 MiB would be. Same env as TestDF25Lanes; use a separate ZEROS3_B6_FX.

import (
	"os"
	"strconv"
	"testing"
)

func TestF9WindowedLanes(t *testing.T) {
	n := int64(1 << 20)
	if v, err := strconv.ParseInt(os.Getenv("F9_WINDOW_MIN"), 10, 64); err == nil {
		n = v
	}
	old := authWindowMin
	authWindowMin = n
	defer func() { authWindowMin = old }()
	df25Campaign(t, TestB6Lanes)
}
