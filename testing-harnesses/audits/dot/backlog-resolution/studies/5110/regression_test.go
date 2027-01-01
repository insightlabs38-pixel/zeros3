package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestTypedExactPrefixCountQuery5110(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 5, Key: []uint32{1, 2, 3}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 4, Name: "metric", Type: TypedType{Kind: TypedUint64}, Since: 1}}}, "actual count prefix query")
	must(e)
	var counts [2]int
	projects := [2]map[string]int{{}, {}}
	var first string
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5110"), path))
		must(e)
		z, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(z)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		b := TypedBatch{Expect: head.Gen}
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
			b = TypedBatch{Expect: head.Gen}
		}
		for sc.Scan() {
			var row struct {
				Project, Value string
				V              uint64
			}
			must(json.Unmarshal(sc.Bytes(), &row))
			if fam == 0 {
				must(json.Unmarshal([]byte(row.Value), &row))
			}
			if fam == 0 && counts[fam] == 0 {
				first = row.Project
			}
			projects[fam][row.Project]++
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(fam)), TypedBytes([]byte(row.Project)), TypedUint(uint64(counts[fam]))}, Set: []TypedCell{{ID: 4, TypedValue: TypedUint(row.V)}}})
			counts[fam]++
			if len(b.Ops) == 2048 {
				flush()
			}
		}
		must(sc.Err())
		must(z.Close())
		must(f.Close())
		flush()
	}
	if counts != [2]int{16000, 21559} {
		t.Fatal(counts)
	}
	// Exact binary/text boundary controls, independently known rather than from
	// the optimized query. Prefix-looking text values are distinct keys.
	b := TypedBatch{Expect: head.Gen}
	for i, k := range []string{"a", "a\x00", "a\x00x", "ab", ""} {
		b.Ops = append(b.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(2), TypedBytes([]byte(k)), TypedUint(uint64(i))}, Set: []TypedCell{{ID: 4, TypedValue: TypedUint(uint64(i))}}})
	}
	r, e := s.TypedCommit(head.ID, &b)
	must(e)
	head = r.Root
	eq := func(f string, v any) QueryExpr {
		b, e := json.Marshal(v)
		must(e)
		return QueryExpr{Field: f, Op: "eq", Value: b}
	}
	join := func(x ...QueryExpr) *QueryExpr { return &QueryExpr{And: x} }
	ctx := context.Background()
	base := head
	cases := []struct {
		w    *QueryExpr
		want int64
		fast bool
	}{{join(eq("family", 0)), 16000, true}, {join(eq("project", first), eq("family", 0)), int64(projects[0][first]), true}, {join(eq("id", 0), eq("family", 0), eq("project", first)), 1, true}, {join(eq("family", 2), eq("project", "a")), 1, true}, {join(eq("family", 2), eq("project", "a\x00")), 1, true}, {join(eq("family", 2), eq("project", "")), 1, true}, {join(eq("family", 9)), 0, true}, {join(eq("family", 0), eq("id", 0)), 1, false}, {join(eq("family", 0), eq("family", 1)), 0, false}, {join(eq("family", 0), eq("family", 0)), 16000, false}, {join(eq("family", 2), eq("metric", 1)), 1, false}, {join(eq("family", nil)), 0, false}, {&QueryExpr{Or: []QueryExpr{eq("family", 0), eq("family", 1)}}, 37559, false}, {&QueryExpr{Field: "family", Op: "lt", Value: json.RawMessage("1")}, 16000, false}}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			r, e := s.TypedCommit(head.ID, &TypedBatch{Expect: head.Gen, Ops: []TypedOp{{Op: "delete", Key: []TypedValue{TypedUint(2), TypedBytes([]byte("a")), TypedUint(0)}}}})
			must(e)
			head = r.Root
		}
		for i, c := range cases {
			q := RecordsQuery{Version: tqVersion, From: RecordsAt{head.ID, head.Gen, fmt.Sprintf("%x", head.commit)}, Where: c.w, Aggregate: []QueryAggregate{{Op: "count"}, {Op: "count"}}}
			got, e := s.RecordsQuery(ctx, &q, nil)
			must(e)
			q.MaxRead = 1 << 30
			want, e := s.RecordsQuery(ctx, &q, nil)
			must(e)
			n := c.want
			if phase == 1 && i == 3 {
				n = 0
			}
			if string(got.Aggregates[0]) != strconv.FormatInt(n, 10) || string(got.Aggregates[0]) != string(want.Aggregates[0]) || string(got.Aggregates[1]) != string(want.Aggregates[1]) {
				t.Fatal(phase, i, got, want, n)
			}
			if (got.Stats.Path == "count-prefix") != c.fast || want.Stats.Path == "count-prefix" {
				t.Fatal("unsafe path", phase, i, got.Stats, want.Stats)
			}
			if c.fast && (got.Stats.RowsRead != 0 || got.Stats.Decoded != 0 || got.Stats.Selected != n) {
				t.Fatal("stats", got.Stats)
			}
			if c.fast {
				t.Logf("phase=%d case=%d rows=%d stock_rows=%d nodes=%d hits=%d", phase, i, n, want.Stats.RowsRead, got.Stats.CountNodes, got.Stats.CountHits)
			}
		}
	}
	q := RecordsQuery{Version: tqVersion, From: RecordsAt{base.ID, base.Gen, fmt.Sprintf("%x", base.commit)}, Where: cases[3].w, Aggregate: []QueryAggregate{{Op: "count"}}}
	old, e := s.RecordsQuery(ctx, &q, nil)
	must(e)
	if string(old.Aggregates[0]) != "1" {
		t.Fatal(old)
	}
	q.Explain = true
	ex, e := s.RecordsQuery(ctx, &q, nil)
	must(e)
	if ex.Stats.Path != "count-prefix" || ex.Stats.CountNodes != 0 {
		t.Fatal(ex)
	}
	q.Explain = false
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = s.RecordsQuery(cctx, &q, nil); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	q.Where = cases[0].w
	q.MaxRead = 5
	if _, e = s.RecordsQuery(ctx, &q, nil); !errors.Is(e, errQueryBudget) {
		t.Fatal("budget changed", e)
	}
	q.MaxRead = 0
	q.Index = "none"
	got, e := s.RecordsQuery(ctx, &q, nil)
	must(e)
	if got.Stats.Path == "count-prefix" {
		t.Fatal("explicit access path overridden")
	}
	f, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 2, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "f", Type: TypedType{Kind: TypedFloat64}, Since: 1}}}, "float key exact semantics")
	must(e)
	r, e = s.TypedCommit(f.ID, &TypedBatch{Expect: f.Gen, Ops: []TypedOp{{Op: "put", Key: []TypedValue{TypedFloat(math.Copysign(0, -1))}}, {Op: "put", Key: []TypedValue{TypedFloat(0)}}, {Op: "put", Key: []TypedValue{TypedFloat(math.NaN())}}}})
	must(e)
	q = RecordsQuery{Version: tqVersion, From: RecordsAt{r.Root.ID, r.Root.Gen, ""}, Where: join(eq("f", 0)), Aggregate: []QueryAggregate{{Op: "count"}}}
	got, e = s.RecordsQuery(ctx, &q, nil)
	must(e)
	if string(got.Aggregates[0]) != "2" || got.Stats.Path == "count-prefix" {
		t.Fatal(got)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
