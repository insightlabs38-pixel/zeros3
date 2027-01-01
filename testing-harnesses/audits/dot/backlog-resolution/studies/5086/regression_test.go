package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedIndependentFieldMerge5086(t *testing.T) {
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
	schema := &TypedSchema{Number: 1, Next: 7, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1},
		{ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1},
		{ID: 3, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1},
		{ID: 4, Name: "annotation", Type: TypedType{Kind: TypedText}, Since: 1, Optional: true, Nullable: true},
		{ID: 5, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1},
		{ID: 6, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1},
	}}
	base, e := s.TypedCreate(schema, "independent field updates")
	must(e)
	type row struct {
		Filename string `json:"filename"`
		Project  string `json:"project"`
		V        uint64 `json:"v"`
	}
	var source []row
	var lines [][]byte
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5086"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	gz, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(gz)
	for len(source) < 1024 && sc.Scan() {
		var v row
		must(json.Unmarshal(sc.Bytes(), &v))
		source = append(source, v)
		lines = append(lines, bytes.Clone(sc.Bytes()))
	}
	must(sc.Err())
	must(gz.Close())
	must(f.Close())
	if len(source) != 1024 {
		t.Fatal("source count")
	}
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	commit := func(r *RecordsRoot, ops []TypedOp) *RecordsRoot {
		out, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
		must(e)
		return out.Root
	}
	fork := func(r *RecordsRoot) *RecordsRoot {
		v, e := s.RecordsFork(r.ID, r.Gen, "actual fixture fork")
		must(e)
		return v
	}
	field := func(id uint32, v TypedValue) TypedCell { return TypedCell{ID: id, TypedValue: v} }
	large := func(i int) []byte { return bytes.Join(lines[i:i+64], []byte("\n")) }
	var seeds []TypedOp
	for i, v := range source {
		b := lines[i]
		if i < 3 {
			b = large(i)
		}
		seeds = append(seeds, TypedOp{Op: "put", Key: key(i), Set: []TypedCell{field(2, TypedUint(v.V)), field(3, TypedBytes(v.Filename)), field(5, TypedBytes(b)), field(6, TypedBytes(v.Project))}})
	}
	base = commit(base, seeds)
	ours, theirs, want := fork(base), fork(base), fork(base)
	var a, b, c []TypedOp
	// Real source-derived independent changes. Some shared identical changes and missing/null transitions.
	for i := 0; i < 256; i++ {
		j := (i + 257) % len(source)
		av := []TypedCell{field(2, TypedUint(source[j].V+1))}
		bv := []TypedCell{field(3, TypedBytes(source[j].Filename+"-new"))}
		if i%7 == 0 {
			av = append(av, field(4, TypedValue{State: TypedNull}))
			bv = append(bv, field(4, TypedValue{State: TypedNull}))
		}
		if i == 0 {
			bv = append(bv, field(5, TypedBytes(large(128))))
		}
		if i == 1 {
			av = append(av, field(5, TypedBytes(large(192))))
		}
		// Single field common to both is excluded from combined duplicate entries by field ID.
		cv := append([]TypedCell(nil), av...)
		for _, x := range bv {
			if x.ID != 4 {
				cv = append(cv, x)
			}
		}
		a = append(a, TypedOp{Op: "update", Key: key(i), Set: av})
		b = append(b, TypedOp{Op: "update", Key: key(i), Set: bv})
		c = append(c, TypedOp{Op: "update", Key: key(i), Set: cv})
	}
	ours, theirs, want = commit(ours, a), commit(theirs, b), commit(want, c)
	q := RecordsMergeRequest{From: RecordsAt{ID: theirs.ID, Generation: theirs.Gen}, Expect: ours.Gen, Plan: true}
	plain, e := s.RecordsMerge(ours.ID, &q)
	must(e)
	if plain.Status != "conflict" || plain.ConflictCount != 256 {
		t.Fatal("default conflict changed", plain)
	}
	for _, invalid := range [][]uint32{{1, 2}, {2, 2}, {999}, {2}} {
		q.IndependentFields = invalid
		m, e := s.RecordsMerge(ours.ID, &q)
		if len(invalid) == 1 && invalid[0] == 2 {
			must(e)
			if m.Status != "conflict" {
				t.Fatal("not all changed fields are permitted", m)
			}
		} else if e == nil {
			t.Fatal("invalid independent field accepted", invalid)
		}
	}
	q.IndependentFields = []uint32{2, 3, 4, 5}
	p, e := s.RecordsMerge(ours.ID, &q)
	must(e)
	if p.Status != "merged" || p.Resolved != 256 || p.ConflictCount != 0 {
		t.Fatal("plan", p)
	}
	r, e := s.RecordsOpen(ours.ID, 0)
	must(e)
	if r.root.Commitment() != ours.Commitment() {
		t.Fatal("plan published")
	}
	must(r.Close())
	q.Plan = false
	m, e := s.RecordsMerge(ours.ID, &q)
	must(e)
	if m.Status != "merged" || m.Root.Contents() != want.Contents() || m.Root.Rows != 1024 {
		t.Fatal("actual merged contents", m.Root, want)
	}
	got, e := s.TypedOpen(ours.ID, m.Root.Gen)
	must(e)
	for i := 0; i < 256; i++ {
		v, ok, e := got.Get(key(i), nil, false)
		must(e)
		if !ok {
			t.Fatal(i)
		}
		j := (i + 257) % len(source)
		if v.Values[1].Uint() != source[j].V+1 || string(v.Values[2].B) != source[j].Filename+"-new" {
			t.Fatal("real field values", i)
		}
		st := TypedMissing
		if i%7 == 0 {
			st = TypedNull
		}
		if v.Values[3].State != st {
			t.Fatal("state", i, v.Values[3])
		}
		expected := lines[i]
		if i < 3 {
			expected = large(i)
		}
		if i == 0 {
			expected = large(128)
		}
		if i == 1 {
			expected = large(192)
		}
		if !bytes.Equal(v.Values[4].B, expected) {
			t.Fatal("large source", i)
		}
	}
	must(got.Close())
	// Both sides conflict on the same independent field; explicit named resolution retains priority.
	left, right := fork(base), fork(base)
	left = commit(left, []TypedOp{{Op: "update", Key: key(0), Set: []TypedCell{field(2, TypedUint(10))}}})
	right = commit(right, []TypedOp{{Op: "update", Key: key(0), Set: []TypedCell{field(2, TypedUint(11))}}})
	q = RecordsMergeRequest{From: RecordsAt{ID: right.ID, Generation: right.Gen}, Expect: left.Gen, IndependentFields: []uint32{2}}
	m, e = s.RecordsMerge(left.ID, &q)
	must(e)
	if m.Status != "conflict" || m.ConflictCount != 1 {
		t.Fatal("same-field conflict", m)
	}
	q.Resolve = []RecordsResolve{{Tuple: json.RawMessage("[0]"), Take: "theirs"}}
	m, e = s.RecordsMerge(left.ID, &q)
	must(e)
	if m.Root.Contents() != right.Contents() {
		t.Fatal("manual priority")
	}
	// Delete-versus-update remains a conflict.
	left, right = fork(base), fork(base)
	left = commit(left, []TypedOp{{Op: "delete", Key: key(0)}})
	right = commit(right, []TypedOp{{Op: "update", Key: key(0), Set: []TypedCell{field(2, TypedUint(11))}}})
	q = RecordsMergeRequest{From: RecordsAt{ID: right.ID, Generation: right.Gen}, Expect: left.Gen, IndependentFields: []uint32{2}}
	m, e = s.RecordsMerge(left.ID, &q)
	must(e)
	if m.Status != "conflict" {
		t.Fatal("delete conflict", m)
	}
	// Schema divergence is not opted into, even if only one schema changed.
	evolved, e := s.TypedCommit(right.ID, &TypedBatch{Expect: right.Gen, Evolve: []TypedChange{{Op: "rename", Name: "filename", To: "file"}}})
	must(e)
	q.From.Generation = evolved.Root.Gen
	if _, e = s.RecordsMerge(left.ID, &q); e == nil {
		t.Fatal("schema mismatch accepted")
	}
	// Subset of ours; common changed fields agree and ours has one extra field.
	left, right = fork(base), fork(base)
	left = commit(left, []TypedOp{{Op: "update", Key: key(7), Set: []TypedCell{field(2, TypedUint(10)), field(4, TypedValue{State: TypedNull})}}})
	right = commit(right, []TypedOp{{Op: "update", Key: key(7), Set: []TypedCell{field(2, TypedUint(10))}}})
	q = RecordsMergeRequest{From: RecordsAt{ID: right.ID, Generation: right.Gen}, Expect: left.Gen, IndependentFields: []uint32{2, 4}}
	m, e = s.RecordsMerge(left.ID, &q)
	must(e)
	if m.Status != "merged" || m.Root.Contents() != left.Contents() {
		t.Fatal("subset", m)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Logf("real source rows=%d independent resolved=%d exact combined generation and actual field/large/state controls, default/same/delete/schema/explicit resolution all exact", len(source), 256)
}
