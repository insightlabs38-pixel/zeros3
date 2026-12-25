package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBacklogResume322PathCodec(t *testing.T) {
	r := rand.New(rand.NewPCG(322, 1109))
	names := []string{"aa", "a-b", "a", "bb", "B", "c_d", "d.e", "é", "中", "x", "00", "01"}
	for round := 0; round < 300; round++ {
		have := map[string]bool{restoreProgressName: true}
		inv := map[string]bool{}
		queries := map[string]bool{restoreProgressName: true}
		for i := 0; i < 256; i++ {
			p := fmt.Sprintf("%s/%s/%04d", names[r.IntN(len(names))], names[r.IntN(len(names))], r.IntN(256))
			queries[p] = true
			if r.IntN(3) != 0 {
				inv[p] = true
				have[p] = true
			}
		}
		for _, p := range []string{"a", "a-b", "a/x", "a/x/y", "a-b/z", "b", "zz-tail"} {
			queries[p] = true
			if r.IntN(2) == 0 {
				inv[p] = true
				have[p] = true
			}
		}
		paths := make([]string, 0, len(inv))
		for p := range inv {
			paths = append(paths, p)
		}
		slices.SortFunc(paths, backupPathCompare)
		s := &restorePathInventory{}
		for _, p := range paths {
			s.add(p)
		}
		all := make([]string, 0, len(queries))
		for p := range queries {
			all = append(all, p)
		}
		slices.SortFunc(all, backupPathCompare)
		for _, p := range all {
			got, e := s.has(p)
			if e != nil || got != have[p] {
				t.Fatal(round, p, got, have[p], e)
			}
		}
		if _, e := s.has(all[0]); e == nil {
			t.Fatal("invalid query order accepted")
		}
	}
}
