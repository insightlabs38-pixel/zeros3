//go:build df29bench && df25bench && b6bench && b5locality && b1rangeexperiment

package main

// DF29 delta-frame panel (not a regression test): the DF25 families and harness, with DF29's LZRC frames
// (xd envelope v4) against the same default policy without them (noLZRCFrames). Environment as DF25
// (ZEROS3_B6_FX, ZEROS3_B6_CORPUS, ZEROS3_B6_OUT, ZEROS3_B6_FAMILIES, ZEROS3_B6_LANES).
// See testing-harnesses/deep-frontier/DF29.

import (
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func df29Lanes() []b6Lane {
	run := func(prof string, noLZRC bool) func(context.Context, *Store) (any, error) {
		return func(ctx context.Context, s *Store) (any, error) {
			p := OptimizePolicy{Profile: prof}
			p.Apply, p.noLZRCFrames = true, noLZRC
			return s.AuthorityOptimize(ctx, p)
		}
	}
	lanes := []b6Lane{{"cdc", nil, ""}}
	for _, prof := range []string{"mixed", "archive"} {
		lanes = append(lanes,
			b6Lane{"d25-" + prof, run(prof, true), ""}, // the DF25-DF28 default: DEFLATE frames only
			b6Lane{"def-" + prof, run(prof, false), ""})
	}
	return lanes
}

func df29Campaign(t *testing.T, test func(*testing.T)) {
	b6FamilySet, b6LaneSet = df25Families, df29Lanes
	defer func() { b6FamilySet, b6LaneSet = b6Families, b6Lanes }()
	test(t)
}

func TestDF29Build(t *testing.T) { df29Campaign(t, TestB6Build) }
func TestDF29Lanes(t *testing.T) { df29Campaign(t, TestB6Lanes) }

// TestDF29Signed is DF25's signed cold-read panel over the DF29 lanes, with four times the samples
// (96 x 4 KiB, 48 x 64 KiB, 24 x 1 MiB, 12 whole per family and lane).
func TestDF29Signed(t *testing.T) { df25SignedReads(t, df29Lanes, 4) }

// TestDF29ReadProfile reads one object whole DF29_N times (read caches purged each time) from a store:
// DF29_READ=<store dir>:<bucket>/<key>. Run with -test.cpuprofile to attribute replay cost.
func TestDF29ReadProfile(t *testing.T) {
	spec := os.Getenv("DF29_READ")
	if spec == "" {
		t.Skip("DF29_READ not set")
	}
	dir, obj, _ := strings.Cut(spec, ":")
	bucket, key, _ := strings.Cut(obj, "/")
	n, _ := strconv.Atoi(os.Getenv("DF29_N"))
	s, done := b6Open(t, dir)
	defer done()
	_, man := repManifestOf(t, s, bucket, key)
	var lat []time.Duration
	for range max(n, 1) {
		b5Purge(s)
		t0 := time.Now()
		got := repReadAll(t, s, man, byteRange{0, man.TotalLength - 1})
		lat = append(lat, time.Since(t0))
		if int64(len(got)) != man.TotalLength {
			t.Fatal("short read")
		}
	}
	slices.Sort(lat)
	t.Logf("%s: n=%d p50 %v min %v max %v", spec, len(lat), lat[len(lat)/2], lat[0], lat[len(lat)-1])
}
