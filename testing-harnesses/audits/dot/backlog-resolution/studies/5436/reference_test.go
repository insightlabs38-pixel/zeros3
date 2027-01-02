package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestNativeClosedFactGroup5436(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5436"))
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
	op := func(i, at int, kind string, makeNull bool) json.RawMessage {
		x := rows[at]
		var tv, vv any = x.T, x.V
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
	candidate := os.Getenv("ZS_CANDIDATE5436") != ""
	const full = "select count(*),count(t),min(t),max(t),count(v),min(v),max(v) from a"
	var facts func(*BagStats) bool
	facts = func(b *BagStats) bool {
		if b == nil {
			return false
		}
		if b.How == "facts" || b.How == "facts-partial" {
			return true
		}
		for _, v := range b.Inputs {
			if facts(v) {
				return true
			}
		}
		return false
	}
	run := func(name string, q string, root *RecordsRoot, expected bool) {
		t.Helper()
		hash := sha256.New()
		rows := 0
		st := time.Now()
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: q, Memory: 4 << 20, From: map[string]SQLFrom{"a": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { fmt.Fprintf(hash, "%d:", len(b)); hash.Write(b); rows++; return nil })
		elapsed := time.Since(st)
		if e != nil || end.Rows != int64(rows) {
			t.Fatal(name, e)
		}
		var stats struct {
			Plan  *BagStats
			Scans []*sqlScanned
		}
		if e = json.Unmarshal(end.Stats, &stats); e != nil {
			t.Fatal(e)
		}
		actual := facts(stats.Plan)
		var partial func(*BagStats) bool
		partial = func(b *BagStats) bool {
			if b == nil {
				return false
			}
			if b.How == "facts-partial" {
				return true
			}
			for _, v := range b.Inputs {
				if partial(v) {
					return true
				}
			}
			return false
		}
		if partial(stats.Plan) != (candidate && (name == "changed-0" || name == "changed-1")) {
			t.Fatal("partial path", name, partial(stats.Plan))
		}
		if actual != (candidate && expected) {
			t.Fatal("fact path", name, actual, candidate, expected)
		}
		t.Logf("case%s rows%d digest%x", name, rows, hash.Sum(nil))
		t.Logf("timing %s facts%t partial%t scans%d elapsedNs%d", name, actual, partial(stats.Plan), len(stats.Scans), elapsed.Nanoseconds())
	}
	learn := func(root *RecordsRoot) {
		t.Helper()
		if _, e := s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
			t.Fatal(e)
		}
	}
	base := head
	run("cold", full, head, false)
	learn(head)
	run("warm", full, head, true)
	run("count-only", "select count(*) from a", head, true)
	run("minmax", "select min(v),max(v) from a", head, true)
	for i, q := range []string{"select count(*) from a where v > 1000000", "select sum(v),count(v) from a", "select min(v+1) from a", "select project,count(*) n from a group by project order by project", "select count(distinct v) from a"} {
		run(fmt.Sprintf("fallback-%d", i), q, head, false)
	}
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
		run(fmt.Sprintf("changed-%d", epoch), full, head, epoch < 2)
		learn(head)
		run(fmt.Sprintf("warm-%d", epoch), full, head, true)
	}
	run("historical", full, base, true)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	run("reopened", full, head, true)
	run("historical-reopened", full, base, true)
	small, e := s.TypedCreate(&schema, "empty fact fallback")
	if e != nil {
		t.Fatal(e)
	}
	run("empty", full, small, false)
}
