//go:build df30bench && df25bench && b6bench && b5locality && b1rangeexperiment

package main

// DF30 delta panel (not a regression test): the DF25 families plus objects above the windowed threshold,
// with DF30's ZW3 windowed records and demoted residual copies against the same default policy without
// them (noWindowCoding, noDemote: the DF29 engine's output). Environment as DF25 (ZEROS3_B6_FX,
// ZEROS3_B6_CORPUS, ZEROS3_B6_OUT, ZEROS3_B6_FAMILIES, ZEROS3_B6_LANES).
// See testing-harnesses/deep-frontier/DF30.

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func df30Lanes() []b6Lane {
	run := func(prof string, df29, noNear bool) func(context.Context, *Store) (any, error) {
		return func(ctx context.Context, s *Store) (any, error) {
			p := OptimizePolicy{Profile: prof}
			p.Apply, p.noWindowCoding, p.noDemote, p.noNear = true, df29, df29, df29 || noNear
			return s.AuthorityOptimize(ctx, p)
		}
	}
	lanes := []b6Lane{{"cdc", nil, ""}}
	for _, prof := range []string{"mixed", "archive"} {
		lanes = append(lanes, b6Lane{"d29-" + prof, run(prof, true, false), ""}, b6Lane{"def-" + prof, run(prof, false, false), ""},
			b6Lane{"nn-" + prof, run(prof, false, true), ""}) // nn: DF30 without near seeds (frozen rules 1-4)
	}
	return lanes
}

// df30Families: DF25's families; kube-elf joined dev when its pairs were opened for the demotion rule;
// gosrc-tar (132 MB, streamed) and tf-elf (89 MB) are held out until the rule is frozen.
func df30Families(c string) []b6Family {
	hist := func(name, key, pat string, vs ...string) b6Family {
		f := b6Family{name: name}
		for _, v := range vs {
			f.puts = append(f.puts, b6Put{key, filepath.Join(c, fmt.Sprintf(pat, v))})
		}
		return f
	}
	return append(df25Families(c),
		hist("kube-elf", "kubectl", "kubectl/kubectl-%s", "1.31.0", "1.31.1", "1.31.2", "1.31.3"),
		hist("gosrc-tar", "go.src.tar", "gosrc/go%s.src.tar", "1.23.0", "1.23.1", "1.23.2", "1.23.3"),
		hist("tf-elf", "terraform", "tf/terraform-%s", "1.9.0", "1.9.1", "1.9.2", "1.9.3"))
}

func df30Campaign(t *testing.T, test func(*testing.T)) {
	b6FamilySet, b6LaneSet = df30Families, df30Lanes
	defer func() { b6FamilySet, b6LaneSet = b6Families, b6Lanes }()
	test(t)
}

func TestDF30Build(t *testing.T) { df30Campaign(t, TestB6Build) }
func TestDF30Lanes(t *testing.T) { df30Campaign(t, TestB6Lanes) }

// TestDF30Signed is DF25's signed cold-read panel over the DF30 lanes (4x DF25's samples).
func TestDF30Signed(t *testing.T) { df25SignedReads(t, df30Lanes, 4) }
