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

func TestTypedIndependentFieldMergeRename5152(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	zeroDefault := TypedUint(0)
	schema := &TypedSchema{Number: 1, Next: 6, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1},
		{ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1, Default: &zeroDefault},
		{ID: 3, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1},
		{ID: 4, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1},
		{ID: 5, Name: "annotation", Type: TypedType{Kind: TypedText}, Since: 1, Optional: true, Nullable: true},
	}}
	base, e := s.TypedCreate(schema, "rename only independent fields")
	must(e)
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5152"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	type row struct {
		V        uint64
		Filename string
	}
	var rows []row
	var lines [][]byte
	for len(rows) < 1024 && sc.Scan() {
		var r row
		must(json.Unmarshal(sc.Bytes(), &r))
		rows = append(rows, r)
		lines = append(lines, bytes.Clone(sc.Bytes()))
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(rows) != 1024 {
		t.Fatal(len(rows))
	}
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	cell := func(id uint32, v TypedValue) TypedCell { return TypedCell{ID: id, TypedValue: v} }
	put := func(i int, op string, v ...TypedCell) TypedOp { return TypedOp{Op: op, Key: key(i), Set: v} }
	commit := func(r *RecordsRoot, ops []TypedOp, evolve ...TypedChange) *RecordsRoot {
		q, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops, Evolve: evolve})
		must(e)
		return q.Root
	}
	fork := func(r *RecordsRoot) *RecordsRoot {
		q, e := s.RecordsFork(r.ID, r.Gen, "fixture fork")
		must(e)
		return q
	}
	large := func(i int) []byte { return bytes.Join(lines[i:i+64], []byte("\n")) }
	var seed []TypedOp
	for i, r := range rows {
		seed = append(seed, put(i, "put", cell(2, TypedUint(r.V)), cell(3, TypedBytes(r.Filename)), cell(4, TypedBytes(lines[i]))))
	}
	base = commit(base, seed)
	ours, theirs, want := fork(base), fork(base), fork(base)
	rename := []TypedChange{{Op: "rename", Name: "id", To: "ordinal"}, {Op: "rename", Name: "filename", To: "name"}, {Op: "rename", Name: "source", To: "original"}}
	ours = commit(ours, nil, rename[:2]...)
	ours = commit(ours, nil, rename[2:]...)
	want = commit(want, nil, rename[:2]...)
	want = commit(want, nil, rename[2:]...)
	if ours.SchemaHash == base.SchemaHash || ours.SchemaHash != want.SchemaHash || ours.Schema != 3 {
		t.Fatal("schema fixture")
	}
	var a, b, c []TypedOp
	for i := 0; i < 256; i++ {
		av := []TypedCell{cell(2, TypedUint(rows[i+257].V+1))}
		bv := []TypedCell{cell(3, TypedBytes(rows[i+257].Filename+"-remote"))}
		if i == 0 {
			bv = append(bv, cell(4, TypedBytes(large(300))))
		}
		if i == 1 {
			av = append(av, cell(4, TypedBytes(large(400))))
		}
		if i%13 == 0 {
			av = append(av, cell(5, TypedValue{State: TypedNull}))
			bv = append(bv, cell(5, TypedValue{State: TypedNull}))
		}
		cv := append([]TypedCell(nil), av...)
		for _, v := range bv {
			if v.ID != 5 {
				cv = append(cv, v)
			}
		}
		a = append(a, put(i, "update", av...))
		b = append(b, put(i, "update", bv...))
		c = append(c, put(i, "update", cv...))
	}
	ours = commit(ours, a)
	theirs = commit(theirs, b)
	want = commit(want, c)
	req := RecordsMergeRequest{From: RecordsAt{ID: theirs.ID, Generation: theirs.Gen}, Expect: ours.Gen, Plan: true}
	res, e := s.RecordsMerge(ours.ID, &req)
	must(e)
	if res.Status != "conflict" || res.ConflictCount != 256 {
		t.Fatal("default conflicts changed", res)
	}
	req.IndependentFields = []uint32{2, 3, 4, 5}
	res, e = s.RecordsMerge(ours.ID, &req)
	must(e)
	if res.Status != "merged" || res.ConflictCount != 0 || res.Resolved != 256 {
		t.Fatal("rename merge plan", res)
	}
	old, e := s.RecordsRootAt(ours.ID, 0)
	must(e)
	if old.commit != ours.commit {
		t.Fatal("plan published")
	}
	req.Plan = false
	res, e = s.RecordsMerge(ours.ID, &req)
	must(e)
	if res.Status != "merged" || res.Root.Contents() != want.Contents() || res.Root.SchemaHash != ours.SchemaHash {
		t.Fatal("exact combined renamed contents", res.Root, want)
	}
	rd, e := s.TypedOpen(ours.ID, res.Root.Gen)
	must(e)
	if field, ok := rd.Schema().Field("name"); !ok || field.ID != 3 {
		t.Fatal("renamed field ID")
	}
	if _, ok := rd.Schema().Field("filename"); ok {
		t.Fatal("old name accepted")
	}
	for i := 0; i < 256; i++ {
		v, ok, e := rd.Get(key(i), []string{"ordinal", "size", "name", "original", "annotation"}, false)
		must(e)
		if !ok {
			t.Fatal("missing")
		}
		if v.Values[0].Uint() != uint64(i) || v.Values[1].Uint() != rows[i+257].V+1 || string(v.Values[2].B) != rows[i+257].Filename+"-remote" {
			t.Fatal("typed values", i)
		}
		expected := lines[i]
		if i == 0 {
			expected = large(300)
		}
		if i == 1 {
			expected = large(400)
		}
		if !bytes.Equal(v.Values[3].B, expected) {
			t.Fatal("large source mismatch", i)
		}
		state := TypedMissing
		if i%13 == 0 {
			state = TypedNull
		}
		if v.Values[4].State != state {
			t.Fatal("state", i)
		}
	}
	must(rd.Close())
	// Refuse semantic schema changes even if a rename also happened; no unapproved dropping/widening/default/state changes.
	controls := [][]TypedChange{
		{{Op: "rename", Name: "filename", To: "name"}, {Op: "alter", Name: "size", Default: json.RawMessage("7")}},
		{{Op: "rename", Name: "filename", To: "name"}, {Op: "alter", Name: "size", Nullable: true}},
		{{Op: "rename", Name: "filename", To: "name"}, {Op: "drop", Name: "annotation"}},
		{{Op: "rename", Name: "filename", To: "name"}, {Op: "add", Field: &typedFieldJSON{Name: "extra", Type: TypedType{Kind: TypedUint64}, Default: json.RawMessage("7")}}},
	}
	for i, c := range controls {
		l, r := fork(base), fork(base)
		l = commit(l, nil, c...)
		l = commit(l, []TypedOp{put(10, "update", cell(2, TypedUint(9)))})
		r = commit(r, []TypedOp{put(10, "update", cell(3, TypedBytes("changed")))})
		req := RecordsMergeRequest{From: RecordsAt{ID: r.ID, Generation: r.Gen}, Expect: l.Gen, IndependentFields: []uint32{2, 3}, Plan: true}
		if _, e = s.RecordsMerge(l.ID, &req); e == nil {
			t.Fatal("semantic schema accepted", i)
		}
		x, e := s.RecordsRootAt(l.ID, 0)
		must(e)
		if x.commit != l.commit {
			t.Fatal("refusal published")
		}
	}
	// A semantic intermediate change later reverted must not masquerade as name-only history.
	l0, r0 := fork(base), fork(base)
	l0 = commit(l0, nil, TypedChange{Op: "alter", Name: "size", Default: json.RawMessage("7")})
	l0 = commit(l0, nil, TypedChange{Op: "alter", Name: "size", Default: json.RawMessage("0")})
	l0 = commit(l0, nil, rename...)
	l0 = commit(l0, []TypedOp{put(10, "update", cell(2, TypedUint(9)))})
	r0 = commit(r0, []TypedOp{put(10, "update", cell(3, TypedBytes("changed")))})
	req = RecordsMergeRequest{From: RecordsAt{ID: r0.ID, Generation: r0.Gen}, Expect: l0.Gen, IndependentFields: []uint32{2, 3}, Plan: true}
	if _, e = s.RecordsMerge(l0.ID, &req); e == nil {
		t.Fatal("reverted intermediate default accepted")
	}
	// Reverse direction deliberately stays unsupported, because stage is on ours and does not own the result schema.
	l, r := fork(base), fork(base)
	r = commit(r, nil, rename...)
	l = commit(l, []TypedOp{put(12, "update", cell(2, TypedUint(10)))})
	r = commit(r, []TypedOp{put(12, "update", cell(3, TypedBytes("remote")))})
	req = RecordsMergeRequest{From: RecordsAt{ID: r.ID, Generation: r.Gen}, Expect: l.Gen, IndependentFields: []uint32{2, 3}, Plan: true}
	if _, e = s.RecordsMerge(l.ID, &req); e == nil {
		t.Fatal("reverse schema accepted")
	}
	// Renamed same-field disagreement still conflicts.
	l, r = fork(base), fork(base)
	l = commit(l, nil, rename...)
	l = commit(l, []TypedOp{put(13, "update", cell(2, TypedUint(10)))})
	r = commit(r, []TypedOp{put(13, "update", cell(2, TypedUint(11)))})
	req = RecordsMergeRequest{From: RecordsAt{ID: r.ID, Generation: r.Gen}, Expect: l.Gen, IndependentFields: []uint32{2}, Plan: true}
	res, e = s.RecordsMerge(l.ID, &req)
	must(e)
	if res.Status != "conflict" || res.ConflictCount != 1 {
		t.Fatal("same field accepted", res)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Log("1024 real rows; 256 explicit name-only schema conflicts resolved to exact combined contents; historical values, key rename, large/state/default/drop/add and direction controls exact")
}
