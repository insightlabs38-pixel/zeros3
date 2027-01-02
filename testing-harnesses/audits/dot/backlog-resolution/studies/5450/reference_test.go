package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

type e5450 struct {
	Project, Filename, Key, SHA256 string
	V                              int64
}
type out5450 struct {
	filename, label string
	id, v, held     int64
	project         string
}

func TestNativeHeldProbeProjection5450(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5450"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var rows []e5450
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x e5450
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if len(rows) < 4096 {
			rows = append(rows, x)
		}
	}
	if sc.Err() != nil || len(rows) != 4096 {
		t.Fatal("source", len(rows), sc.Err())
	}
	slices.SortStableFunc(rows, func(a, b e5450) int {
		if a.V < b.V {
			return -1
		}
		if a.V > b.V {
			return 1
		}
		return 0
	})
	var ps, hs TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"}],"key":["id"]}`), &ps); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true},{"name":"label","type":"text"}],"key":["id"]}`), &hs); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	p, e := s.TypedCreate(&ps, "projection probe")
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < len(rows); i += 128 {
		q := &TypedBatch{}
		for j := i; j < min(i+128, len(rows)); j++ {
			x := rows[j]
			var v any = x.V
			if j%97 == 0 {
				v = nil
			}
			z, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": j, "v": v, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256}})
			if e != nil {
				t.Fatal(e)
			}
			q.Raw = append(q.Raw, z)
		}
		if _, e = s.TypedCommit(p.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	pr, e := s.RecordsRootAt(p.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	h, e := s.TypedCreate(&hs, "projection held")
	if e != nil {
		t.Fatal(e)
	}
	type hold struct {
		id    int64
		v     int64
		label string
		null  bool
	}
	var held []hold
	q := &TypedBatch{}
	for i := 0; i < 64; i++ {
		at := len(rows)/2 + i%32
		x := rows[at]
		z := hold{int64(i), x.V, x.Filename, i%13 == 0}
		held = append(held, z)
		var v any = z.v
		if z.null {
			v = nil
		}
		b, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "v": v, "label": z.label}})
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
	ctx := context.Background()
	if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: pr.ID, Generation: pr.Gen, Commitment: fmt.Sprintf("%x", pr.Commitment())}, nil); e != nil {
		t.Fatal(e)
	}
	var expected []out5450
	for i, x := range rows {
		if i%97 == 0 {
			continue
		}
		for _, z := range held {
			if !z.null && z.v == x.V {
				expected = append(expected, out5450{x.Filename, z.label, int64(i), x.V, z.id, x.Project})
			}
		}
	}
	from := map[string]SQLFrom{"p": {Records: pr.ID, Generation: pr.Gen, Commitment: fmt.Sprintf("%x", pr.Commitment())}, "h": {Records: hr.ID, Generation: hr.Gen, Commitment: fmt.Sprintf("%x", hr.Commitment())}}
	var active int
	run := func(query string, budget int64, want []out5450, ordinary bool) {
		t.Helper()
		var got []out5450
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: query, Memory: budget, Spill: 1 << 20, From: from}, func(*SQLHead) error { return nil }, func(b []byte) error {
			var a []json.RawMessage
			if e := json.Unmarshal(b, &a); e != nil || len(a) != 6 {
				return fmt.Errorf("row arity %v", e)
			}
			var x out5450
			for i, d := range []any{&x.filename, &x.label, &x.id, &x.v, &x.held, &x.project} {
				if e := json.Unmarshal(a[i], d); e != nil {
					return e
				}
			}
			got = append(got, x)
			return nil
		})
		if e != nil || end.Rows != int64(len(got)) || !slices.Equal(got, want) {
			t.Fatal("projection exact", query, budget, len(got), len(want), e)
		}
		dynamic := strings.Contains(string(end.Stats), "held-keys ")
		if dynamic {
			if ordinary {
				t.Fatal("computed control used dynamic")
			}
			active++
		}
		t.Logf("budget%d dynamic%t rows%d query%q", budget, dynamic, len(got), query)
	}
	for _, budget := range []int64{1 << 20, 4 << 20} {
		for _, limit := range []bool{false, true} {
			end := " order by p.id,h.id"
			want := expected
			if limit {
				end += " limit 20"
				want = want[:min(20, len(want))]
			}
			projection := "select p.filename,h.label,p.id,p.v,h.id,p.project from "
			run(projection+"p join h on p.v=h.v"+end, budget, want, false)
			run(projection+"h join p on h.v=p.v"+end, budget, want, false)
			run(projection+"p join h on p.v=h.v+0"+end, budget, want, true)
		}
	}
	if active == 0 {
		t.Fatal("no native projected dynamic probe")
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	seen := false
	_, e = s.SQL(cancelled, &SQLRequest{Version: sqlVersion, SQL: "select p.filename from p join h on p.v=h.v", From: from}, func(*SQLHead) error { return nil }, func([]byte) error { seen = true; return nil })
	if e == nil || seen {
		t.Fatal("cancellation", seen, e)
	}
	t.Logf("dynamic arms%d matches%d cancellation exact", active, len(expected))
}
