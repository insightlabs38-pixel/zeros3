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

func ma2680Rows(b testing.TB) []projectionRow {
	b.Helper()
	f, e := os.Open(os.Getenv("MA2680_CMAKE"))
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		b.Fatal(e)
	}
	defer z.Close()
	t := tar.NewReader(z)
	m := map[string]int64{}
	for {
		h, e := t.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			b.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, k, ok := strings.Cut(h.Name, "/")
		if !ok {
			k = h.Name
		}
		m[k] = h.Size
	}
	rows := make([]projectionRow, 0, len(m))
	for k, n := range m {
		rows = append(rows, newProjectionRow([32]byte{7}, k, sha256.Sum256([]byte(fmt.Sprintf("%s/%d", k, n)))))
	}
	slices.SortFunc(rows, func(a, b projectionRow) int { return strings.Compare(a.key, b.key) })
	return rows
}

func ma2680Queries(rows []projectionRow) map[string][]int {
	x := make([]int, 0, 64)
	for i := range min(64, len(rows)) {
		x = append(x, projectionLeafNumber([32]byte{7}, rows[(i*113)%len(rows)].key)/16)
	}
	y := make([]int, 0, 64)
	for i := range 64 {
		y = append(y, (i*3151)%4096)
	}
	z := append(slices.Clone(x[:min(24, len(x))]), y[:40]...)
	out := map[string][]int{"occupied": x, "spread": y, "mixed": z}
	for k, v := range out {
		slices.Sort(v)
		out[k] = slices.Compact(v)
	}
	return out
}

func TestMA2680SizedBranchReplyMatchesAppend(t *testing.T) {
	rows := ma2680Rows(t)
	for _, n := range []int{0, 12, 96, 512, 2048, 4096, 8192} {
		tree, e := newProjectionTree([32]byte{7}, rows[:n])
		mustOK(t, e)
		entry := &projectionCacheEntry{tree: tree}
		for name, ids := range ma2680Queries(rows[:n]) {
			for _, width := range []byte{4, 32} {
				req := projectionAppendIDs([]byte{3, width}, ids)
				a, e := ma2680OldQuery(entry, projectionBranchesRequest, req)
				mustOK(t, e)
				b, e := projectionQuery(entry, projectionBranchesRequest, req)
				mustOK(t, e)
				c, e := ma2680SizedQuery(entry, projectionBranchesRequest, req)
				mustOK(t, e)
				if !bytes.Equal(a, b) || !bytes.Equal(a, c) {
					t.Fatalf("%d/%s/%d changed bytes", n, name, width)
				}
			}
		}
	}
}

var ma2680Sink []byte

func BenchmarkMA2680Branch(b *testing.B) {
	all := ma2680Rows(b)
	for _, n := range []int{96, 2048, 4096} {
		tree, e := newProjectionTree([32]byte{7}, all[:n])
		if e != nil {
			b.Fatal(e)
		}
		entry := &projectionCacheEntry{tree: tree}
		qs := ma2680Queries(all[:n])
		for _, name := range []string{"occupied", "spread", "mixed"} {
			for _, width := range []byte{4, 32} {
				req := projectionAppendIDs([]byte{3, width}, qs[name])
				for _, v := range []struct {
					name string
					fn   func(*projectionCacheEntry, byte, []byte) ([]byte, error)
				}{{"append", ma2680OldQuery}, {"unconditional", ma2680SizedQuery}, {"sparse-only", projectionQuery}} {
					b.Run(fmt.Sprintf("%d/%s/%d/%s", n, name, width, v.name), func(b *testing.B) {
						b.ReportAllocs()
						for i := 0; i < b.N; i++ {
							x, e := v.fn(entry, projectionBranchesRequest, req)
							if e != nil {
								b.Fatal(e)
							}
							ma2680Sink = x
						}
					})
				}
			}
		}
	}
}
