package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

func TestNativeScalarAnswerEdges5459(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var sch TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &sch); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&sch, "scalar-edges")
	if e != nil {
		t.Fatal(e)
	}
	b := &TypedBatch{}
	for i := 0; i < 1024; i++ {
		var v any = int64(i%17) - 8
		if i%31 == 0 {
			v = nil
		}
		x, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "v": v}})
		if e != nil {
			t.Fatal(e)
		}
		b.Raw = append(b.Raw, x)
	}
	if _, e = s.TypedCommit(r.ID, b); e != nil {
		t.Fatal(e)
	}
	root, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	type observation struct {
		rows [][]byte
		hit  bool
	}
	req := func(q string) *SQLRequest {
		return &SQLRequest{Version: sqlVersion, SQL: q, From: map[string]SQLFrom{"a": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}
	}
	run := func(r *SQLRequest, fn func([]byte) error) (observation, error) {
		var o observation
		end, e := s.SQL(ctx, r, func(*SQLHead) error { return nil }, func(b []byte) error {
			o.rows = append(o.rows, bytes.Clone(b))
			if fn != nil {
				return fn(b)
			}
			return nil
		})
		if e != nil {
			return o, e
		}
		if end.Rows != int64(len(o.rows)) {
			return o, fmt.Errorf("bad end")
		}
		o.hit = bytes.Contains(end.Stats, []byte("scalar-answer"))
		return o, nil
	}
	eq := func(a, b observation) bool {
		if len(a.rows) != len(b.rows) {
			return false
		}
		for i := range a.rows {
			if !bytes.Equal(a.rows[i], b.rows[i]) {
				return false
			}
		}
		return true
	}
	for _, q := range []struct {
		sql   string
		admit bool
	}{
		{"select count(*),sum(v),min(v),max(v) from a where id < 0", true},
		{"select count(*),sum(v) from a having count(*) < 0", true},
		{"select count(distinct v),sum(distinct v) from a", true},
		{"select count(*),sum(v) from a having count(*) > 0", true},
		{"select count(*) from (select id from a limit 5) x", false},
		{"select count(*),sum(v) from a limit 0", false},
		{"select count(*),sum(v) from a order by count(*)", false},
		{"select count(*) from a where id=(select max(id) from a)", false},
		{"select avg(v) from a", false},
	} {
		r := req(q.sql)
		forced := *r
		forced.Memory = 4 << 20
		expected, e := run(&forced, nil)
		if e != nil {
			t.Fatal("forced", q.sql, e)
		}
		cold, e := run(r, nil)
		if e != nil || cold.hit || !eq(expected, cold) {
			t.Fatal("cold", q.sql, e, cold, expected)
		}
		warm, e := run(r, nil)
		if e != nil || warm.hit != q.admit || !eq(expected, warm) {
			t.Fatal("warm", q.sql, e, warm, expected, q.admit)
		}
		t.Logf("case %q rows%d memo%t", q.sql, len(warm.rows), warm.hit)
	}
	// Callback cancellation/error may produce a prefix but never a cache entry.
	r2 := req("select count(*),sum(v) from a where id>12")
	abort := errors.New("callback stopped")
	if _, e = run(r2, func([]byte) error { return abort }); !errors.Is(e, abort) {
		t.Fatal("callback refusal", e)
	}
	if o, e := run(r2, nil); e != nil || o.hit {
		t.Fatal("failed query memoized", e, o)
	}
	if o, e := run(r2, nil); e != nil || !o.hit {
		t.Fatal("expected repeat", e, o)
	}
	// Exercise actual memo generation accounting; this is an isolated cache,
	// not fabricated native query outputs or a global memory proof.
	var memo sqlScalarAnswers
	for i := 0; i < 160; i++ {
		k := sha256.Sum256([]byte(fmt.Sprint(i)))
		payload := bytes.Repeat([]byte{byte(i)}, sqlScalarAnswerMax)
		memo.put(k, payload)
		got, ok := memo.get(k)
		if !ok || !bytes.Equal(got, payload) {
			t.Fatal("recent key", i)
		}
		got[0] ^= 1
		g2, ok := memo.get(k)
		if !ok || g2[0] != byte(i) {
			t.Fatal("returned alias", i)
		}
		for _, m := range memo.gen {
			var n int64
			for _, v := range m {
				n += int64(len(v) + 128)
			}
			if n > sqlScalarAnswerHalf {
				t.Fatal("generation charge", n)
			}
		}
	}
	if _, ok := memo.get(sha256.Sum256([]byte("0"))); ok {
		t.Fatal("old entry never retired")
	}
	t.Logf("two-generation isolated capacity current%d entries%d/%d", memo.charge, len(memo.gen[0]), len(memo.gen[1]))
}
