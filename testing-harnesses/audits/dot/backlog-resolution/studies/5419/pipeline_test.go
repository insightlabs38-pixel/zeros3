package main

import (
	"bufio"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

type pyEvent5419 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}
type src5419 struct {
	fs   []tqField
	rows [][]any
	at   int
	st   BagStats
}

func (x *src5419) fields() []tqField    { return x.fs }
func (x *src5419) ordered() []tqOrdered { return nil }
func (x *src5419) stats() *BagStats     { return &x.st }
func (x *src5419) close()               {}
func (x *src5419) next() (*bagBatch, error) {
	if x.at == len(x.rows) {
		return nil, nil
	}
	n := min(128, len(x.rows)-x.at)
	b := &bagBatch{n: n, cols: make([]tqCol, len(x.fs))}
	for j, f := range x.fs {
		b.cols[j].reset(f.class, n)
		for i := 0; i < n; i++ {
			b.cols[j].state[i] = TypedPresent
			switch v := x.rows[x.at+i][j].(type) {
			case string:
				b.cols[j].b[i] = []byte(v)
			case int64:
				b.cols[j].n[i] = typedOfInt(v)
			default:
				return nil, fmt.Errorf("unsupported test value")
			}
		}
	}
	x.at += n
	return b, nil
}
func collect5419(x bagOp) (out [][]any, e error) {
	fs := x.fields()
	for {
		b, e := x.next()
		if e != nil || b == nil {
			return out, e
		}
		for i := range b.rows() {
			r := make([]any, len(fs))
			at := b.at(i)
			for j, f := range fs {
				if f.class == tqClassInt {
					r[j] = b.cols[j].n[at].lo
					r[j] = int64(r[j].(uint64))
				} else {
					r[j] = string(b.cols[j].b[at])
				}
			}
			out = append(out, r)
		}
	}
}
func cmpRow5419(a, b []any, order []int) int {
	for _, j := range order {
		var c int
		switch v := a[j].(type) {
		case string:
			c = cmp.Compare(v, b[j].(string))
		case int64:
			c = cmp.Compare(v, b[j].(int64))
		}
		if c != 0 {
			return c
		}
	}
	return 0
}

func TestCachedMergeNativeSort5419(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5419"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	for i := range fs {
		fs[i].seal()
	}
	var rows [][]any
	sc := bufio.NewScanner(g)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var v pyEvent5419
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, []any{v.Project, v.Key, v.Filename, v.SHA, v.T, v.V, v.ID})
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("rows", len(rows), e)
	}
	for _, key := range []int{0, 4, 6} {
		order := []int{key}
		for j := range fs {
			if j != key {
				order = append(order, j)
			}
		}
		all := slices.Clone(rows)
		slices.SortFunc(all, func(a, b []any) int { return cmpRow5419(a, b, order) })
		for _, budget := range []int64{1 << 20, 2 << 20, 4 << 20} {
			for _, limit := range []int64{-1, 128} {
				skip := int64(7)
				if limit < 0 {
					skip = 0
				}
				m, e := bagMemory(context.Background(), budget, t.TempDir(), 1<<30)
				if e != nil {
					t.Fatal(e)
				}
				x, e := bagSortBy(m, &src5419{fs: fs, rows: rows}, []bagOrder{{field: key}}, limit, skip)
				if e != nil {
					t.Fatal(e)
				}
				got, e := collect5419(x)
				x.close()
				if e != nil {
					t.Fatal("native sort", e)
				}
				want := all[skip:]
				if limit >= 0 {
					want = want[:limit]
				}
				if len(got) != len(want) {
					t.Fatal("native count", key, budget, limit, len(got))
				}
				for i := range got {
					if !slices.Equal(got[i], want[i]) {
						t.Fatal("native full sort mismatch", key, budget, limit, i)
					}
				}
				t.Logf("native key%d budget%d limit%d result%d highwater%d written%d read%d compares%d", key, budget, limit, len(got), m.end, m.written, m.read, x.heads.compareCount5417)
				m.close()
				if m.used != 0 {
					t.Fatal("native cleanup", m.used)
				}
			}
		}
	}
}
