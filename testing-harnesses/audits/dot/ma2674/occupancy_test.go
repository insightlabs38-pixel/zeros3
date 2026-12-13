package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func ma2674ArchiveRows(tb testing.TB) []projectionRow {
	tb.Helper()
	f, e := os.Open(os.Getenv("MA2674_CMAKE"))
	if e != nil {
		tb.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		tb.Fatal(e)
	}
	defer z.Close()
	src := tar.NewReader(z)
	m := map[string]int64{}
	for {
		h, e := src.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			tb.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, key, ok := strings.Cut(h.Name, "/")
		if !ok {
			key = h.Name
		}
		m[key] = h.Size
	}
	rows := make([]projectionRow, 0, len(m))
	boundary := [32]byte{7}
	for k, n := range m {
		rows = append(rows, newProjectionRow(boundary, k, sha256.Sum256([]byte(fmt.Sprintf("%s/%d", k, n)))))
	}
	slices.SortFunc(rows, func(a, b projectionRow) int { return strings.Compare(a.key, b.key) })
	return rows
}

type ma2674Dispatch func(byte, []byte) ([]byte, error)

var ma2674Sink any

func ma2674Arms(b testing.TB, rows []projectionRow) ([32]byte, []struct {
	name    string
	newTree func() (any, error)
	query   ma2674Dispatch
}) {
	boundary := [32]byte{7}
	stock, e := ma2671DenseNew(boundary, rows)
	if e != nil {
		b.Fatal(e)
	}
	bank, e := newProjectionTree(boundary, rows)
	if e != nil {
		b.Fatal(e)
	}
	tiny, e := ma2671TinyNew(boundary, rows)
	if e != nil {
		b.Fatal(e)
	}
	guess, e := ma2674GuessedNew(boundary, rows)
	if e != nil {
		b.Fatal(e)
	}
	root := stock.root()
	if bank.root() != root || tiny.root() != root || guess.root() != root {
		b.Fatal("cold builds returned different roots")
	}
	ds, bs, ts := &ma2671DenseEntry{tree: stock, bucketExists: true}, &projectionCacheEntry{tree: bank, bucketExists: true}, &projectionCacheEntry{tree: tiny, bucketExists: true}
	gs := &projectionCacheEntry{tree: guess, bucketExists: true}
	return root, []struct {
		name    string
		newTree func() (any, error)
		query   ma2674Dispatch
	}{
		{"stock", func() (any, error) { return ma2671DenseNew(boundary, rows) }, func(q byte, p []byte) ([]byte, error) { return ma2671DenseQuery(ds, q, p) }},
		{"occupancy", func() (any, error) { return newProjectionTree(boundary, rows) }, func(q byte, p []byte) ([]byte, error) { return projectionQuery(bs, q, p) }},
		{"guessed", func() (any, error) { return ma2674GuessedNew(boundary, rows) }, func(q byte, d []byte) ([]byte, error) { return projectionQuery(gs, q, d) }},
		{"tiny-only", func() (any, error) { return ma2671TinyNew(boundary, rows) }, func(q byte, p []byte) ([]byte, error) { return projectionQuery(ts, q, p) }},
	}
}

func ma2674Queries(rows []projectionRow) [][2][]byte {
	var leaves, parents []int
	for i := range min(64, len(rows)) {
		leaf := projectionLeafNumber([32]byte{7}, rows[(i*113)%len(rows)].key)
		leaves = append(leaves, leaf)
		parents = append(parents, leaf/16)
	}
	for j := range 12 {
		parents = append(parents, (j*301)%4096)
	}
	slices.Sort(leaves)
	leaves = slices.Compact(leaves)
	slices.Sort(parents)
	parents = slices.Compact(parents)
	return [][2][]byte{
		{{projectionRootRequest}, nil},
		{{projectionBranchesRequest}, projectionAppendIDs([]byte{3, 4}, parents)},
		{{projectionBranchesRequest}, projectionAppendIDs([]byte{3, 32}, parents)},
		{{projectionHintsRequest}, projectionAppendIDs([]byte{4}, leaves)},
		{{projectionHintsRequest}, projectionAppendIDs([]byte{32}, leaves)},
	}
}

func TestMA2674ExactDispatchAcrossCutovers(t *testing.T) {
	all := ma2674ArchiveRows(t)
	if len(all) < 8192 {
		t.Fatal("authentic path holdout too narrow")
	}
	for _, n := range []int{0, 12, 96, 512, 513, 1024, 2048, 4096, 8192, len(all)} {
		rows := all[:n]
		_, arms := ma2674Arms(t, rows)
		for _, q := range ma2674Queries(rows) {
			want, e := arms[0].query(q[0][0], q[1])
			mustOK(t, e)
			for _, a := range arms[1:] {
				got, e := a.query(q[0][0], q[1])
				mustOK(t, e)
				if !bytes.Equal(got, want) {
					t.Fatalf("%s/%d dispatcher encoded different content", a.name, n)
				}
			}
		}
	}
}

func BenchmarkMA2674ArchiveProjection(b *testing.B) {
	all := ma2674ArchiveRows(b)
	for _, n := range []int{12, 96, 512, 1024, 2048, 4096, 8192} {
		rows := all[:n]
		_, arms := ma2674Arms(b, rows)
		q := ma2674Queries(rows)
		for _, a := range arms {
			b.Run(fmt.Sprintf("%d/cold/%s", n, a.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					p, e := a.newTree()
					if e != nil {
						b.Fatal(e)
					}
					ma2674Sink = p
				}
			})
			b.Run(fmt.Sprintf("%d/dispatch/%s", n, a.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					v := q[i%len(q)]
					p, e := a.query(v[0][0], v[1])
					if e != nil {
						b.Fatal(e)
					}
					ma2674Sink = p
				}
			})
		}
	}
}
