package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var ma24edge = sha256.Sum256([]byte("dot-ma24-projection-v1"))
var ma24sink [32]byte
var ma24tree *projectionTree

func ma24rows(n int) []projectionRow {
	rows := make([]projectionRow, 0, n)
	for i := 0; i < n; i++ {
		k := fmt.Sprintf("store/project-%04d/component-%06d-%02d.go", i%77, i, (i*619)%91)
		rows = append(rows, newProjectionRow(ma24edge, k, sha256.Sum256([]byte("content:"+k))))
	}
	return rows
}

func ma24edits(rows []projectionRow, n int, adjacent bool) []projectionEdit {
	var e []projectionEdit
	for i, r := range rows {
		if adjacent && projectionLeafNumber(ma24edge, r.key)/16 != 12 {
			continue
		}
		if len(e) >= n {
			break
		}
		v := sha256.Sum256([]byte("updated:" + r.key))
		if i%7 == 0 {
			v = r.sum
		}
		e = append(e, projectionEdit{key: r.key, sum: v, remove: i%5 == 0, guard: sha256.Sum256([]byte(r.key))})
	}
	if !adjacent {
		for i := 0; i < max(1, n/10); i++ {
			k := fmt.Sprintf("extra/path/key-%d-%d", i, n)
			e = append(e, projectionEdit{key: k, sum: sha256.Sum256([]byte(k))})
		}
	}
	slices.SortFunc(e, func(a, b projectionEdit) int { return strings.Compare(a.key, b.key) })
	return e
}

func ma24compare(t *testing.T, a *projectionTree, b *ma24ref_projectionTree) {
	t.Helper()
	if a.root() != b.root() || a.rows != b.rows || !reflect.DeepEqual(a.leaves, b.leaves) {
		t.Fatal("root, count, or row mismatch")
	}
	for level := 1; level <= namespaceProjectionDepth; level++ {
		for start := 0; start < (1 << (4 * level)); start += 16 {
			got := ma24Child(a, level, start)
			want := *(*[namespaceProjectionWidth][32]byte)(b.levels[level][start:])
			if got != want {
				t.Fatalf("branch digest mismatch at %d/%d", level, start)
			}
		}
	}
}
func TestMA24ProjectionExact(t *testing.T) {
	for _, n := range []int{0, 1, 64, 1024, 1200, 16384, 65536, 131072} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			rows := ma24rows(n)
			a, err := newProjectionTree(ma24edge, rows)
			b, referr := ma24ref_newProjectionTree(ma24edge, rows)
			if err != nil || referr != nil {
				t.Fatal(err, referr)
			}
			ma24compare(t, a, b)
			// Recompute proofs from cold trees, then commit same edits exactly.
			for _, e := range [][]projectionEdit{ma24edits(rows, 1, false), ma24edits(rows, 128, false), ma24edits(rows, 8, true),
				{{key: "zz/valid/key/with/ü", sum: ma24edge}}, {{key: "zz/valid/key/with/ü", remove: true}}} {
				l, s, c, err := a.affected(e)
				rl, rs, rc, rerr := b.affected(e)
				if err != nil || rerr != nil || c != rc || !slices.Equal(s, rs) || !reflect.DeepEqual(l, rl) {
					t.Fatal("edit acceptance mismatch", err, rerr)
				}
				prev := a.root()
				got, want := a.fold(l, false), b.fold(rl, false)
				if got != want || a.root() != prev {
					t.Fatal("dry fold mismatch or mutation")
				}
				ma24compare(t, a, b)
				if a.fold(l, true) != want || b.fold(rl, true) != want {
					t.Fatal("commit mismatch")
				}
				a.rows, b.rows = c, rc
				ma24compare(t, a, b)
			}
		})
	}
}

func TestMA24ProjectionHashExact(t *testing.T) {
	for _, n := range []int{0, 1, 10, 63, 128, 180, 190, 193, 200, 250, 256, 512, 1024, 4096} {
		key := strings.Repeat("x", n) + "日本"
		if projectionLeafNumber(ma24edge, key) != ma24ref_projectionLeafNumber(ma24edge, key) || projectionEntryDigest(ma24edge, key, ma24edge) != ma24ref_projectionEntryDigest(ma24edge, key, ma24edge) {
			t.Fatalf("hash mismatch at %d", n)
		}
		id := syncIdentity{known: true, sha: ma24edge, size: int64(n + 5), contentType: key, metadata: []metadataKV{{Key: "a", Value: key}, {Key: "z", Value: "other-✓"}}}
		v, e := projectionIdentity(id)
		r, re := ma24ref_projectionIdentity(id)
		if v != r || e != re {
			t.Fatalf("identity mismatch at %d", n)
		}
	}
}
func TestMA24ProjectionResident(t *testing.T) {
	for _, n := range []int{0, 64, 1024, 16384, 65536, 131072} {
		rows := ma24rows(n)
		runtime.GC()
		var m1, m2 runtime.MemStats
		runtime.ReadMemStats(&m1)
		tree, e := newProjectionTree(ma24edge, rows)
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		runtime.ReadMemStats(&m2)
		runtime.KeepAlive(tree)
		runtime.KeepAlive(rows)
		t.Logf("LIVE,%d,%d", n, int64(m2.HeapAlloc)-int64(m1.HeapAlloc))
	}
}

func BenchmarkMA24Build(b *testing.B) {
	for _, n := range []int{64, 1024, 16384, 65536, 131072} {
		rows := ma24rows(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma24tree, _ = newProjectionTree(ma24edge, rows)
			}
			ma24tree = nil
		})
	}
}

func BenchmarkMA24Fold(b *testing.B) {
	rows := ma24rows(16384)
	tree, _ := newProjectionTree(ma24edge, rows)
	for _, n := range []int{1, 8, 128, 2048} {
		for _, adj := range []bool{false, true} {
			if adj && n > 8 {
				continue
			}
			e := ma24edits(rows, n, adj)
			if n == 1 && !adj {
				e = e[:1]
			}
			leaves, _, _, _ := tree.affected(e)
			if len(leaves) == 0 {
				continue
			}
			b.Run(fmt.Sprintf("%d-%t", n, adj), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma24sink = tree.fold(leaves, false)
				}
			})
		}
	}
}

func BenchmarkMA24ProjectionHash(b *testing.B) {
	for _, n := range []int{32, 128, 400, 1024} {
		key := strings.Repeat("s", n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma24sink = projectionEntryDigest(ma24edge, key, ma24edge)
				binary.BigEndian.PutUint16(ma24sink[:2], uint16(projectionLeafNumber(ma24edge, key)))
			}
		})
	}
}

func TestMA24ProjectionPromotion(t *testing.T) {
	// Transition from sparse to dense through changes, then clear all rows.
	rows := ma24rows(64)
	a, _ := newProjectionTree(ma24edge, rows)
	b, _ := ma24ref_newProjectionTree(ma24edge, rows)
	more := ma24rows(8192)
	for _, phase := range []bool{false, true} {
		edits := make([]projectionEdit, 0, len(more))
		for _, row := range more {
			edits = append(edits, projectionEdit{key: row.key, sum: row.sum, remove: phase})
		}
		slices.SortFunc(edits, func(a, b projectionEdit) int { return strings.Compare(a.key, b.key) })
		l, s, c, e := a.affected(edits)
		rl, rs, rc, re := b.affected(edits)
		if e != nil || re != nil || c != rc || !slices.Equal(s, rs) {
			t.Fatal("promotion inputs differ", e, re, c, rc)
		}
		if a.fold(l, false) != b.fold(rl, false) {
			t.Fatal("promotion dry fold differs")
		}
		ma24compare(t, a, b)
		if a.fold(l, true) != b.fold(rl, true) {
			t.Fatal("promotion commit fold differs")
		}
		a.rows, b.rows = c, rc
		ma24compare(t, a, b)
	}
	if a.rows != 0 || a.root() != ([32]byte{}) {
		t.Fatal("removing last occupied page did not reset root")
	}
}

func TestMA24ProjectionAuthenticPaths(t *testing.T) {
	file := os.Getenv("MA24_PROJECT_PATHS")
	if file == "" {
		t.Skip("specify exact Go archive path list")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	keys := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	var rows []projectionRow
	for _, key := range keys {
		rows = append(rows, newProjectionRow(ma24edge, key, sha256.Sum256([]byte(key))))
	}
	a, e := newProjectionTree(ma24edge, rows)
	b, re := ma24ref_newProjectionTree(ma24edge, rows)
	if e != nil || re != nil {
		t.Fatal(e, re)
	}
	ma24compare(t, a, b)
	for _, n := range []int{1, 8, 128, 2048} {
		edits := ma24edits(rows, n, false)
		l, s, c, e := a.affected(edits)
		rl, rs, rc, re := b.affected(edits)
		if e != nil || re != nil || c != rc || !slices.Equal(s, rs) || a.fold(l, false) != b.fold(rl, false) {
			t.Fatal(e, re, n)
		}
		ma24compare(t, a, b)
	}
	t.Logf("PROJPATHS,%d,%x", len(keys), a.root())
}
