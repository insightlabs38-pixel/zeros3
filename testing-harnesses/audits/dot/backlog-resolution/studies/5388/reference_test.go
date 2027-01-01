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

type extentEvent5388 struct {
	alloc bool
	at    int64
	n     int
}

var extentTrace5388 []extentEvent5388

func traceSpill5388(alloc bool, at int64, n int) {
	extentTrace5388 = append(extentTrace5388, extentEvent5388{alloc, at / bagBlock, n})
}

type extent5388 struct {
	at int64
	n  int
}

func replayExtent5388(t *testing.T, events []extentEvent5388, mode int) (end, peak int64, split, coalesced int) {
	t.Helper()
	holes := map[int][]int64{}
	live := map[int64]extent5388{}
	var avail []extent5388
	var held int64
	for _, e := range events {
		if e.n <= 0 {
			t.Fatal("nonpositive extent")
		}
		if e.alloc {
			if _, ok := live[e.at]; ok {
				t.Fatal("native allocated live origin")
			}
			at := int64(-1)
			if mode < 2 {
				if l := holes[e.n]; len(l) > 0 {
					at = l[len(l)-1]
					holes[e.n] = l[:len(l)-1]
				}
				if at < 0 && mode == 1 {
					best := int(^uint(0) >> 1)
					for n, l := range holes {
						if n > e.n && n < best && len(l) > 0 {
							best = n
						}
					}
					if best != int(^uint(0)>>1) {
						l := holes[best]
						at = l[len(l)-1]
						holes[best] = l[:len(l)-1]
						holes[best-e.n] = append(holes[best-e.n], at+int64(e.n))
						split++
					}
				}
			} else {
				best := -1
				for i, v := range avail {
					if v.n >= e.n && (best < 0 || v.n < avail[best].n || v.n == avail[best].n && v.at < avail[best].at) {
						best = i
					}
				}
				if best >= 0 {
					at = avail[best].at
					if avail[best].n == e.n {
						avail = slices.Delete(avail, best, best+1)
					} else {
						avail[best].at += int64(e.n)
						avail[best].n -= e.n
						split++
					}
				}
			}
			if at < 0 {
				at = end
				end += int64(e.n)
			}
			if mode == 0 && at != e.at {
				t.Fatal("native exact offset disagreement", at, e)
			}
			for _, v := range live {
				if at < v.at+int64(v.n) && v.at < at+int64(e.n) {
					t.Fatal("overlapping live extents")
				}
			}
			live[e.at] = extent5388{at, e.n}
			held += int64(e.n)
			peak = max(peak, held)
		} else {
			v, ok := live[e.at]
			if !ok || v.n != e.n {
				t.Fatal("release identity", e, v)
			}
			delete(live, e.at)
			held -= int64(e.n)
			if mode < 2 {
				holes[v.n] = append(holes[v.n], v.at)
			} else {
				avail = append(avail, v)
				slices.SortFunc(avail, func(a, b extent5388) int { return cmp.Compare(a.at, b.at) })
				w := 0
				for _, p := range avail {
					if w > 0 && avail[w-1].at+int64(avail[w-1].n) == p.at {
						avail[w-1].n += p.n
						coalesced++
					} else {
						avail[w] = p
						w++
					}
				}
				avail = avail[:w]
			}
		}
	}
	if len(live) != 0 || held != 0 {
		t.Fatal("extent leak", len(live), held)
	}
	var free int64
	if mode < 2 {
		for n, l := range holes {
			free += int64(n * len(l))
		}
	} else {
		for _, v := range avail {
			free += int64(v.n)
		}
	}
	if free != end {
		t.Fatal("extent accounting", free, end)
	}
	return
}

type pyEvent5388 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}
type src5388 struct {
	fs   []tqField
	rows [][]any
	at   int
	st   BagStats
}

func (x *src5388) fields() []tqField    { return x.fs }
func (x *src5388) ordered() []tqOrdered { return nil }
func (x *src5388) stats() *BagStats     { return &x.st }
func (x *src5388) close()               {}
func (x *src5388) next() (*bagBatch, error) {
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
func collect5388(x bagOp) (out [][]any, e error) {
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
func cmpRow5388(a, b []any, order []int) int {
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
func TestActualRelationalExtentTrace5388(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5388"))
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
		var v pyEvent5388
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, []any{v.Project, v.Key, v.Filename, v.SHA, v.T, v.V, v.ID})
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal(len(rows), e)
	}
	run := func(label string, budget int64, makeOp func(*bagMem) (bagOp, error), want [][]any, order []int) {
		t.Helper()
		extentTrace5388 = nil
		m, e := bagMemory(context.Background(), budget, t.TempDir(), 1<<30)
		if e != nil {
			t.Fatal(e)
		}
		defer m.close()
		x, e := makeOp(m)
		if e != nil {
			t.Fatal(e)
		}
		got, e := collect5388(x)
		x.close()
		if e != nil {
			t.Fatal(e)
		}
		if order != nil {
			slices.SortFunc(got, func(a, b []any) int { return cmpRow5388(a, b, order) })
		}
		if len(got) != len(want) {
			t.Fatal(label, "result size", len(got), len(want))
		}
		for i := range got {
			if !slices.Equal(got[i], want[i]) {
				t.Fatal(label, "result mismatch", i)
			}
		}
		stock, peak, _, _ := replayExtent5388(t, extentTrace5388, 0)
		if stock*bagBlock != m.end {
			t.Fatal("native high water", stock, m.end)
		}
		a, _, spl, _ := replayExtent5388(t, extentTrace5388, 1)
		b, _, sp, c := replayExtent5388(t, extentTrace5388, 2)
		t.Logf("%s budget=%d events=%d stock=%d livePeak=%d splitOnly=%d splitCount=%d coalesce=%d splits=%d merged=%d written=%d read=%d", label, budget, len(extentTrace5388), stock*bagBlock, peak*bagBlock, a*bagBlock, spl, b*bagBlock, sp, c, m.written, m.read)
	}
	for _, budget := range []int64{256 << 10, 1 << 20, 4 << 20} {
		for _, key := range []int{0, 4, 6} {
			order := []int{key}
			for j := range fs {
				if j != key {
					order = append(order, j)
				}
			}
			want := slices.Clone(rows)
			slices.SortFunc(want, func(a, b []any) int { return cmpRow5388(a, b, order) })
			for _, limit := range []int64{-1, 1000} {
				w := want
				if limit >= 0 {
					w = w[:limit]
				}
				run(fmt.Sprintf("sort-%d-limit%d", key, limit), budget, func(m *bagMem) (bagOp, error) {
					return bagSortBy(m, &src5388{fs: fs, rows: rows}, []bagOrder{{field: key}}, limit, 0)
				}, w, nil)
			}
		}
	}
	right := make([][]any, 0, len(rows)/2)
	left := rows
	for i, r := range rows {
		if i%2 == 0 {
			right = append(right, []any{r[6], r[5]})
		}
	}
	rf := []tqField{{Name: "rid", Type: TypedType{Kind: TypedText}}, {Name: "rv", Type: TypedType{Kind: TypedInt64}}}
	for i := range rf {
		rf[i].seal()
	}
	want := make([][]any, 0, len(right))
	for i, r := range rows {
		if i%2 == 0 {
			want = append(want, append(slices.Clone(r), r[6], r[5]))
		}
	}
	slices.SortFunc(want, func(a, b []any) int { return cmpRow5388(a, b, []int{6}) })
	for _, budget := range []int64{256 << 10, 1 << 20, 4 << 20} {
		for _, build := range []int{0, 1} {
			run(fmt.Sprintf("join-build%d", build), budget, func(m *bagMem) (bagOp, error) {
				return bagHashJoin(m, &src5388{fs: fs, rows: left}, &src5388{fs: rf, rows: right}, bagJoinSpec{left: []int{6}, right: []int{0}, build: build})
			}, want, []int{6})
		}
	}
}
