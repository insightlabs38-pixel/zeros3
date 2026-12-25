package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu1191() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func exactProjection1191(t *testing.T, a, b *projectionTree) {
	t.Helper()
	if a.root() != b.root() {
		t.Fatal("root mismatch")
	}
	// Every fixed-position child digest matches the independently allocated dense oracle.
	for lvl := 1; lvl <= namespaceProjectionDepth; lvl++ {
		for id := 0; id < 1<<(4*(lvl-1)); id++ {
			got := a.projectionChildren(lvl, id)
			want := b.levels[lvl][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]
			if !slices.Equal(got[:], want) {
				t.Fatal("exact digest", lvl, id)
			}
		}
	}
	for _, width := range []int{4, 32} {
		for level := 0; level < namespaceProjectionDepth; level++ {
			ids := []int{0}
			last := 1<<(4*level) - 1
			if last > 0 {
				ids = append(ids, last)
			}
			raw, e := projectionQuery(&projectionCacheEntry{tree: a}, projectionBranchesRequest, projectionAppendIDs([]byte{byte(level), byte(width)}, ids))
			if e != nil {
				t.Fatal(e)
			}
			var expected []byte
			for _, id := range ids {
				for _, h := range b.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth] {
					expected = append(expected, h[:width]...)
				}
			}
			if !bytes.Equal(raw, expected) {
				t.Fatal("exact branch response")
			}
		}
	}
}
func TestBacklogProjectionSparse1191(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1191_ROOT")
	src := []string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "dex111-corpus/calendar-25.dex", "clr112-corpus/newtonsoft.json-13.0.4.dll", "ckshard700-native/base-qkv.safetensors", "pq245-study/fixtures/wide-1024-stats.parquet"}
	var sums [][32]byte
	for _, p := range src {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		d := sha256.Sum256(b)
		v, e := projectionIdentity(syncIdentity{sha: d, known: true, size: int64(len(b)), contentType: "application/octet-stream"})
		if e != nil {
			t.Fatal(e)
		}
		sums = append(sums, v)
		t.Logf("source1191 %s %x", p, d)
	}
	boundary := sha256.Sum256([]byte("local-owned-sparse-projection1191"))
	all := make([]projectionRow, 65536)
	for i := range all {
		all[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), sums[i%len(sums)])
	}
	for _, n := range []int{0, 64, 256, 512, 1024, 2048, 4096, 65536} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			oracle, e := newProjectionTreeDense1191(boundary, all[:n])
			if e != nil {
				t.Fatal(e)
			}
			for rot := 0; rot < 5; rot++ {
				for j := 0; j < 2; j++ {
					arm := (rot + j) % 2
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					cp, at := cpu1191(), time.Now()
					var got *projectionTree
					if arm == 0 {
						got, e = newProjectionTreeDense1191(boundary, all[:n])
					} else {
						got, e = newProjectionTree(boundary, all[:n])
					}
					elapsed, cycles := time.Since(at), cpu1191()-cp
					runtime.ReadMemStats(&m1)
					if e != nil {
						t.Fatal(e)
					}
					exactProjection1191(t, got, oracle)
					groups := 0
					for _, g := range got.leafGroups {
						if g != nil {
							groups++
						}
					}
					t.Logf("sparse1191 rows=%d rot=%d arm=%d leaves=%d sparse=%t groups=%d dense_leaf_len=%d cpu_ns=%d wall_ns=%d alloc=%d", n, rot, arm, len(got.leaves), got.leafGroups != nil, groups, len(got.levels[namespaceProjectionDepth]), cycles, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		})
	}
	// Actual native fold commit and dry proof through promotion, shrink below demote, and rebuilding.
	cur := 0
	tree, e := newProjectionTree(boundary, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, next := range []int{128, 2048, 4096, 1500, 768, 384, 1024, 4096, 0, 4096, 0} {
		var edits []projectionEdit
		if next > cur {
			for _, r := range all[cur:next] {
				edits = append(edits, projectionEdit{key: r.key, sum: r.sum})
			}
		} else {
			for _, r := range all[next:cur] {
				edits = append(edits, projectionEdit{key: r.key, remove: true})
			}
		}
		leaves, status, count, e := tree.affected(edits)
		if e != nil || count != next || len(status) != len(edits) {
			t.Fatal(e, count, next)
		}
		expected, e := newProjectionTreeDense1191(boundary, all[:next])
		if e != nil {
			t.Fatal(e)
		}
		before := tree.root()
		beforeSparse := tree.leafGroups != nil
		if tree.fold(leaves, false) != expected.root() || tree.root() != before || (tree.leafGroups != nil) != beforeSparse {
			t.Fatal("dry proof mutated tree")
		}
		if tree.fold(leaves, true) != expected.root() {
			t.Fatal("commit exact")
		}
		tree.rows = count
		exactProjection1191(t, tree, expected)
		groups := 0
		for _, g := range tree.leafGroups {
			if g != nil {
				groups++
			}
		}
		t.Logf("churn1191 from=%d to=%d prior_sparse=%t after_sparse=%t leaves=%d groups=%d root=%x", cur, next, beforeSparse, tree.leafGroups != nil, len(tree.leaves), groups, tree.root())
		cur = next
	}
}
func newProjectionTreeDense1191(boundary [32]byte, rows []projectionRow) (*projectionTree, error) {
	if len(rows) > namespaceProjectionRows {
		return nil, errProjectionUnavailable
	}
	t := &projectionTree{boundary: boundary, leaves: make(map[int][]projectionRow)}
	for _, row := range rows {
		n := projectionLeafNumber(t.boundary, row.key)
		t.leaves[n] = append(t.leaves[n], row)
	}
	for level := range t.levels {
		t.levels[level] = make([][32]byte, 1<<(4*level))
	}
	for n, entries := range t.leaves {
		slices.SortFunc(entries, func(a, b projectionRow) int { return cmp.Compare(a.key, b.key) })
		for i := 1; i < len(entries); i++ {
			if entries[i-1].key == entries[i].key {
				return nil, errProjectionProof
			}
		}
		t.levels[namespaceProjectionDepth][n] = projectionLeaf(entries)
	}
	for level := namespaceProjectionDepth - 1; level >= 0; level-- {
		down := t.levels[level+1]
		for n := range t.levels[level] {
			t.levels[level][n] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[n*namespaceProjectionWidth:]))
		}
	}
	t.rows = len(rows)
	return t, nil
}

func (t *projectionTree) foldStock1191(leaves map[int][]projectionRow, commit bool) [32]byte {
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
				t.levels[lvl][id] = sum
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
			children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])
			for i := range children {
				if s, ok := changed[start+i]; ok {
					children[i] = s
				}
			}
			parents[parent] = projectionBranch(lvl-1, &children)
		}
		changed = parents
		lvl--
	}
}
