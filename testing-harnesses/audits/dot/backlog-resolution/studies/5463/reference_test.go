package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNativeSumFacts5463(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5463"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct {
		Project, Filename, Key, SHA256 string
		T, V                           int64
	}
	var rows []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("source", len(rows), e)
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
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64","nullable":true},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "historical facts ref")
	if e != nil {
		t.Fatal(e)
	}
	type actual struct {
		t, v    int64
		present bool
	}
	model := make([]actual, len(rows))
	op := func(i, at int, kind string, makeNull bool) json.RawMessage {
		x := rows[at]
		var tv, vv any = x.T, x.V
		if i%257 == 0 {
			vv = int64(math.MaxInt64)
		}
		if i%263 == 0 {
			vv = int64(math.MinInt64)
		}
		model[i] = actual{tv.(int64), vv.(int64), !makeNull}
		if makeNull {
			tv = nil
			vv = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": i, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": tv, "v": vv}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < len(rows); i += 256 {
		q := &TypedBatch{}
		for j := i; j < min(len(rows), i+256); j++ {
			q.Raw = append(q.Raw, op(j, j, "insert", j%97 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()

	check := func(name string, root *RecordsRoot, expected []actual, how string) []byte {
		t.Helper()
		var sums [2]big.Int
		var n uint64
		for _, x := range expected {
			if x.present {
				n++
				sums[0].Add(&sums[0], big.NewInt(x.t))
				sums[1].Add(&sums[1], big.NewInt(x.v))
			}
		}
		var wire []byte
		start := time.Now()
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(t),sum(t),avg(t),count(v),sum(v),avg(v) from a", From: map[string]SQLFrom{"a": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { wire = bytes.Clone(b); return nil })
		elapsed := time.Since(start)
		if e != nil || end.Rows != 1 {
			t.Fatal("native SQL", name, e)
		}
		var x []json.RawMessage
		if e = json.Unmarshal(wire, &x); e != nil || len(x) != 7 || string(x[0]) != fmt.Sprint(len(expected)) {
			t.Fatal("SQL wire", name, string(wire), e)
		}
		for i := range sums {
			if string(x[1+i*3]) != fmt.Sprint(n) {
				t.Fatal("native count", name)
			}
			if n == 0 {
				if string(x[2+i*3]) != "null" || string(x[3+i*3]) != "null" {
					t.Fatal("empty semantics")
				}
				continue
			}
			if strings.Trim(string(x[2+i*3]), "\"") != sums[i].String() {
				t.Fatal("native decimal sum", name, i, string(x[2+i*3]), &sums[i])
			}
			var a float64
			if e = json.Unmarshal(x[3+i*3], &a); e != nil {
				t.Fatal(e)
			}
			ref, _ := new(big.Rat).SetFrac(&sums[i], new(big.Int).SetUint64(n)).Float64()
			if math.Float64bits(ref) != math.Float64bits(a) {
				t.Fatal("native exact mean", name, i, ref, a)
			}
		}
		actual := "ordinary"
		if bytes.Contains(end.Stats, []byte("sum-facts-partial")) {
			actual = "sum-facts-partial"
		} else if bytes.Contains(end.Stats, []byte("sum-facts")) {
			actual = "sum-facts"
		}
		if actual != how {
			t.Fatal("native path", name, actual, how, string(end.Stats))
		}
		t.Logf("case%s gen%d rows%d how%s elapsedNs%d result%s", name, root.Gen, root.Rows, actual, elapsed.Nanoseconds(), wire)
		return wire
	}
	analyze := func(root *RecordsRoot) {
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
			t.Fatal(e)
		}
	}
	check("cold", head, model, "ordinary")
	check("repeated-before-learning", head, model, "ordinary")
	start := time.Now()
	analyze(head)
	t.Log("requested analysis time", time.Since(start))
	check("learned", head, model, "sum-facts")
	base := head
	baseModel := slices.Clone(model)
	for epoch := 0; epoch < 3; epoch++ {
		q := &TypedBatch{}
		for i := 0; i < 32; i++ {
			j := i + epoch*64
			if epoch == 2 {
				j = i * 659 % len(rows)
			}
			q.Raw = append(q.Raw, op(j, (j+1234)%len(rows), "put", i%7 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
		head, e = s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		check(fmt.Sprintf("changed-%d", epoch), head, model, "sum-facts-partial")
		check(fmt.Sprintf("repeat-%d", epoch), head, model, "sum-facts")
	}
	baseWire := check("historical", base, baseModel, "sum-facts")
	headWire := check("parallel-preflight", head, model, "sum-facts")
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			root, expected := base, baseWire
			if i%2 != 0 {
				root, expected = head, headWire
			}
			var got []byte
			end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(t),sum(t),avg(t),count(v),sum(v),avg(v) from a", From: map[string]SQLFrom{"a": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
			if e != nil || end.Rows != 1 || !bytes.Equal(got, expected) || !bytes.Contains(end.Stats, []byte("sum-facts")) {
				t.Error("parallel exact", i, e, string(got))
			}
		}(i)
	}
	wg.Wait()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	check("reopened-cold", head, model, "ordinary")
	analyze(head)
	check("reopened-learned", head, model, "sum-facts")
	// Nonqualifying filtered, distinct, computed or mixed min paths remain stock.
	for _, text := range []string{"select sum(v) from a where id<20", "select sum(distinct v) from a", "select sum(v+1) from a", "select sum(v),min(v) from a"} {
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: text, From: map[string]SQLFrom{"a": {Records: head.ID, Generation: head.Gen, Commitment: fmt.Sprintf("%x", head.Commitment())}}}, func(*SQLHead) error { return nil }, func([]byte) error { return nil })
		// The computed v+1 case can overflow on the signed extreme fixture; it
		// must remain stock, retaining that ordinary error.
		if e != nil && text != "select sum(v+1) from a" {
			t.Fatal("ordinary control", text, e)
		}
		if e == nil && bytes.Contains(end.Stats, []byte("sum-facts")) {
			t.Fatal("unsupported fast path", text)
		}
	}
}
func TestNativeSumFactCapacity5463(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	old := qpKnownBytes
	qpKnownBytes = 8 << 10
	defer func() { qpKnownBytes = old }()
	var field qpID
	field[0] = 1
	if s.qpSumRequest(field) || !s.qpSumRequest(field) {
		t.Fatal("demand admission")
	}
	for i := 0; i < 96; i++ {
		var k qpSumKey
		k.field = field
		k.node[0] = byte(i)
		k.lo = "a"
		k.hi = "b"
		s.qpSumPut(k, qpSumCarry{rows: 1, present: 1, lo: uint64(i)})
	}
	k := &s.vols.plans
	k.mu.Lock()
	n := len(k.sumLeaves[0]) + len(k.sumLeaves[1])
	c := k.bytes
	k.mu.Unlock()
	if n >= 96 || c > qpKnownBytes/2+256 {
		t.Fatal("unbounded", n, c)
	}
	var newest qpSumKey
	newest.field = field
	newest.node[0] = 95
	newest.lo = "a"
	newest.hi = "b"
	if v, ok := s.qpSumGet(newest); !ok || v.lo != 95 {
		t.Fatal("recent cache", v, ok)
	}
	newest.hi = "c"
	if _, ok := s.qpSumGet(newest); ok {
		t.Fatal("wrong partition")
	}
	newest.hi = "b"
	newest.field[0] = 2
	if _, ok := s.qpSumGet(newest); ok {
		t.Fatal("wrong interpretation")
	}
	var carry qpSumCarry
	carry.rows = 1
	carry.present = 1
	carry.lo = math.MaxUint64
	carry.hi = -1
	if !carry.add(qpSumCarry{rows: 1, present: 1, lo: 1}) || carry.lo != 0 || carry.hi != 0 || carry.rows != 2 {
		t.Fatal("signed carry", carry)
	}
	for i := 0; i < 1000; i++ {
		var id qpID
		id[0] = byte(i)
		id[1] = byte(i >> 8)
		s.qpSumRequest(id)
	}
	if len(k.sumRequested) != 256 {
		t.Fatal("registry bound", len(k.sumRequested))
	}
	t.Logf("pressure entries%d charge%d demand%d", n, c, len(k.sumRequested))
}
