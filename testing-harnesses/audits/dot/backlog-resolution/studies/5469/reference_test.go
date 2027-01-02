package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"testing"
)

func TestNativeAllNullSumFacts5469(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true,"optional":true},{"name":"label","type":"text"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "all-null and missing integer states")
	if e != nil {
		t.Fatal(e)
	}
	const count = 4096
	op := func(i int, kind string, have bool, v any) json.RawMessage {
		row := map[string]any{"id": i, "label": fmt.Sprintf("wide source row %08d / independent integer field", i)}
		if have {
			row["v"] = v
		}
		raw, e := json.Marshal(map[string]any{"op": kind, "row": row})
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	for i := 0; i < count; i += 256 {
		b := &TypedBatch{}
		for j := i; j < i+256; j++ {
			b.Raw = append(b.Raw, op(j, "insert", j%2 == 0, nil))
		}
		if _, e = s.TypedCommit(r.ID, b); e != nil {
			t.Fatal(e)
		}
	}
	root, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	check := func(name string, r *RecordsRoot, want, how string) {
		t.Helper()
		var got []byte
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(v),sum(v),avg(v) from a", From: map[string]SQLFrom{"a": {Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
		if e != nil || end.Rows != 1 || string(got) != want {
			t.Fatal(name, e, string(got), want)
		}
		actual := "ordinary"
		if bytes.Contains(end.Stats, []byte("sum-facts-partial")) {
			actual = "sum-facts-partial"
		} else if bytes.Contains(end.Stats, []byte("sum-facts")) {
			actual = "sum-facts"
		}
		if actual != how {
			t.Fatal("path", name, actual, how, string(end.Stats))
		}
		t.Logf("%s root%d path%s result%s", name, r.Gen, actual, got)
	}
	check("cold", root, "[4096,0,null,null]", "ordinary")
	if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
		t.Fatal(e)
	}
	check("learned-all-null-or-missing", root, "[4096,0,null,null]", "sum-facts")
	b := &TypedBatch{Raw: []json.RawMessage{op(0, "put", true, int64(math.MaxInt64)), op(1, "put", true, int64(math.MinInt64)), op(2, "put", true, int64(1))}}
	if _, e = s.TypedCommit(root.ID, b); e != nil {
		t.Fatal(e)
	}
	next, e := s.RecordsRootAt(root.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	// Native computed-column control executes the ordinary path and must
	// produce the same exact decimal and floating JSON representation.
	var ordinary []byte
	out, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(v),sum(v+0),avg(v+0) from a", From: map[string]SQLFrom{"a": {Records: next.ID, Generation: next.Gen, Commitment: fmt.Sprintf("%x", next.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { ordinary = bytes.Clone(b); return nil })
	if e != nil || out.Rows != 1 || bytes.Contains(out.Stats, []byte("sum-facts")) || string(ordinary) != `[4096,3,"0",0.0]` {
		t.Fatal("ordinary cancellation control", e, string(ordinary))
	}
	check("signed-cancellation", next, `[4096,3,"0",0.0]`, "sum-facts-partial")
	check("signed-cancellation-repeat", next, `[4096,3,"0",0.0]`, "sum-facts")
	b = &TypedBatch{Raw: []json.RawMessage{op(0, "put", true, nil), op(1, "put", false, nil), op(2, "put", true, nil)}}
	if _, e = s.TypedCommit(root.ID, b); e != nil {
		t.Fatal(e)
	}
	end, e := s.RecordsRootAt(root.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	// Reverting values may reuse an identical original leaf, so either exact
	// cache-only or small partial should be admissible; no ordinary path.
	var got []byte
	sq, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(v),sum(v),avg(v) from a", From: map[string]SQLFrom{"a": {Records: end.ID, Generation: end.Gen, Commitment: fmt.Sprintf("%x", end.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
	if e != nil || string(got) != "[4096,0,null,null]" || !bytes.Contains(sq.Stats, []byte("sum-facts")) {
		t.Fatal("reverted nulls", e, string(got))
	}
	check("historical-signed", next, `[4096,3,"0",0.0]`, "sum-facts")
	check("historical-null", root, "[4096,0,null,null]", "sum-facts")
}
