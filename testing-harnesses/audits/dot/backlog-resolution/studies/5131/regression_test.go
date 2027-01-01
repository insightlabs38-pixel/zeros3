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
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestTypedSummaryQuery5131(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	head, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 6, Key: []uint32{1, 2, 3}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 4, Name: "metric", Type: TypedType{Kind: TypedUint64}, Since: 1, Nullable: true, Optional: true}, {ID: 5, Name: "f", Type: TypedType{Kind: TypedFloat64}, Since: 1, Nullable: true, Optional: true}}}, "actual query summaries")
	must(e)
	type sample struct {
		family     int
		project    string
		id, metric uint64
		state      TypedState
	}
	var samples []sample
	var first string
	var counts [2]int
	key := func(f int, p string, i uint64) []TypedValue {
		return []TypedValue{TypedUint(uint64(f)), TypedBytes(p), TypedUint(i)}
	}
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5131"), path))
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
			var x struct {
				Project, Value string
				V              uint64
			}
			must(json.Unmarshal(sc.Bytes(), &x))
			if fam == 0 {
				must(json.Unmarshal([]byte(x.Value), &x))
			}
			i := counts[fam]
			if fam == 0 && i == 0 {
				first = x.Project
			}
			v := TypedUint(x.V)
			if i%17 == 0 {
				v.State = TypedMissing
			} else if i%13 == 0 {
				v = TypedValue{State: TypedNull}
			}
			samples = append(samples, sample{fam, x.Project, uint64(i), x.V, v.State})
			fv := TypedFloat(float64(x.V))
			if i%29 == 0 {
				fv = TypedFloat(math.NaN())
			} else if i%19 == 0 {
				fv = TypedFloat(math.Copysign(0, -1))
			} else if i%23 == 0 {
				fv = TypedFloat(0)
			}
			cells := []TypedCell{{ID: 5, TypedValue: fv}}
			if v.State != TypedMissing {
				cells = append(cells, TypedCell{ID: 4, TypedValue: v})
			}
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(fam, x.Project, uint64(i)), Set: cells})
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
	base := head
	eq := func(f string, v any) QueryExpr {
		b, e := json.Marshal(v)
		must(e)
		return QueryExpr{Field: f, Op: "eq", Value: b}
	}
	and := func(x ...QueryExpr) *QueryExpr { return &QueryExpr{And: x} }
	ctx := context.Background()
	build := func(h *RecordsRoot, w *QueryExpr, field string) RecordsQuery {
		return RecordsQuery{Version: tqVersion, From: RecordsAt{h.ID, h.Gen, fmt.Sprintf("%x", h.commit)}, Where: w, Aggregate: []QueryAggregate{{Op: "count"}, {Op: "count", Field: field}, {Op: "min", Field: field}, {Op: "max", Field: field}}}
	}
	run := func(q RecordsQuery) *QueryResult { v, e := s.RecordsQuery(ctx, &q, nil); must(e); return v }
	type case5131 struct {
		name   string
		w      *QueryExpr
		field  string
		fast   bool
		accept func(sample) bool
	}
	cases := []case5131{
		{"all", nil, "metric", true, func(x sample) bool { return true }},
		{"family", and(eq("family", 0)), "metric", true, func(x sample) bool { return x.family == 0 }},
		{"project", and(eq("project", first), eq("family", 0)), "metric", true, func(x sample) bool { return x.family == 0 && x.project == first }},
		{"zero", and(eq("family", 9)), "metric", true, func(x sample) bool { return false }},
		{"float values", and(eq("family", 0)), "f", true, nil},
		{"residual", and(eq("family", 0), eq("id", 0)), "metric", false, nil},
		{"duplicate", and(eq("family", 0), eq("family", 0)), "metric", false, nil},
		{"nonkey", and(eq("family", 0), eq("metric", 10)), "metric", false, nil},
		{"range", &QueryExpr{Field: "family", Op: "lt", Value: json.RawMessage("1")}, "metric", false, nil},
		{"bytes", and(eq("family", 0)), "project", false, nil},
	}
	for phase := 0; phase < 3; phase++ {
		if phase > 0 {
			b := TypedBatch{Expect: head.Gen}
			for i := 0; i < 20; i++ {
				ix := i*827 + phase
				v := &samples[ix]
				v.metric += 100000
				v.state = TypedPresent
				b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(v.family, v.project, v.id), Set: []TypedCell{{ID: 4, TypedValue: TypedUint(v.metric)}}})
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
		}
		for _, c := range cases {
			q := build(head, c.w, c.field)
			ordinary := q
			ordinary.MaxRead = 1 << 30
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			st := time.Now()
			want := run(ordinary)
			stockTime := time.Since(st)
			runtime.ReadMemStats(&b)
			stockAlloc := b.TotalAlloc - a.TotalAlloc
			for cycle := 0; cycle < 2; cycle++ {
				runtime.GC()
				runtime.ReadMemStats(&a)
				st = time.Now()
				got := run(q)
				elapsed := time.Since(st)
				runtime.ReadMemStats(&b)
				if !reflect.DeepEqual(got.Aggregates, want.Aggregates) || got.Stats.Selected != want.Stats.Selected {
					t.Fatal(phase, c.name, got, want)
				}
				if (got.Stats.Path == "summary-range") != c.fast || want.Stats.Path == "summary-range" {
					t.Fatal("unsafe query access path", phase, c.name, got.Stats, want.Stats)
				}
				if c.accept != nil {
					rows, present := 0, 0
					var lo, hi uint64
					for _, x := range samples {
						if !c.accept(x) {
							continue
						}
						rows++
						if x.state == TypedPresent {
							if present == 0 || x.metric < lo {
								lo = x.metric
							}
							if present == 0 || x.metric > hi {
								hi = x.metric
							}
							present++
						}
					}
					minv, maxv := "null", "null"
					if present != 0 {
						minv, maxv = fmt.Sprint(lo), fmt.Sprint(hi)
					}
					expected := []string{fmt.Sprint(rows), fmt.Sprint(present), minv, maxv}
					for i, v := range expected {
						if string(got.Aggregates[i]) != v {
							t.Fatal("external source oracle", phase, c.name, expected, got.Aggregates)
						}
					}
				}
				if c.fast {
					if got.Stats.Decoded != got.Stats.RowsRead || got.Stats.Batches != 0 {
						t.Fatal("summary accounting", got.Stats)
					}
					t.Logf("phase=%d case=%s cycle=%d rows=%d stock_read=%d summary_read=%d nodes=%d hits=%d stock_alloc=%d summary_alloc=%d stock_time=%s summary_time=%s", phase, c.name, cycle, got.Stats.Selected, want.Stats.RowsRead, got.Stats.RowsRead, got.Stats.SummaryNodes, got.Stats.SummaryHits, stockAlloc, b.TotalAlloc-a.TotalAlloc, stockTime, elapsed)
				}
			}
		}
	}
	q := build(base, nil, "metric")
	old := run(q)
	q.MaxRead = 1 << 30
	if w := run(q); !reflect.DeepEqual(old.Aggregates, w.Aggregates) {
		t.Fatal("old root", old, w)
	}
	q.MaxRead = 0
	q.Explain = true
	ex := run(q)
	if ex.Stats.Path != "summary-range" || ex.Stats.SummaryNodes != 0 {
		t.Fatal(ex)
	}
	q.Explain = false
	q.MaxRead = 10
	if _, e = s.RecordsQuery(ctx, &q, nil); !errors.Is(e, errQueryBudget) {
		t.Fatal("budget changed", e)
	}
	q.MaxRead = 0
	q.Index = "none"
	if v := run(q); v.Stats.Path == "summary-range" {
		t.Fatal("explicit access path", v)
	}
	q.Index = ""
	q.Aggregate = append(q.Aggregate, QueryAggregate{Op: "sum", Field: "metric"})
	if v := run(q); v.Stats.Path == "summary-range" {
		t.Fatal("sum not supported", v)
	}
	q.Aggregate = []QueryAggregate{{Op: "min", Field: "metric"}, {Op: "max", Field: "f"}}
	if v := run(q); v.Stats.Path == "summary-range" {
		t.Fatal("multi-field plan", v)
	}
	q = build(base, nil, "metric")
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = s.RecordsQuery(cancelCtx, &q, nil); !errors.Is(e, context.Canceled) {
		t.Fatal("cancel", e)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
