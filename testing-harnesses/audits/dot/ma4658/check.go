package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func removalPlan4658(root string, keep func(string) bool) ([]string, error) {
	var remove []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil || path == root {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		if keep(rel) {
			return nil
		}
		remove = append(remove, rel)
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	return remove, err
}

func mapKeep4658(paths []string) func(string) bool {
	m := map[string]bool{restoreProgressName: true}
	for _, p := range paths {
		m[strings.Clone(p)] = true
	}
	return func(p string) bool { return m[p] }
}
func orderedKeep4658(paths []string) func(string) bool {
	var owned []string
	for _, p := range paths {
		owned = append(owned, strings.Clone(p))
	}
	cursor := 0
	return func(p string) bool {
		if p == restoreProgressName {
			return true
		}
		for cursor < len(owned) && backupPathCompare(owned[cursor], p) < 0 {
			cursor++
		}
		return cursor < len(owned) && owned[cursor] == p
	}
}

func TestMA4658InterruptedCleanupPlan(t *testing.T) {
	root := t.TempDir()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	write := func(rel string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		must(os.MkdirAll(filepath.Dir(path), 0700))
		must(os.WriteFile(path, nil, 0600))
	}
	var paths []string
	mdir := map[string]bool{}
	for i := 0; i < 64; i++ {
		dir := fmt.Sprintf("t/%04x", i)
		paths = append(paths, dir)
		mdir[dir] = true
		for j := 0; j < 128; j++ {
			p := fmt.Sprintf("%s/%04x", dir, j)
			paths = append(paths, p)
			if j%19 != 0 {
				write(p)
			} // desired but not yet on disk is not a cleanup action
			if j%23 == 3 {
				write(p + "-orphan/source")
			}
		}
	}
	paths = append(paths, "t", "ghost/child/declared", "p", "p/data", "p.data")
	mdir["t"] = true
	mdir["p"] = true
	write("p/data")
	write("p.data")
	write("ghost/child/declared") // deliberately omitted parent keeps old skip behavior
	write("x\\old/data")
	write("extra.legacy")
	write(restoreProgressName)
	slices.SortFunc(paths, backupPathCompare)
	var raw bytes.Buffer
	raw.WriteString(backupInventoryHeader)
	empty := sha256.Sum256(nil)
	for _, p := range paths {
		if mdir[p] {
			fmt.Fprintf(&raw, "dir 0 %s\n", p)
		} else {
			fmt.Fprintf(&raw, "%x 0 %s\n", empty, p)
		}
	}
	wire := filepath.Join(t.TempDir(), "inventory")
	must(os.WriteFile(wire, raw.Bytes(), 0600))
	var names []string
	sha, n, e := readBackupInventory(wire, func(l backupInventoryLine) error { names = append(names, l.path); return nil })
	must(e)
	if sha != sha256.Sum256(raw.Bytes()) || n != int64(raw.Len()) || !slices.Equal(paths, names) {
		t.Fatal("native inventory input changed")
	}
	f := [2]func([]string) func(string) bool{mapKeep4658, orderedKeep4658}
	want, e := removalPlan4658(root, f[0](names))
	must(e)
	if len(want) < 100 || !slices.Contains(want, "ghost") || slices.Contains(want, "ghost/child/declared") ||
		slices.Contains(want, restoreProgressName) || slices.Contains(want, "p") || slices.Contains(want, "p.data") {
		t.Fatal("weak fixture or unexpected stock cleanup", len(want))
	}
	for round := 0; round < 4; round++ {
		for j := 0; j < 2; j++ {
			k := (j + round) % 2
			var a, b, c runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			keep := f[k](names)
			build := time.Since(start)
			runtime.ReadMemStats(&b)
			start = time.Now()
			got, e := removalPlan4658(root, keep)
			walk := time.Since(start)
			runtime.ReadMemStats(&c)
			must(e)
			if !slices.Equal(got, want) {
				t.Fatal("different ordered cleanup/skip plan", k, len(got), len(want))
			}
			for _, p := range []string{"ghost/child/declared", "p.data", restoreProgressName} {
				_, e = os.Stat(filepath.Join(root, p))
				must(e)
			}
			t.Logf("MA4658 arm=%d round=%d inventory=%d remove=%d build_alloc=%d walk_alloc=%d build_us=%d walk_us=%d", k, round, len(names), len(want), b.TotalAlloc-a.TotalAlloc, c.TotalAlloc-b.TotalAlloc, build.Microseconds(), walk.Microseconds())
		}
	}
}
