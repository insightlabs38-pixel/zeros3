package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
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

// Test-only alternative to the exact dense leaf level. Preserve existing upper
// levels and verified row edit machinery; never modify source or the wire.
type projectionSparse4034 struct {
	tree   *projectionTree
	bottom map[int][32]byte
}

func sparseFrom4034(t *projectionTree) *projectionSparse4034 {
	m := make(map[int][32]byte, len(t.leaves))
	for id := range t.leaves {
		m[id] = t.levels[namespaceProjectionDepth][id]
	}
	t.levels[namespaceProjectionDepth] = nil
	return &projectionSparse4034{t, m}
}
func (s *projectionSparse4034) fold(leaves map[int][]projectionRow, commit bool) [32]byte {
	t := s.tree
	if len(leaves) == 0 {
		return t.root()
	}
	lvl := namespaceProjectionDepth
	changed := make(map[int][32]byte, len(leaves))
	for id, rows := range leaves {
		changed[id] = projectionLeaf(rows)
		if commit {
			if len(rows) > 0 {
				t.leaves[id] = rows
			} else {
				delete(t.leaves, id)
			}
		}
	}
	for {
		if commit {
			for id, sum := range changed {
				if lvl == namespaceProjectionDepth {
					if sum == ([32]byte{}) {
						delete(s.bottom, id)
					} else {
						s.bottom[id] = sum
					}
				} else {
					t.levels[lvl][id] = sum
				}
			}
		}
		if lvl == 0 {
			return changed[0]
		}
		parents := make(map[int][32]byte, len(changed)/namespaceProjectionWidth+1)
		for id := range changed {
			parent := id / namespaceProjectionWidth
			if _, done := parents[parent]; done {
				continue
			}
			start := parent * namespaceProjectionWidth
			var children [namespaceProjectionWidth][32]byte
			if lvl == namespaceProjectionDepth {
				for i := range children {
					children[i] = s.bottom[start+i]
				}
			} else {
				children = *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])
			}
			for i := range children {
				if h, ok := changed[start+i]; ok {
					children[i] = h
				}
			}
			parents[parent] = projectionBranch(lvl-1, &children)
		}
		changed = parents
		lvl--
	}
}
func (s *projectionSparse4034) compact() {
	m := make(map[int][32]byte, len(s.bottom))
	for k, v := range s.bottom {
		m[k] = v
	}
	s.bottom = m
}
func TestBacklogNativeProjectionSparseScope4034(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS4034_SOURCE")
	boundary := sha256.Sum256([]byte("dots-local-projection-occupancy-v1"))
	var rows []projectionRow
	must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if filepath.Ext(p) != ".go" && filepath.Ext(p) != ".s" {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		key, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		rows = append(rows, newProjectionRow(boundary, filepath.ToSlash(key), sha256.Sum256(b)))
		return nil
	}))
	slices.SortFunc(rows, func(a, b projectionRow) int { return strings.Compare(a.key, b.key) })
	var receipt struct {
		TotalRows int
		Cases     []struct {
			Cohort, Root         string
			Rows, OccupiedLeaves int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4033/out/result.json")
	must(e)
	must(json.Unmarshal(b, &receipt))
	if len(rows) != receipt.TotalRows {
		t.Fatal("actual corpus count")
	}
	d, e := newProjectionTree(boundary, rows)
	must(e)
	a, e := newProjectionTree(boundary, rows)
	must(e)
	s := sparseFrom4034(a)
	compare := func(want string, expected int) {
		t.Helper()
		if d.root() != s.tree.root() || fmt.Sprintf("%x", d.root()) != want || len(s.bottom) != expected || d.rows != s.tree.rows {
			t.Fatal("root/count exact", d.rows, want)
		}
		for i, l := range d.levels {
			for j, h := range l {
				if i == namespaceProjectionDepth {
					if h != s.bottom[j] {
						t.Fatal("leaf digest", j)
					}
				} else if h != s.tree.levels[i][j] {
					t.Fatal("ancestor digest", i, j)
				}
			}
		}
		if len(d.leaves) != len(s.tree.leaves) {
			t.Fatal("leaf rows")
		}
	}
	compare(receipt.Cases[0].Root, receipt.Cases[0].OccupiedLeaves)
	prev := len(rows)
	for _, q := range receipt.Cases[6:] {
		n := q.Rows
		var edits []projectionEdit
		if n < prev {
			for _, r := range rows[n:prev] {
				edits = append(edits, projectionEdit{key: r.key, remove: true})
			}
		} else {
			for _, r := range rows[prev:n] {
				edits = append(edits, projectionEdit{key: r.key, sum: r.sum})
			}
		}
		dl, ds, dn, e := d.affected(edits)
		must(e)
		sl, ss, sn, e := s.tree.affected(edits)
		must(e)
		if dn != sn || !bytes.Equal(ds, ss) {
			t.Fatal("edit statuses")
		}
		start := time.Now()
		dry := d.fold(dl, false)
		denseTime := time.Since(start)
		start = time.Now()
		dryS := s.fold(sl, false)
		sparseTime := time.Since(start)
		if dry != dryS || d.root() != s.tree.root() {
			t.Fatal("dry proof")
		}
		mustRoot := d.fold(dl, true)
		if s.fold(sl, true) != mustRoot {
			t.Fatal("commit proof")
		}
		d.rows = dn
		s.tree.rows = sn
		compare(q.Root, q.OccupiedLeaves)
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		start = time.Now()
		s.compact()
		trimTime := time.Since(start)
		runtime.GC()
		runtime.ReadMemStats(&after)
		compare(q.Root, q.OccupiedLeaves)
		t.Logf("actual controlled scope rows=%d edits=%d occupied=%d denseLeafBytes=%d sparseDigestLowerBound=%d denseDry=%s sparseDry=%s compact=%s processHeapBefore=%d processHeapAfter=%d", n, len(edits), len(s.bottom), len(d.levels[namespaceProjectionDepth])*32, len(s.bottom)*40, denseTime, sparseTime, trimTime, before.HeapAlloc, after.HeapAlloc)
		prev = n
	}
	runtime.KeepAlive(d)
	runtime.KeepAlive(s)
}
