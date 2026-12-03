//go:build df25bench && b6bench && b5locality && b1rangeexperiment

package main

// DF25 structural panel (not a regression test): go test -tags df25bench,b6bench,b5locality,b1rangeexperiment.
// Environment as B6-B10 (ZEROS3_B6_FX, ZEROS3_B6_CORPUS = the make_inputs.py output, ZEROS3_B6_OUT,
// ZEROS3_B6_FAMILIES, ZEROS3_B6_LANES). See testing-harnesses/deep-frontier/DF25.

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

// df25Families: dev families tune the admission rule; holdout families are run once after it is frozen.
func df25Families(c string) []b6Family {
	hist := func(name, key, pat string, vs ...string) b6Family {
		f := b6Family{name: name}
		for _, v := range vs {
			f.puts = append(f.puts, b6Put{key, filepath.Join(c, fmt.Sprintf(pat, v))})
		}
		return f
	}
	ts := []string{"5.6.3", "5.7.3", "5.8.3", "5.9.3"}
	grep := []string{"3.8", "3.9", "3.10", "3.11"}
	mime := []string{"1.49.0", "1.50.0", "1.51.0", "1.52.0"}
	can := []string{"30001720", "30001750", "30001780", "30001800"}
	sed := []string{"4.6", "4.7", "4.8", "4.9"}
	v4 := []string{"0", "1", "2", "3"}
	return []b6Family{
		// dev
		hist("ts-js", "typescript.js", "df20/typescript-%s.js", ts...),
		hist("ts-tgz", "typescript.tgz", "df20/wire-typescript-%s.js", ts...),
		hist("grep-tar", "grep.tar", "df20/grep-%s.tar", grep...),
		hist("grep-txz", "grep.tar.xz", "df20/wire-grep-%s.tar", grep...),
		hist("mime-json", "mime.json", "df20/mime-db-%s.json", mime...),
		hist("mime-tgz", "mime.tgz", "df20/wire-mime-db-%s.json", mime...),
		hist("mime-sqlite", "mime.db", "sqlite/mime/v%s.db", v4...),
		hist("yq-elf", "yq", "yq/yq-%s", "4.44.1", "4.44.2", "4.44.3", "4.44.5"),
		hist("ctl-rnd", "r.bin", "rnd/r%s.bin", "0", "1", "2"),
		// holdout
		hist("can-json", "caniuse.json", "df20/caniuse-1.0.%s.json", can...),
		hist("can-tgz", "caniuse.tgz", "df20/wire-caniuse-1.0.%s.json", can...),
		hist("can-sqlite", "caniuse.db", "sqlite/caniuse/v%s.db", v4...),
		hist("sed-tar", "sed.tar", "df20/sed-%s.tar", sed...),
		hist("sed-txz", "sed.tar.xz", "df20/wire-sed-%s.tar", sed...),
		hist("bb-elf", "busybox", "bb/%s", "1.31.0-defconfig-multiarch-musl", "1.35.0-x86_64-linux-musl"),
	}
}

// df25Lanes: the optimizer as users get it (default policy, mixed and archive profiles) against the same
// policy with every structural candidate kind eligible (representations, canonical streams, deep streams,
// normalized executables).
func df25Lanes() []b6Lane {
	run := func(p OptimizePolicy, structural, exact bool) func(context.Context, *Store) (any, error) {
		return func(ctx context.Context, s *Store) (any, error) {
			p.Apply, p.noResidual = true, exact
			if structural {
				p.AllowDelta, p.AllowRep, p.Canonical, p.Splice, p.Executables = true, true, true, true, true
			}
			return s.AuthorityOptimize(ctx, p)
		}
	}
	lanes := []b6Lane{{"cdc", nil, ""}}
	for _, prof := range []string{"mixed", "archive"} {
		lanes = append(lanes,
			b6Lane{"ex-" + prof, run(OptimizePolicy{Profile: prof}, false, true), ""}, // exact copies only (DF25 ablation)
			b6Lane{"def-" + prof, run(OptimizePolicy{Profile: prof}, false, false), ""},
			b6Lane{"st-" + prof, run(OptimizePolicy{Profile: prof}, true, false), ""})
	}
	return lanes
}

func df25Campaign(t *testing.T, test func(*testing.T)) {
	b6FamilySet, b6LaneSet = df25Families, df25Lanes
	defer func() { b6FamilySet, b6LaneSet = b6Families, b6Lanes }()
	test(t)
}

func TestDF25Build(t *testing.T) { df25Campaign(t, TestB6Build) }
func TestDF25Lanes(t *testing.T) { df25Campaign(t, TestB6Lanes) }
func TestDF25Reads(t *testing.T) { df25Campaign(t, TestB6Reads) }
