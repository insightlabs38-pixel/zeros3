package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeSparseProjectionBuildHoldout4063(t *testing.T) {
	root := os.Getenv("ZS4044_SOURCE")
	boundary := sha256.Sum256([]byte("projection-build-actual-4044"))
	var rows []projectionRow
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if filepath.Ext(p) != ".go" && filepath.Ext(p) != ".s" {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		k, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		rows = append(rows, newProjectionRow(boundary, filepath.ToSlash(k), sha256.Sum256(b)))
		return nil
	}))
	slices.SortFunc(rows, func(a, b projectionRow) int { return strings.Compare(a.key, b.key) })
	if len(rows) != 8705 {
		t.Fatal("actual corpus")
	}
	compare := func(a, b *projectionTree) {
		t.Helper()
		if a.root() != b.root() || a.rows != b.rows || len(a.leaves) != len(b.leaves) {
			t.Fatal("root/count")
		}
		for i, x := range a.levels {
			if !slices.Equal(x, b.levels[i]) {
				t.Fatal("every digest", i)
			}
		}
	}
	for _, n := range []int{0, 16, 128, 256, 257, 512, 4096, 8705} {
		part := rows[:n]
		a, e := baselineProjectionBuild4044(boundary, part)
		must(e)
		b, e := newProjectionTree(boundary, part)
		must(e)
		compare(a, b)
		var old, newTimes []int64
		for round := 0; round < 12; round++ {
			for _, candidate := range []bool{round%2 == 0, round%2 != 0} {
				runtime.GC()
				priorGC := debug.SetGCPercent(-1)
				start := time.Now()
				var got *projectionTree
				if candidate {
					got, e = newProjectionTree(boundary, part)
					newTimes = append(newTimes, time.Since(start).Nanoseconds())
				} else {
					got, e = baselineProjectionBuild4044(boundary, part)
					old = append(old, time.Since(start).Nanoseconds())
				}
				debug.SetGCPercent(priorGC)
				must(e)
				if got.root() != a.root() {
					t.Fatal("timed exact root")
				}
			}
		}
		slices.Sort(old)
		slices.Sort(newTimes)
		t.Logf("actual rows=%d occupied=%d baselineNS=%d candidateNS=%d root=%x", n, len(b.leaves), old[len(old)/2], newTimes[len(newTimes)/2], b.root())
		// Existing exact edit/dry-commit proof after either construction.
		var edit []projectionEdit
		if n == 0 {
			edit = []projectionEdit{{key: rows[0].key, sum: rows[0].sum}}
		} else {
			edit = []projectionEdit{{key: rows[0].key, remove: true}}
		}
		al, as, an, e := a.affected(edit)
		must(e)
		bl, bs, bn, e := b.affected(edit)
		must(e)
		if !slices.Equal(as, bs) || an != bn || a.fold(al, false) != b.fold(bl, false) {
			t.Fatal("dry edit")
		}
		if a.fold(al, true) != b.fold(bl, true) {
			t.Fatal("committed edit")
		}
		a.rows = an
		b.rows = bn
		compare(a, b)
	}
	// Exact duplicate-key rejection under both paths, no semantic shortcut.
	if _, e := newProjectionTree(boundary, []projectionRow{rows[0], rows[0]}); e == nil {
		t.Fatal(fmt.Errorf("duplicate accepted"))
	}
}
