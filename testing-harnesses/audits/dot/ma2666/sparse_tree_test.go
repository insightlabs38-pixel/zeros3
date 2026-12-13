package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func ma2666Rows(n int) []projectionRow {
	rows := make([]projectionRow, n)
	for i := range rows {
		key := fmt.Sprintf("archives/%02x/revision/%08d", i%255, i)
		rows[i] = newProjectionRow([32]byte{}, key, sha256.Sum256([]byte(key)))
	}
	return rows
}

func ma2666CheckBranches(t *testing.T, sparse *projectionTree, dense *ma2666DenseTree) {
	t.Helper()
	if sparse.root() != dense.root() {
		t.Fatal("projection root differs")
	}
	for l := 0; l < namespaceProjectionDepth; l++ {
		ids := make([]int, len(dense.levels[l]))
		for i := range ids {
			ids[i] = i
		}
		for _, width := range []int{4, 32} {
			req := binary.AppendUvarint(nil, uint64(l))
			req = binary.AppendUvarint(req, uint64(width))
			req = projectionAppendIDs(req, ids)
			got, err := projectionQuery(&projectionCacheEntry{tree: sparse}, projectionBranchesRequest, req)
			mustOK(t, err)
			var want []byte
			for _, h := range dense.levels[l+1] {
				want = append(want, h[:width]...)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("level %d width %d branch bytes differ", l, width)
			}
		}
	}
}

func TestMA2666SparseProjectionExactRootWireAndPromotion(t *testing.T) {
	for _, n := range []int{0, 12, 96, 511, 3000, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rows := ma2666Rows(n)
			dense, e := ma2666StockTree([32]byte{}, rows)
			mustOK(t, e)
			sparse, e := newProjectionTree([32]byte{}, rows)
			mustOK(t, e)
			ma2666CheckBranches(t, sparse, dense)
			// Delete the old rows, then insert a wide generation in one fold; dry
			// verification must leave the cache intact even if committing promotes.
			for step, keep := range []int{0, 8192, 32, 0} {
				next := ma2666Rows(keep)
				for i := range next {
					next[i].sum = sha256.Sum256([]byte(fmt.Sprintf("step-%d %s", step, next[i].key)))
					next[i] = newProjectionRow([32]byte{}, next[i].key, next[i].sum)
				}
				edits := make(map[string]projectionEdit)
				for _, r := range rows {
					edits[r.key] = projectionEdit{key: r.key, remove: true}
				}
				for _, r := range next {
					edits[r.key] = projectionEdit{key: r.key, sum: r.sum}
				}
				list := make([]projectionEdit, 0, len(edits))
				for _, v := range edits {
					list = append(list, v)
				}
				slices.SortFunc(list, func(a, b projectionEdit) int { return strings.Compare(a.key, b.key) })
				target, e := ma2666StockTree([32]byte{}, next)
				mustOK(t, e)
				affected, _, count, e := sparse.affected(list)
				mustOK(t, e)
				if count != len(next) || sparse.fold(affected, false) != target.root() {
					t.Fatal("dry proof differs")
				}
				ma2666CheckBranches(t, sparse, dense)
				if sparse.fold(affected, true) != target.root() {
					t.Fatal("committed proof differs")
				}
				sparse.rows = count
				ma2666CheckBranches(t, sparse, target)
				if step == 1 && sparse.levels[namespaceProjectionDepth].dense == nil {
					t.Fatal("wide generation failed to promote")
				}
				dense, rows = target, next
			}
		})
	}
}

var ma2666Any any

func BenchmarkMA2666Tree(b *testing.B) {
	for _, n := range []int{0, 12, 96, 512, 2048, 4096, 8192, 65536} {
		rows := ma2666Rows(n)
		dense, err := ma2666StockTree([32]byte{}, rows)
		if err != nil {
			b.Fatal(err)
		}
		candidate, err := newProjectionTree([32]byte{}, rows)
		if err != nil || candidate.root() != dense.root() {
			b.Fatal("construction identity difference", err)
		}
		stored := 0
		for _, l := range candidate.levels {
			stored += 32*len(l.dense) + 32*namespaceProjectionWidth*len(l.banks)
		}
		b.Run(fmt.Sprintf("%d/stock", n), func(b *testing.B) {
			b.ReportAllocs()
			b.ReportMetric(32*69905, "digest-bytes")
			for i := 0; i < b.N; i++ {
				x, e := ma2666StockTree([32]byte{}, rows)
				if e != nil {
					b.Fatal(e)
				}
				ma2666Any = x
			}
		})
		b.Run(fmt.Sprintf("%d/banked", n), func(b *testing.B) {
			b.ReportAllocs()
			b.ReportMetric(float64(stored), "digest-bytes")
			for i := 0; i < b.N; i++ {
				x, e := newProjectionTree([32]byte{}, rows)
				if e != nil {
					b.Fatal(e)
				}
				ma2666Any = x
			}
		})
	}
	ma2666BenchmarkDryAndBranch(b)
}

func ma2666StockBranches(t *ma2666DenseTree, query []byte) ([]byte, error) {
	r := binaryManifestReader{rest: query}
	level, width := r.count(namespaceProjectionDepth-1), r.count(32)
	if width != 4 && width != 32 {
		return nil, errProjectionProof
	}
	ids := projectionIDs(&r, len(t.levels[level]))
	out := make([]byte, 0, len(ids)*namespaceProjectionWidth*width)
	for _, id := range ids {
		for _, child := range t.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth] {
			out = append(out, child[:width]...)
		}
	}
	if err := projectionDone(&r); err != nil {
		return nil, err
	}
	return out, nil
}

func ma2666BenchmarkDryAndBranch(b *testing.B) {
	for _, n := range []int{96, 2048, 8192} {
		rows := ma2666Rows(n)
		dense, e := ma2666StockTree([32]byte{}, rows)
		if e != nil {
			b.Fatal(e)
		}
		banked, e := newProjectionTree([32]byte{}, rows)
		if e != nil {
			b.Fatal(e)
		}
		var cuts []projectionEdit
		for j := range min(n, 16) {
			r := rows[j*(n/16)]
			cuts = append(cuts, projectionEdit{key: r.key, sum: sha256.Sum256(r.sum[:])})
		}
		slices.SortFunc(cuts, func(a, b projectionEdit) int { return strings.Compare(a.key, b.key) })
		want, _, _, err := dense.affected(cuts)
		if err != nil {
			b.Fatal(err)
		}
		got, _, _, err := banked.affected(cuts)
		if err != nil || dense.fold(want, false) != banked.fold(got, false) {
			b.Fatal("dry roots differ", err)
		}
		parents := make([]int, 0, 76)
		for _, r := range rows[:min(n, 64)] {
			parents = append(parents, projectionLeafNumber([32]byte{}, r.key)/16)
		}
		// Include empty/seldom-touched parents in addition to parents of real keys.
		for j := range 12 {
			parents = append(parents, (j*301)%4096)
		}
		slices.Sort(parents)
		parents = slices.Compact(parents)
		query := projectionAppendIDs([]byte{3, 32}, parents)
		eCache := &projectionCacheEntry{tree: banked}
		orig, err := ma2666StockBranches(dense, query)
		if err != nil {
			b.Fatal(err)
		}
		probe, err := projectionQuery(eCache, projectionBranchesRequest, query)
		if err != nil || !bytes.Equal(probe, orig) {
			b.Fatal("branch wire differs", err)
		}
		b.Run(fmt.Sprintf("%d/dry-stock", n), func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				x, _, _, e := dense.affected(cuts)
				if e != nil {
					b.Fatal(e)
				}
				ma2666Any = dense.fold(x, false)
			}
		})
		b.Run(fmt.Sprintf("%d/dry-banked", n), func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				x, _, _, e := banked.affected(cuts)
				if e != nil {
					b.Fatal(e)
				}
				ma2666Any = banked.fold(x, false)
			}
		})
		b.Run(fmt.Sprintf("%d/wire-stock", n), func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				x, e := ma2666StockBranches(dense, query)
				if e != nil {
					b.Fatal(e)
				}
				ma2666Any = x
			}
		})
		b.Run(fmt.Sprintf("%d/wire-banked", n), func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				x, e := projectionQuery(eCache, projectionBranchesRequest, query)
				if e != nil {
					b.Fatal(e)
				}
				ma2666Any = x
			}
		})
	}
}
