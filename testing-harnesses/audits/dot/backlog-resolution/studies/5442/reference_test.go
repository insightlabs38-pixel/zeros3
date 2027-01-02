package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
)

type row5442 struct {
	id   int
	v    int64
	null bool
}

func TestNativeRangeFactBoundaries5442(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5442"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var values []int64
	sc := bufio.NewScanner(gz)
	for sc.Scan() {
		var x struct{ V int64 }
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if len(values) < 2048 {
			values = append(values, x.V)
		}
	}
	if sc.Err() != nil || len(values) != 2048 {
		t.Fatal("source", len(values), sc.Err())
	}
	values = append(values, math.MinInt64, math.MinInt64, math.MinInt64+1, -2, -1, 0, 0, 1, 2, math.MaxInt64-1, math.MaxInt64, math.MaxInt64)
	slices.Sort(values)
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	root, e := s.TypedCreate(&schema, "integer boundary facts")
	if e != nil {
		t.Fatal(e)
	}
	var rows []row5442
	for i := 0; i < len(values); i += 128 {
		q := &TypedBatch{}
		for j := i; j < min(i+128, len(values)); j++ {
			x := row5442{j, values[j], j%17 == 0 && values[j] != math.MinInt64 && values[j] != math.MaxInt64}
			rows = append(rows, x)
			var v any = x.v
			if x.null {
				v = nil
			}
			b, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": j, "v": v}})
			if e != nil {
				t.Fatal(e)
			}
			q.Raw = append(q.Raw, b)
		}
		if _, e = s.TypedCommit(root.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsRootAt(root.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: head.ID, Generation: head.Gen, Commitment: fmt.Sprintf("%x", head.Commitment())}, nil); e != nil {
		t.Fatal(e)
	}
	type check struct {
		name, pred string
		match      func(row5442) bool
		fallback   bool
	}
	cases := []check{
		{"strict-lower", "v > 0", func(r row5442) bool { return !r.null && r.v > 0 }, false},
		{"strict-upper", "v < 0", func(r row5442) bool { return !r.null && r.v < 0 }, false},
		{"reverse", "0 < v", func(r row5442) bool { return !r.null && r.v > 0 }, false},
		{"equal-zero", "v = 0", func(r row5442) bool { return !r.null && r.v == 0 }, false},
		{"max-equal", "v = 9223372036854775807", func(r row5442) bool { return !r.null && r.v == math.MaxInt64 }, false},
		{"strict-max", "v > 9223372036854775807", func(r row5442) bool { return false }, false},
		{"strict-min", "v < -9223372036854775808", func(r row5442) bool { return false }, false},
		{"min-equal", "v = -9223372036854775808", func(r row5442) bool { return !r.null && r.v == math.MinInt64 }, false},
		{"between", "v > -2 and v < 2", func(r row5442) bool { return !r.null && r.v > -2 && r.v < 2 }, false},
		{"contradiction", "v > 0 and v < 0", func(r row5442) bool { return false }, false},
		{"other-field", "id >= 0", func(r row5442) bool { return true }, true},
		{"or", "v < 0 or v > 0", func(r row5442) bool { return !r.null && r.v != 0 }, true},
		{"computed", "v+0 >= 0", func(r row5442) bool { return !r.null && r.v >= 0 }, true},
		{"mixed", "v >= 0 and id >= 0", func(r row5442) bool { return !r.null && r.v >= 0 }, true},
		{"is-null", "v is null", func(r row5442) bool { return r.null }, true},
	}
	var fast int
	run := func(label string) {
		for _, q := range cases {
			var count, present int64
			var lo, hi int64
			for _, r := range rows {
				if !q.match(r) {
					continue
				}
				count++
				if r.null {
					continue
				}
				if present == 0 || r.v < lo {
					lo = r.v
				}
				if present == 0 || r.v > hi {
					hi = r.v
				}
				present++
			}
			var a, b any
			if present > 0 {
				a, b = lo, hi
			}
			want, e := json.Marshal([]any{count, present, a, b})
			if e != nil {
				t.Fatal(e)
			}
			from := map[string]SQLFrom{"p": {Records: head.ID, Generation: head.Gen, Commitment: fmt.Sprintf("%x", head.Commitment())}}
			var stock, got []byte
			// Direct count(v+0) forces ordinary plan without changing the first four aggregates.
			ordinary, err := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(v),min(v),max(v),count(v+0) from p where " + q.pred, From: from}, func(*SQLHead) error { return nil }, func(b []byte) error { stock = bytes.Clone(b); return nil })
			end, err2 := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(v),min(v),max(v) from p where " + q.pred, From: from}, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
			if err != nil || err2 != nil {
				t.Fatal(label, q.name, err, err2)
			}
			var values []json.RawMessage
			if ordinary.Rows != 1 || end.Rows != 1 || json.Unmarshal(stock, &values) != nil || len(values) != 5 {
				t.Fatal("ordinary result", label, q.name, string(stock))
			}
			exact, e := json.Marshal(values[:4])
			if e != nil || !bytes.Equal(exact, want) || !bytes.Equal(got, want) {
				t.Fatal("integer oracle", label, q.name, string(exact), string(got), string(want), e)
			}
			var stats struct{ Plan *BagStats }
			if e = json.Unmarshal(end.Stats, &stats); e != nil {
				t.Fatal(e)
			}
			var path func(*BagStats) bool
			path = func(b *BagStats) bool {
				if b == nil {
					return false
				}
				if b.How == "range-facts" {
					return true
				}
				for _, x := range b.Inputs {
					if path(x) {
						return true
					}
				}
				return false
			}
			active := path(stats.Plan)
			// id is also an integer field but aggregates over v are not the same field.
			if active && q.fallback {
				t.Fatal("unsupported shape", label, q.name)
			}
			if active {
				fast++
			}
			t.Logf("phase%s case%s path%t result%s", label, q.name, active, string(got))
		}
	}
	run("warm")
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	run("reopen")
	if fast == 0 {
		t.Fatal("no exact native range path")
	}
	t.Log("promoted", fast)
}
