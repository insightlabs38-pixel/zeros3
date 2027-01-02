package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
)

type event5453 struct {
	Project, Filename, Key, SHA256 string
	V                              int64
}

func TestNativeScalarAnswerCache5453(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5453"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var rows []event5453
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5453
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if len(rows) < 8192 {
			rows = append(rows, x)
		}
	}
	if sc.Err() != nil || len(rows) != 8192 {
		t.Fatal("source", len(rows), sc.Err())
	}
	var ps, hs TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"}],"key":["id"]}`), &ps); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &hs); e != nil {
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
	p, e := s.TypedCreate(&ps, "scalar answer probe")
	if e != nil {
		t.Fatal(e)
	}
	op := func(i int, x event5453, kind string) json.RawMessage {
		var v any = x.V
		if i%97 == 0 {
			v = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": i, "v": v, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < len(rows); i += 256 {
		q := &TypedBatch{}
		for j := i; j < min(i+256, len(rows)); j++ {
			q.Raw = append(q.Raw, op(j, rows[j], "insert"))
		}
		if _, e = s.TypedCommit(p.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	pr, e := s.RecordsRootAt(p.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	h, e := s.TypedCreate(&hs, "scalar answer held")
	if e != nil {
		t.Fatal(e)
	}
	keys := map[int64]int64{}
	q := &TypedBatch{}
	for i := 0; i < 128; i++ {
		x := rows[i*31%len(rows)]
		keys[x.V]++
		b, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "v": x.V}})
		if e != nil {
			t.Fatal(e)
		}
		q.Raw = append(q.Raw, b)
	}
	if _, e = s.TypedCommit(h.ID, q); e != nil {
		t.Fatal(e)
	}
	hr, e := s.RecordsRootAt(h.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	expected := func(r []event5453, threshold int64) []byte {
		var count, sum int64
		for i, x := range r {
			if i%97 == 0 || x.V < threshold {
				continue
			}
			n := keys[x.V]
			count += n
			sum += x.V * n
		}
		if count == 0 {
			return []byte("[0,null]")
		}
		return []byte(fmt.Sprintf("[%d,%q]", count, fmt.Sprint(sum)))
	}
	req := func(root *RecordsRoot, threshold int64) *SQLRequest {
		return &SQLRequest{Version: sqlVersion, SQL: "select count(*),sum(p.v) from p join h on p.v=h.v where p.v >= $1", Params: []json.RawMessage{json.RawMessage(fmt.Sprint(threshold))}, From: map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, "h": {Records: hr.ID, Generation: hr.Gen, Commitment: fmt.Sprintf("%x", hr.Commitment())}}}
	}
	ctx := context.Background()
	run := func(name string, r *SQLRequest, want []byte, hit, mutate bool) string {
		t.Helper()
		var got []byte
		var cut string
		end, e := s.SQL(ctx, r, func(h *SQLHead) error { cut = h.Cut; return nil }, func(b []byte) error {
			got = bytes.Clone(b)
			if mutate && len(b) > 0 {
				b[0] = 0
			}
			return nil
		})
		if e != nil || end.Rows != 1 || !bytes.Equal(got, want) {
			t.Fatal(name, string(got), string(want), e)
		}
		actual := bytes.Contains(end.Stats, []byte("scalar-answer"))
		if actual != hit {
			t.Fatal("memo path", name, actual, hit, string(end.Stats))
		}
		t.Logf("case%s hit%t cut%s result%s", name, actual, cut, got)
		return cut
	}
	baseReq := req(pr, 0)
	baseWant := expected(rows, 0)
	cut := run("cold", baseReq, baseWant, false, true)
	run("warm", baseReq, baseWant, true, true)
	run("warm-after-callback", baseReq, baseWant, true, false)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var got []byte
			end, e := s.SQL(ctx, baseReq, func(*SQLHead) error { return nil }, func(b []byte) error {
				got = bytes.Clone(b)
				if len(b) > 0 {
					b[0] = 0
				}
				return nil
			})
			if e != nil || end.Rows != 1 || !bytes.Equal(got, baseWant) || !bytes.Contains(end.Stats, []byte("scalar-answer")) {
				t.Error("concurrent memo", e, string(got))
			}
		}()
	}
	wg.Wait()

	budget := *baseReq
	budget.Memory = 4 << 20
	run("explicit-budget", &budget, baseWant, false, false)
	other := req(pr, 1000000)
	run("different-param", other, expected(rows, 1000000), false, false)
	run("different-param-repeat", other, expected(rows, 1000000), true, false)
	edited := slices.Clone(rows)
	batch := &TypedBatch{}
	for i := 0; i < 32; i++ {
		j := i * 19
		edited[j] = rows[(j+1017)%len(rows)]
		batch.Raw = append(batch.Raw, op(j, edited[j], "put"))
	}
	if _, e = s.TypedCommit(p.ID, batch); e != nil {
		t.Fatal(e)
	}
	next, e := s.RecordsRootAt(p.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	nextReq := req(next, 0)
	nextWant := expected(edited, 0)
	run("changed", nextReq, nextWant, false, false)
	run("changed-repeat", nextReq, nextWant, true, false)
	run("historical", baseReq, baseWant, true, false)
	wrong := *nextReq
	wrong.Cut = cut
	seen := false
	if _, e = s.SQL(ctx, &wrong, func(*SQLHead) error { return nil }, func([]byte) error { seen = true; return nil }); e == nil || seen {
		t.Fatal("wrong cut", seen, e)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	seen = false
	if _, e = s.SQL(cancelled, baseReq, func(*SQLHead) error { return nil }, func([]byte) error { seen = true; return nil }); e == nil || seen {
		t.Fatal("cancelled memo", seen, e)
	}
	// A non-scalar result must not use the scalar memo.
	ordinary := *baseReq
	ordinary.SQL = "select p.id from p where p.v>= $1 limit 2"
	if end, e := s.SQL(ctx, &ordinary, func(*SQLHead) error { return nil }, func([]byte) error { return nil }); e != nil || bytes.Contains(end.Stats, []byte("scalar-answer")) {
		t.Fatal("non-scalar", e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	run("reopened-cold", baseReq, baseWant, false, false)
	run("reopened-warm", baseReq, baseWant, true, false)
	if n, e := s.RecordsRetain(p.ID, 1); e != nil || n == 0 {
		t.Fatal("retention", n, e)
	}
	seen = false
	if _, e = s.SQL(ctx, baseReq, func(*SQLHead) error { return nil }, func([]byte) error { seen = true; return nil }); e == nil || seen {
		t.Fatal("pruned cached source", seen, e)
	}

}
