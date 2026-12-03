//go:build f15bench && df25bench && b6bench && b5locality && b1rangeexperiment

package main

// F15 panel lanes (not a regression test): the real engine (CDC store, then the DF25 default-policy
// optimizer lanes) on the F15 panel. Families come from the panel manifest written by
// code/fetch_panel.py: versioned families are put oldest first under one key (retained history),
// collections put one key per file. ZEROS3_B6_CORPUS = panel root, ZEROS3_B6_FX = lane stores.
// go test -tags f15bench,df25bench,b6bench,b5locality,b1rangeexperiment -run 'TestF15Build|TestF15Lanes'

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func f15Families(c string) []b6Family {
	f, err := os.Open(filepath.Join(c, "manifest.tsv"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var fams []b6Family
	idx := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Scan() // header
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		fam, kind, name := r[0], r[2], r[3]
		i, ok := idx[fam]
		if !ok {
			i = len(fams)
			idx[fam] = i
			fams = append(fams, b6Family{name: fam})
		}
		key := name
		if kind == "V" {
			key, _, _ = strings.Cut(name, "@")
		}
		fams[i].puts = append(fams[i].puts, b6Put{key, filepath.Join(c, fam, name)})
	}
	return fams
}

func f15Campaign(t *testing.T, test func(*testing.T)) {
	b6FamilySet, b6LaneSet = f15Families, df25Lanes
	defer func() { b6FamilySet, b6LaneSet = b6Families, b6Lanes }()
	test(t)
}

func TestF15Build(t *testing.T) { f15Campaign(t, TestB6Build) }
func TestF15Lanes(t *testing.T) { f15Campaign(t, TestB6Lanes) }
