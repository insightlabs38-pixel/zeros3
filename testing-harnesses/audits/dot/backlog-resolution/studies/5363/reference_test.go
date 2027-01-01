package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type filtered5363 struct {
	Batches, Peak, Selected int
	Stats                   VectorStats
	Alloc                   uint64
	Elapsed                 time.Duration
}

func addStats5363(a *VectorStats, b VectorStats) {
	a.Vectors += b.Vectors
	a.NoVector += b.NoVector
	a.NoDirection += b.NoDirection
	a.Blocks += b.Blocks
	a.Read += b.Read
	a.Workers = max(a.Workers, b.Workers)
}
func capped5363(ctx context.Context, a *vqAt, where *QueryExpr, qs [][]byte, k, cap int) (out [][]VectorCandidate, st filtered5363, err error) {
	out = make([][]VectorCandidate, len(qs))
	for j := range out {
		out[j] = []VectorCandidate{}
	}
	pending := make([]string, 0, cap)
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		slices.Sort(pending)
		q := &VectorSearch{Field: a.field.Name, Metric: a.metric, Queries: qs, K: k, Only: pending}
		h, b, e := a.t.Nearest(ctx, q)
		if e != nil {
			return e
		}
		st.Batches++
		addStats5363(&st.Stats, b)
		for j, v := range h {
			out[j] = append(out[j], v...)
			slices.SortFunc(out[j], VectorCandidate.cmp)
			out[j] = out[j][:min(k, len(out[j]))]
		}
		clear(pending)
		pending = pending[:0]
		return nil
	}
	_, err = a.s.RecordsQuery(ctx, &RecordsQuery{Version: tqVersion, From: a.at, Where: where, each: func(keys []string, sel []int32) error {
		for _, i := range sel {
			pending = append(pending, strings.Clone(strings.TrimPrefix(keys[i], typedPartRow)))
			st.Peak = max(st.Peak, len(pending))
			st.Selected++
			if len(pending) == cap {
				if e := flush(); e != nil {
					return e
				}
			}
		}
		return nil
	}}, nil)
	if err == nil {
		err = flush()
	}
	if err != nil {
		return nil, st, err
	}
	return out, st, nil
}
func stock5363(ctx context.Context, a *vqAt, where *QueryExpr, qs [][]byte, k int) ([][]VectorCandidate, filtered5363, error) {
	only, e := a.selected(ctx, where)
	if e != nil {
		return nil, filtered5363{}, e
	}
	h, b, e := a.t.Nearest(ctx, &VectorSearch{Field: a.field.Name, Metric: a.metric, Queries: qs, K: k, Only: only})
	return h, filtered5363{Batches: 1, Peak: len(only), Selected: len(only), Stats: b}, e
}
func equal5363(a, b [][]VectorCandidate) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}
func TestNativeFilteredBounded5363(t *testing.T) {
	ctx := context.Background()
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(src, "siftsmall_query.fvecs"))
	if d != 128 || qd != d || len(raw) != 10000 {
		t.Fatal("actual SIFT")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"component","type":"int64"},{"name":"v","type":"vector(float32,128)","optional":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "filter-bound")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, _ := rd.Schema().Field("v")
	m, _ := rd.Schema().Field("component")
	var ops []TypedOp
	for i, b := range raw {
		vals := floats5315(b, d)
		v, e := VectorValue(f.Type, vals)
		if e != nil {
			t.Fatal(e)
		}
		set := []TypedCell{{ID: m.ID, TypedValue: TypedInt(int64(vals[0]))}}
		if i%101 != 0 {
			set = append(set, TypedCell{ID: f.ID, TypedValue: v})
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(i))}, Set: set})
	}
	rd.Close()
	z, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	r = z.Root
	rd, e = s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	at := RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	f, _ = rd.Schema().Field("v")
	var queries [][]byte
	for _, v := range qs[:4] {
		queries = append(queries, v)
	}
	w := []struct {
		name string
		expr QueryExpr
	}{
		{"broad", QueryExpr{Field: "id", Op: "ge", Value: json.RawMessage("0")}},
		{"clustered", QueryExpr{And: []QueryExpr{{Field: "id", Op: "ge", Value: json.RawMessage("2000")}, {Field: "id", Op: "lt", Value: json.RawMessage("5000")}}}},
		{"scattered", QueryExpr{Field: "component", Op: "lt", Value: json.RawMessage("8")}},
		{"sparse", QueryExpr{Field: "component", Op: "ge", Value: json.RawMessage("150")}},
		{"empty", QueryExpr{Field: "id", Op: "lt", Value: json.RawMessage("0")}},
	}
	for _, metric := range []VectorMetric{VectorL2, VectorCosine} {
		a := &vqAt{s: s, t: rd, at: at, field: f, metric: metric}
		for _, x := range w {
			var ob, oa runtime.MemStats
			runtime.ReadMemStats(&ob)
			stockStart := time.Now()
			h, base, e := stock5363(ctx, a, &x.expr, queries, 10)
			base.Elapsed = time.Since(stockStart)
			runtime.ReadMemStats(&oa)
			base.Alloc = oa.TotalAlloc - ob.TotalAlloc
			if e != nil {
				t.Fatalf("stock %s: %v", x.name, e)
			}
			for _, cap := range []int{64, 256, 1024, 4096} {
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				got, st, e := capped5363(ctx, a, &x.expr, queries, 10, cap)
				st.Elapsed = time.Since(start)
				runtime.ReadMemStats(&after)
				st.Alloc = after.TotalAlloc - before.TotalAlloc
				if e != nil || !equal5363(h, got) || st.Selected != base.Selected || st.Stats.Vectors != base.Stats.Vectors || st.Stats.NoVector != base.Stats.NoVector || st.Stats.NoDirection != base.Stats.NoDirection || st.Peak > cap {
					t.Fatalf("%s %s cap %d base %+v staged %+v equal %v err %v", metric, x.name, cap, base, st, equal5363(h, got), e)
				}
				t.Logf("%s %s cap%d selected%d peak%d batches%d blocks%d/%d bytes%d/%d elapsed%s/%s alloc%d/%d", metric, x.name, cap, st.Selected, st.Peak, st.Batches, base.Stats.Blocks, st.Stats.Blocks, base.Stats.Read, st.Stats.Read, base.Elapsed, st.Elapsed, base.Alloc, st.Alloc)
			}
		}
	}
}
