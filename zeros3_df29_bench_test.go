//go:build df29bench && df25bench && b6bench && b5locality && b1rangeexperiment

package main

// DF29 delta-frame panel (not a regression test): the DF25 families and harness, with DF29's LZRC frames
// (xd envelope v4) against the same default policy without them (noLZRCFrames). Environment as DF25
// (ZEROS3_B6_FX, ZEROS3_B6_CORPUS, ZEROS3_B6_OUT, ZEROS3_B6_FAMILIES, ZEROS3_B6_LANES).
// See testing-harnesses/deep-frontier/DF29.

import (
	"context"
	"testing"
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
