package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df236Model is the independent model of a collection: a plain map per generation.
type df236Model map[string][]byte

func (m df236Model) clone() df236Model { return maps.Clone(m) }

// df236Value is a value of one of the lengths a consumer has: empty, short, inline at the bound, just past it, and chunked.
func df236Value(r *rand.Rand, seed int) []byte {
	var n int
	switch r.IntN(10) {
	case 0:
		n = 0
	case 1, 2, 3, 4:
		n = 1 + r.IntN(200)
	case 5:
		n = recInlineMax
	case 6:
		n = recInlineMax + 1
	case 7, 8:
		n = 2<<10 + r.IntN(30<<10)
	default:
		n = 64<<10 + r.IntN(400<<10)
	}
	b := make([]byte, n)
	x := rand.New(rand.NewPCG(uint64(seed), uint64(n)))
	for i := range b {
		if i%64 < 48 { // part repeats, part does not, as records of a consumer do
			b[i] = byte(i * 7)
		} else {
			b[i] = byte(x.Uint32())
		}
	}
	return b
}

func df236Key(r *rand.Rand, n int) string {
	switch r.IntN(4) {
	case 0:
		return fmt.Sprintf("user/%06d", r.IntN(n))
	case 1:
		return fmt.Sprintf("order/%04d/%03d", r.IntN(n/8+1), r.IntN(16))
	case 2:
		return string([]byte{0, 0xff, byte(r.IntN(n % 250)), byte(r.IntN(4))}) // bytes that are not text
	}
	return strings.Repeat("k", 1+r.IntN(40)) + fmt.Sprint(r.IntN(n))
}

// df236Check compares one generation with the model: every record by a scan in both directions, values, and point reads.
func df236Check(t *testing.T, s *Store, id string, gen uint64, m df236Model) {
	t.Helper()
	rd, err := s.RecordsOpen(id, gen)
	mustOK(t, err)
	defer rd.Close()
	keys := slices.Sorted(maps.Keys(m))
	var got []string
	_, err = rd.Scan(RecordsScan{Values: true}, func(r Record) error {
		if !bytes.Equal(r.Value, m[r.Key]) || r.SHA256 != sha256.Sum256(m[r.Key]) || r.Size != int64(len(m[r.Key])) {
			return fmt.Errorf("key %q: value differs", r.Key)
		}
		got = append(got, r.Key)
		return nil
	})
	mustOK(t, err)
	if !slices.Equal(got, keys) {
		t.Fatalf("generation %d: scan has %d keys, the model %d", gen, len(got), len(keys))
	}
	var down []string
	_, err = rd.Scan(RecordsScan{Reverse: true}, func(r Record) error { down = append(down, r.Key); return nil })
	mustOK(t, err)
	slices.Reverse(down)
	if !slices.Equal(down, keys) {
		t.Fatalf("generation %d: descending scan differs", gen)
	}
	var kb, vb int64
	for k, v := range m {
		kb += int64(len(k))
		vb += int64(len(v))
	}
	if r := rd.Root(); r.Records != int64(len(m)) || r.KeyBytes != kb || r.ValueBytes != vb {
		t.Fatalf("generation %d: counts %d/%d/%d, the model %d/%d/%d", gen, r.Records, r.KeyBytes, r.ValueBytes, len(m), kb, vb)
	}
	for i, k := range keys {
		if i%7 != 0 {
			continue
		}
		v, ok, err := rd.Get(k)
		mustOK(t, err)
		if !ok || !bytes.Equal(v, m[k]) {
			t.Fatalf("generation %d: get %q", gen, k)
		}
	}
	if _, ok, err := rd.Get("absent/key"); err != nil || ok {
		t.Fatalf("absent key: %v %v", ok, err)
	}
}

// df236Ranges checks ranges, prefixes, continuation and limits against the model.
func df236Ranges(t *testing.T, s *Store, id string, gen uint64, m df236Model, r *rand.Rand) {
	t.Helper()
	rd, err := s.RecordsOpen(id, gen)
	mustOK(t, err)
	defer rd.Close()
	keys := slices.Sorted(maps.Keys(m))
	for range 12 {
		q := RecordsScan{Reverse: r.IntN(2) == 0, Limit: 1 + r.IntN(9)}
		switch r.IntN(3) {
		case 0:
			q.Prefix = []string{"user/00", "order/00", "kk", "\x00\xff", "zz"}[r.IntN(5)]
		case 1:
			a, b := keys[r.IntN(len(keys))], keys[r.IntN(len(keys))]
			q.From, q.To = min(a, b), max(a, b)
		}
		var want []string
		lo, hi := q.bounds()
		for _, k := range keys {
			if k >= lo && (hi == "" || k < hi) && strings.HasPrefix(k, q.Prefix) {
				want = append(want, k)
			}
		}
		if q.Reverse {
			slices.Reverse(want)
		}
		var got []string
		for page := 0; ; page++ {
			next, err := rd.Scan(q, func(x Record) error { got = append(got, x.Key); return nil })
			mustOK(t, err)
			if next == "" {
				break
			}
			if q.After = next; page > len(keys) {
				t.Fatal("a scan does not end")
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("scan %+v: %d keys, want %d", q, len(got), len(want))
		}
	}
}

// df236Snapshot reads a generation into a model.
func df236Snapshot(t *testing.T, s *Store, id string, gen uint64) df236Model {
	t.Helper()
	rd, err := s.RecordsOpen(id, gen)
	mustOK(t, err)
	defer rd.Close()
	m := df236Model{}
	_, err = rd.Scan(RecordsScan{Values: true}, func(r Record) error { m[r.Key] = r.Value; return nil })
	mustOK(t, err)
	return m
}

// Every generation of a collection reads back as the model had it, through dense loads, sparse batches, deletes,
// mixed lengths and keys that are not text, and diffs of any two generations are the model's differences.
func TestDF236RecordsModel(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(236, 1))
	root, err := s.RecordsCreate("model")
	mustOK(t, err)
	id := root.ID
	models := map[uint64]df236Model{1: {}}
	cur := df236Model{}
	gen := uint64(1)
	seed := 0
	for step := range 14 {
		var b RecordBatch
		dense := step == 0 || step == 7
		n := 1 + r.IntN(6)
		if dense {
			n = 400 + r.IntN(300)
		}
		seen := map[string]bool{}
		for range n {
			k := df236Key(r, 900)
			if seen[k] {
				continue
			}
			seen[k] = true
			seed++
			if _, had := cur[k]; had && r.IntN(4) == 0 {
				b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
				continue
			}
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: df236Value(r, seed)})
		}
		b.Expect = gen
		res, err := s.RecordsCommit(id, &b)
		mustOK(t, err)
		for _, o := range b.Ops {
			if o.Op == "put" {
				cur[o.Key] = o.Value
			} else {
				delete(cur, o.Key)
			}
		}
		gen = res.Root.Gen
		models[gen] = cur.clone()
		if !dense && res.NodeBytes > 64*int64(recNodeMax) {
			t.Errorf("a sparse batch of %d records wrote %d node bytes", len(b.Ops), res.NodeBytes)
		}
	}
	for g, m := range models {
		df236Check(t, s, id, g, m)
	}
	df236Ranges(t, s, id, gen, models[gen], r)
	df236Ranges(t, s, id, 2, models[2], r)
	gens := slices.Sorted(maps.Keys(models))
	for range 10 {
		a, b := gens[r.IntN(len(gens))], gens[r.IntN(len(gens))]
		d, err := s.RecordsDiff(id, a, "", b, false)
		mustOK(t, err)
		ma, mb := models[a], models[b]
		want := 0
		for k := range ma {
			if v, ok := mb[k]; !ok || !bytes.Equal(v, ma[k]) {
				want++
			}
		}
		for k := range mb {
			if _, ok := ma[k]; !ok {
				want++
			}
		}
		if len(d.Changes) != want || d.Same != (want == 0) {
			t.Fatalf("diff %d..%d: %d changes, the model %d", a, b, len(d.Changes), want)
		}
		for _, c := range d.Changes {
			_, inA := ma[c.Key]
			_, inB := mb[c.Key]
			if c.Op != map[[2]bool]string{{true, false}: "delete", {false, true}: "put", {true, true}: "change"}[[2]bool{inA, inB}] {
				t.Fatalf("diff %d..%d: %q is %s", a, b, c.Key, c.Op)
			}
		}
		if a != b && len(d.Changes) < 10 && d.NodesRead > 8*(len(d.Changes)+1) {
			t.Errorf("diff %d..%d of %d changes read %d nodes", a, b, len(d.Changes), d.NodesRead)
		}
	}
	// The same records reached by another history have the same contents digest, in another collection.
	last := models[gen]
	other, err := s.RecordsCreate("")
	mustOK(t, err)
	keys := slices.Sorted(maps.Keys(last))
	r.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
	for len(keys) > 0 {
		n := min(len(keys), 1+r.IntN(200))
		var b RecordBatch
		for _, k := range keys[:n] {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: last[k]})
		}
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: "transient", Value: []byte("x")})
		_, err := s.RecordsCommit(other.ID, &b)
		mustOK(t, err)
		_, err = s.RecordsCommit(other.ID, &RecordBatch{Ops: []RecordOp{{Op: "delete", Key: "transient"}}})
		mustOK(t, err)
		keys = keys[n:]
	}
	a, err := s.RecordsRootAt(id, 0)
	mustOK(t, err)
	b, err := s.RecordsRootAt(other.ID, 0)
	mustOK(t, err)
	if a.Contents() != b.Contents() || a.Commitment() == b.Commitment() {
		t.Fatalf("contents %x and %x of equal records", a.Contents(), b.Contents())
	}
	d, err := s.RecordsDiff(id, 0, other.ID, 0, false)
	mustOK(t, err)
	if !d.Same || len(d.Changes) != 0 || d.NodesRead != 0 {
		t.Fatalf("diff of equal collections: %+v", d)
	}
	res, err := s.Verify(true)
	mustOK(t, err)
	og, _ := s.RecordsGenerations(other.ID)
	if !res.OK() || res.RecordsRootCount != len(models)+len(og) {
		t.Fatalf("verify: %d roots, %+v", res.RecordsRootCount, res.Issues)
	}
}

// Conditions hold or nothing is written; an expected head refuses another; a batch is bounded.
func TestDF236RecordsBatchConditions(t *testing.T) {
	s := newTestStore(t)
	root, err := s.RecordsCreate("")
	mustOK(t, err)
	id := root.ID
	commit := func(b RecordBatch) (*RecordBatchResult, error) { return s.RecordsCommit(id, &b) }
	put := func(k, v string) RecordOp { return RecordOp{Op: "put", Key: k, Value: []byte(v)} }
	res, err := commit(RecordBatch{Ops: []RecordOp{put("a", "1"), put("b", "2"), {Op: "put", Key: "big", Value: bytes.Repeat([]byte("xyz"), 100<<10)}}})
	mustOK(t, err)
	if res.Root.Gen != 2 || res.New != 3 || res.ChunksNew == 0 {
		t.Fatalf("first batch: %+v", res)
	}
	sumA := fmt.Sprintf("%x", sha256.Sum256([]byte("1")))
	cases := []struct {
		name string
		b    RecordBatch
		err  error
	}{
		{"absent but present", RecordBatch{Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("9"), If: "absent"}, put("c", "3")}}, errRecordsCheck},
		{"present but absent", RecordBatch{Ops: []RecordOp{{Op: "delete", Key: "zz", If: "present"}, put("c", "3")}}, errRecordsCheck},
		{"wrong digest", RecordBatch{Ops: []RecordOp{{Op: "check", Key: "b", SHA256: sumA}, put("c", "3")}}, errRecordsCheck},
		{"stale head", RecordBatch{Expect: 1, Ops: []RecordOp{put("c", "3")}}, errRecordsConflict},
		{"twice", RecordBatch{Ops: []RecordOp{put("c", "3"), put("c", "4")}}, errRecords},
		{"empty key", RecordBatch{Ops: []RecordOp{put("", "3")}}, errRecords},
		{"long key", RecordBatch{Ops: []RecordOp{put(strings.Repeat("k", recMaxKey+1), "3")}}, errRecords},
		{"no ops", RecordBatch{}, errRecords},
	}
	for _, c := range cases {
		if _, err := commit(c.b); !errors.Is(err, c.err) {
			t.Fatalf("%s: %v", c.name, err)
		}
		if g, _ := s.RecordsGenerations(id); len(g) != 2 {
			t.Fatalf("%s: a refused batch made a generation", c.name)
		}
	}
	var failed *RecordsFailed
	if _, err := commit(cases[0].b); !errors.As(err, &failed) || failed.Index != 0 || failed.Key != "a" {
		t.Fatalf("failed condition: %v", err)
	}
	// Conditions that hold; a check alone makes no generation; puts of the same value change nothing but the generation.
	res, err = commit(RecordBatch{Expect: 2, Ops: []RecordOp{{Op: "check", Key: "a", SHA256: sumA}}})
	if mustOK(t, err); res.Committed || res.Root.Gen != 2 {
		t.Fatalf("check only: %+v", res)
	}
	res, err = commit(RecordBatch{Expect: 2, Note: "swap", Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("1"), SHA256: sumA}, {Op: "delete", Key: "b", If: "present"},
		{Op: "put", Key: "c", Value: nil, If: "absent"}, {Op: "delete", Key: "nothing"}}})
	mustOK(t, err)
	if !res.Committed || res.Unchanged != 1 || res.Deleted != 1 || res.New != 1 || res.Absent != 1 || res.Root.Note != "swap" || res.Root.Records != 3 {
		t.Fatalf("batch: %+v", res)
	}
	df236Check(t, s, id, 3, df236Model{"a": []byte("1"), "c": {}, "big": bytes.Repeat([]byte("xyz"), 100<<10)})
	// A value is cut as an object's bytes are: the chunks of a PUT of the same bytes are those of the record.
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "big", bytes.Repeat([]byte("xyz"), 100<<10), "application/octet-stream", nil)
	mustOK(t, err)
	before, err := s.Verify(true)
	mustOK(t, err)
	res, err = commit(RecordBatch{Ops: []RecordOp{{Op: "put", Key: "big2", Value: bytes.Repeat([]byte("xyz"), 100<<10)}}})
	mustOK(t, err)
	if res.ChunksNew != 0 {
		t.Fatalf("a value of an object's bytes stored %d chunks", res.ChunksNew)
	}
	after, err := s.Verify(true)
	mustOK(t, err)
	if !after.OK() || after.RecordsRootCount != before.RecordsRootCount+1 {
		t.Fatalf("verify: %+v", after.Issues)
	}
}

// Generations live until deleted; forks share them; collection removes what no retained generation names, across a
// reopen; a root or node that is damaged is reported.
func TestDF236RecordsLifecycle(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	root, err := s.RecordsCreate("")
	mustOK(t, err)
	id := root.ID
	r := rand.New(rand.NewPCG(2, 36))
	m := df236Model{}
	for step := range 6 {
		var b RecordBatch
		for i := range 60 {
			k := fmt.Sprintf("row/%03d", (step*37+i*11)%300)
			if slices.ContainsFunc(b.Ops, func(o RecordOp) bool { return o.Key == k }) {
				continue
			}
			v := df236Value(r, step*100+i)
			m[k] = v
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: v})
		}
		_, err := s.RecordsCommit(id, &b)
		mustOK(t, err)
	}
	head, err := s.RecordsRootAt(id, 0)
	mustOK(t, err)
	var m4 df236Model
	fork, err := s.RecordsFork(id, 4, "branch")
	mustOK(t, err)
	if fork.OriginID != id || fork.OriginGen != 4 || fork.Gen != 1 {
		t.Fatalf("fork: %+v", fork)
	}
	g4, err := s.RecordsRootAt(id, 4)
	mustOK(t, err)
	if fork.Contents() != g4.Contents() {
		t.Fatal("a fork has other contents")
	}
	m4 = df236Snapshot(t, s, id, 4)
	rd, err := s.RecordsOpen(id, 2)
	mustOK(t, err)
	if err := s.RecordsDeleteGeneration(id, 2); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("a read generation was deleted: %v", err)
	}
	if err := s.RecordsDeleteGeneration(id, head.Gen); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("the head was deleted: %v", err)
	}
	n, err := s.RecordsRetain(id, 1)
	mustOK(t, err)
	rd.Close()
	if gens, _ := s.RecordsGenerations(id); uint64(n) != head.Gen-2 || !slices.Equal(gens, []uint64{2, head.Gen}) {
		t.Fatalf("retain deleted %d, left %v", n, gens)
	}
	// Offline collection, with the store closed, then a dry run and verify: nothing named is gone, nothing else is left.
	gc := func(roots int) int {
		t.Helper()
		mustOK(t, s.Close())
		_, err := gcCollect(dir, true)
		mustOK(t, err)
		g, err := gcCollect(dir, false)
		mustOK(t, err)
		if !g.LiveSetOK || g.ChunksUnreachable != 0 || g.RecordsRootCount != roots {
			t.Fatalf("after collection: %d unreachable, %d roots (want %d), %+v", g.ChunksUnreachable, g.RecordsRootCount, roots, g.Issues)
		}
		s, err = OpenStore(dir)
		mustOK(t, err)
		v, err := s.Verify(true)
		mustOK(t, err)
		if !v.OK() || v.UnreachableChunks != 0 {
			t.Fatalf("verify after collection: %+v", v.Issues)
		}
		rr, err := s.computeReachability(false)
		mustOK(t, err)
		live, _ := df49Sets(rr)
		return len(live)
	}
	all := gc(3)
	df236Check(t, s, id, 0, m)
	df236Check(t, s, fork.ID, 0, m4)
	mustOK(t, s.RecordsDelete(fork.ID))
	mustOK(t, s.RecordsDeleteGeneration(id, 2))
	if one := gc(1); one >= all {
		t.Fatalf("%d chunks live of %d after two roots went", one, all)
	}
	df236Check(t, s, id, 0, m)
	if ids, _ := s.Records(); !slices.Equal(ids, []string{id}) {
		t.Fatalf("collections %v", ids)
	}
	mustOK(t, s.RecordsDelete(id))
	if none := gc(0); none != 0 {
		t.Fatalf("after every collection is gone: %d chunks live", none)
	}
	defer s.Close()
	// Damage: a root that is not canonical, and a node that is gone.
	root, err = s.RecordsCreate("")
	mustOK(t, err)
	_, err = s.RecordsCommit(root.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "k", Value: []byte("v")}}})
	mustOK(t, err)
	p := s.rootPath(recordKind, root.ID, 2)
	b, _ := os.ReadFile(p)
	b[len(b)-10] ^= 1
	mustOK(t, os.WriteFile(p, b, 0o644))
	if v, err := s.Verify(true); err != nil || v.OK() {
		t.Fatalf("a damaged root is not reported: %v", err)
	}
	if _, err := s.RecordsRootAt(root.ID, 2); !errors.Is(err, errRecordsRoot) {
		t.Fatalf("damaged root: %v", err)
	}
}

// An export holds a collection's history; an import into another store gives the same generations, the same contents
// and the same records; an incremental export carries what the base does not name; a damaged file is refused whole.
func TestDF236RecordsExport(t *testing.T) {
	s := newTestStore(t)
	root, err := s.RecordsCreate("source")
	mustOK(t, err)
	id := root.ID
	r := rand.New(rand.NewPCG(3, 236))
	models := map[uint64]df236Model{1: {}}
	m := df236Model{}
	var later int64 // value bytes the last three batches put
	for step := range 5 {
		var b RecordBatch
		for i := range []int{500, 5, 8, 3, 40}[step] {
			k := df236Key(r, 600)
			if slices.ContainsFunc(b.Ops, func(o RecordOp) bool { return o.Key == k }) {
				continue
			}
			v := df236Value(r, step*1000+i)
			m[k] = v
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: v})
			if step >= 2 {
				later += int64(len(v))
			}
		}
		res, err := s.RecordsCommit(id, &b)
		mustOK(t, err)
		models[res.Root.Gen] = m.clone()
	}
	var full, inc bytes.Buffer
	fst, err := s.RecordsExport(&full, id, 0, 3)
	mustOK(t, err)
	ist, err := s.RecordsExport(&inc, id, 3, 0)
	mustOK(t, err)
	if !slices.Equal(fst.Head.Generations, []uint64{1, 2, 3}) || !slices.Equal(ist.Head.Generations, []uint64{4, 5, 6}) {
		t.Fatalf("generations %v %v", fst.Head.Generations, ist.Head.Generations)
	}
	if ist.ChunkBytes > later || ist.NodeBytes > int64(5+8+40)*int64(recNodeMax) {
		t.Errorf("incremental export: %d chunk bytes for %d bytes of values put, %d node bytes of %d", ist.ChunkBytes, later, ist.NodeBytes, fst.NodeBytes)
	}
	d := newTestStore(t)
	if _, err := d.RecordsImport(bytes.NewReader(inc.Bytes()), false); !errors.Is(err, errNoSuchRecords) {
		t.Fatalf("an increment without its base: %v", err)
	}
	for i := range 40 { // damage anywhere is found before anything gets a name
		b := bytes.Clone(full.Bytes())
		b[len(recExportMagic)+r.IntN(len(b)-len(recExportMagic))] ^= byte(1 + i%255)
		if _, err := d.RecordsImport(bytes.NewReader(b), false); err == nil {
			t.Fatalf("damaged file %d imported", i)
		}
	}
	if ids, _ := d.Records(); len(ids) != 0 {
		t.Fatalf("a refused import left %v", ids)
	}
	got, err := d.RecordsImport(bytes.NewReader(full.Bytes()), false)
	mustOK(t, err)
	if got.ID != id || !slices.Equal(got.Generations, []uint64{1, 2, 3}) {
		t.Fatalf("import: %+v", got)
	}
	again, err := d.RecordsImport(bytes.NewReader(full.Bytes()), false)
	mustOK(t, err)
	if again.Present != 3 || len(again.Generations) != 0 || again.NodesNew != 0 {
		t.Fatalf("second import: %+v", again)
	}
	_, err = d.RecordsImport(bytes.NewReader(inc.Bytes()), false)
	mustOK(t, err)
	for g, m := range models {
		df236Check(t, d, id, g, m)
		a, _ := s.RecordsRootAt(id, g)
		b, _ := d.RecordsRootAt(id, g)
		if a.Commitment() != b.Commitment() {
			t.Fatalf("generation %d: another commitment", g)
		}
	}
	// As a new collection; the source's head moved on, so the same increment no longer continues it.
	nw, err := d.RecordsImport(bytes.NewReader(full.Bytes()), true)
	mustOK(t, err)
	if nw.ID == id || nw.Head.OriginID != id || nw.Head.OriginGen != 3 || nw.Head.Gen != 3 {
		t.Fatalf("as new: %+v", nw.Head)
	}
	df236Check(t, d, nw.ID, 3, models[3])
	_, err = d.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "local", Value: []byte("x")}}})
	mustOK(t, err)
	var inc2 bytes.Buffer
	_, err = s.RecordsExport(&inc2, id, 6, 0)
	if !errors.Is(err, errRecords) {
		t.Fatalf("an export after the head: %v", err)
	}
	_, err = s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "remote", Value: []byte("y")}}})
	mustOK(t, err)
	_, err = s.RecordsExport(&inc2, id, 6, 0)
	mustOK(t, err)
	if _, err := d.RecordsImport(bytes.NewReader(inc2.Bytes()), false); !errors.Is(err, errRecordsConflict) {
		t.Fatalf("an increment onto a head that went its own way: %v", err)
	}
	v, err := d.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify: %+v", v.Issues)
	}
}

// The server's API: create, batch, get, scan, conditions and conflicts, export and import.
func TestDF236RecordsServer(t *testing.T) {
	s := newTestStore(t)
	serve := func(s *Store) syncClientConfig {
		srv, _ := newTestServerAndSignerFor(t, s)
		h := httptest.NewServer(srv)
		t.Cleanup(h.Close)
		return syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	}
	cfg := serve(s)
	do := func(cfg syncClientConfig, method, op string, q string, body []byte, want int) []byte {
		t.Helper()
		resp, data, err := cfg.signAndDo(t.Context(), method, zeros3RecordsPrefix+op+"?"+q, body, nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, op, resp.StatusCode, data)
		}
		return data
	}
	call := func(method, op string, q string, body []byte, want int) []byte {
		t.Helper()
		return do(cfg, method, op, q, body, want)
	}
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call("POST", "create", "note=api", nil, 200), &root))
	id := root.ID
	batch := `{"expect":1,"ops":[{"op":"put","key":"a","value":"1"},{"op":"put","key_base64":"AP8=","value_base64":"AAEC"},{"op":"put","key":"c","value":""}]}`
	var res RecordBatchResult
	mustOK(t, json.Unmarshal(call("POST", "batch", "id="+id, []byte(batch), 200), &res))
	call("POST", "batch", "id="+id, []byte(batch), 409)
	call("POST", "batch", "id="+id, []byte(`{"ops":[{"op":"put","key":"a","value":"2","if":"absent"}]}`), 412)
	call("POST", "batch", "id="+id, []byte(`{"ops":[{"op":"put","key":"a"}],"bad":1}`), 400)
	var got RecordsScanReply
	mustOK(t, json.Unmarshal(call("GET", "get", "id="+id+"&key=%00%FF", nil, 200), &got))
	if len(got.Records) != 1 || !bytes.Equal(got.Records[0].Value, []byte{0, 1, 2}) || got.Generation != 2 {
		t.Fatalf("get: %+v", got)
	}
	call("GET", "get", "id="+id+"&key=zz", nil, 404)
	var sc struct {
		Records []map[string]any      `json:"records"`
		Next    *struct{ Key string } `json:"next"`
	}
	mustOK(t, json.Unmarshal(call("GET", "scan", "id="+id+"&limit=2&values=1", nil, 200), &sc))
	if len(sc.Records) != 2 || sc.Records[0]["key_base64"] != "AP8=" || sc.Records[1]["key"] != "a" || sc.Next == nil || sc.Next.Key != "a" {
		t.Fatalf("scan: %s", call("GET", "scan", "id="+id+"&limit=2&values=1", nil, 200))
	}
	exp := call("GET", "export", "id="+id, nil, 200)
	d := newTestStore(t)
	do(serve(d), "POST", "import", "", exp, 200)
	a, _ := s.RecordsRootAt(id, 0)
	b, err := d.RecordsRootAt(id, 0)
	mustOK(t, err)
	if a.Commitment() != b.Commitment() {
		t.Fatal("imported head differs")
	}
	var diff RecordsDiffResult
	mustOK(t, json.Unmarshal(call("GET", "diff", "id="+id+"&gen=1&to=2", nil, 200), &diff))
	if len(diff.Changes) != 3 {
		t.Fatalf("diff: %+v", diff)
	}
	call("DELETE", "delete", "id="+id, nil, 200)
	call("GET", "show", "id="+id, nil, 404)
}

// Batches, forks, retention and readers go on while online maintenance collects and repacks: every head reads back as its
// writer's model, the live graph's usages match the full walk, and verify is clean after the last pass.
func TestDF236RecordsOnline(t *testing.T) {
	df49Verify(t)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	const writers, steps = 3, 25
	ids := make([]string, writers)
	models := make([]df236Model, writers)
	for i := range ids {
		r, err := s.RecordsCreate("")
		mustOK(t, err)
		ids[i], models[i] = r.ID, df236Model{}
	}
	fail := make(chan error, 2*writers+2)
	stop := make(chan struct{})
	var bg, ws sync.WaitGroup
	for w := range writers {
		ws.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 9))
			for step := range steps {
				var b RecordBatch
				seen := map[string]bool{}
				for range 1 + r.IntN(30) {
					k := df236Key(r, 400)
					if seen[k] {
						continue
					}
					seen[k] = true
					if _, had := models[w][k]; had && r.IntN(3) == 0 {
						b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
					} else {
						b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: df236Value(r, w*1000+step)})
					}
				}
				if _, err := s.RecordsCommit(ids[w], &b); err != nil {
					fail <- err
					return
				}
				for _, o := range b.Ops {
					if o.Op == "put" {
						models[w][o.Key] = o.Value
					} else {
						delete(models[w], o.Key)
					}
				}
				if step%5 == 4 {
					f, err := s.RecordsFork(ids[w], 0, "")
					if err == nil {
						err = s.RecordsDelete(f.ID)
					}
					if _, rerr := s.RecordsRetain(ids[w], 2); err != nil || rerr != nil {
						fail <- errors.Join(err, rerr)
						return
					}
				}
			}
		})
	}
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if rep, err := s.maintainOnline(t.Context(), b4Opts()); err != nil && !errors.Is(err, errMaintWait) {
				fail <- fmt.Errorf("%w %+v", err, rep.Issues)
				return
			}
			s.purgeReadCaches()
		}
	})
	bg.Go(func() {
		r := rand.New(rand.NewPCG(7, 7))
		for {
			select {
			case <-stop:
				return
			default:
			}
			rd, err := s.RecordsOpen(ids[r.IntN(writers)], 0)
			if err != nil {
				fail <- err
				return
			}
			_, err = rd.Scan(RecordsScan{Values: true, Limit: 50}, func(Record) error { return nil })
			rd.Close()
			if err != nil {
				fail <- err
				return
			}
		}
	})
	ws.Wait()
	close(stop)
	bg.Wait()
	close(fail)
	for err := range fail {
		t.Fatal(err)
	}
	// A writer's last retain passes over a generation that the reader held at that moment (DF243: 4 of 20 runs on the pin
	// kept a third one); with the reader gone, one more keeps exactly two of each.
	for i := range ids {
		must2(s.RecordsRetain(ids[i], 2))
	}
	for range 2 {
		_, err := s.maintainOnline(t.Context(), b4Opts())
		mustOK(t, err)
	}
	s.purgeReadCaches()
	for i := range ids {
		df236Check(t, s, ids[i], 0, models[i])
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() || v.UnreachableChunks != 0 || v.RecordsRootCount != 2*writers {
		t.Fatalf("verify: %d roots, %d unreachable, %+v", v.RecordsRootCount, v.UnreachableChunks, v.Issues)
	}
}

// A batch cut off before its root has its name leaves the head before it, after a reopen, and what it stored is collected.
func TestDF236RecordsCrash(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	root, err := s.RecordsCreate("")
	mustOK(t, err)
	id := root.ID
	m := df236Model{}
	r := rand.New(rand.NewPCG(5, 5))
	b := RecordBatch{}
	for i := range 200 {
		k, v := fmt.Sprintf("k%04d", i), df236Value(r, i)
		m[k] = v
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: v})
	}
	_, err = s.RecordsCommit(id, &b)
	mustOK(t, err)
	cut := errors.New("cut off")
	func() {
		defer func() {
			if x := recover(); x != cut {
				t.Fatalf("recovered %v", x)
			}
		}()
		withTestHook(t, func(p string) {
			if p == hookVolumeRootStaged {
				panic(cut)
			}
		})
		s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "lost", Value: bytes.Repeat([]byte("L"), 300<<10)}, {Op: "delete", Key: "k0001"}}})
	}()
	testHook = nil
	s.Close()
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	if gens, _ := s.RecordsGenerations(id); !slices.Equal(gens, []uint64{1, 2}) {
		t.Fatalf("generations after the cut: %v", gens)
	}
	df236Check(t, s, id, 0, m)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() || v.UnreachableChunks != 0 {
		t.Fatalf("verify: %d unreachable, %+v", v.UnreachableChunks, v.Issues)
	}
	res, err := s.RecordsCommit(id, &RecordBatch{Expect: 2, Ops: []RecordOp{{Op: "put", Key: "after", Value: []byte("x")}}})
	mustOK(t, err)
	if res.Root.Gen != 3 {
		t.Fatalf("the next batch: %+v", res.Root)
	}
}

// The metadata kept beside a store (DF201) covers the roots of collections: a root damaged or gone comes back byte for byte.
func TestDF236RecordsMend(t *testing.T) {
	root := filepath.Join(t.TempDir(), "S")
	s, err := OpenStore(root)
	mustOK(t, err)
	c, err := s.RecordsCreate("")
	mustOK(t, err)
	m := df236Model{}
	r := rand.New(rand.NewPCG(1, 201))
	for step := range 3 {
		var b RecordBatch
		for i := range 40 {
			k, v := fmt.Sprintf("s%d/%02d", step, i), df236Value(r, step*40+i)
			m[k] = v
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: v})
		}
		_, err := s.RecordsCommit(c.ID, &b)
		mustOK(t, err)
	}
	mustOK(t, s.Close())
	mustOK(t, protectInit(root, protInitOptions{M: 2, SegmentCopies: true}))
	if rep := df156Sync(t, root); rep.Meta == nil || !rep.Meta.Published || len(rep.Bad) > 0 {
		t.Fatalf("no generation beside the store: %+v", rep)
	}
	if why, _ := protMetaClass(recordsDir + "/" + c.ID + "/0000000000000002" + recRootExt); why != "" {
		t.Fatalf("a root of a collection is %q to the metadata's protection", why)
	}
	for _, g := range []uint64{2, 4} {
		p := filepath.Join(root, recordsDir, c.ID, fmt.Sprintf("%016x%s", g, recRootExt))
		want := df141Read(t, p)
		for _, bad := range [][]byte{slices.Concat(want[:40], []byte{^want[40]}, want[41:]), want[:30]} {
			mustOK(t, os.WriteFile(p, bad, 0o644))
			rep, err := mendStore(root, nil, mendOptions{apply: true})
			mustOK(t, err)
			if got := df141Read(t, p); !bytes.Equal(got, want) || len(rep.Unrepaired) > 0 {
				t.Fatalf("generation %d: not the same root again: %+v", g, rep)
			}
		}
	}
	s, err = OpenStore(root)
	mustOK(t, err)
	defer s.Close()
	df236Check(t, s, c.ID, 0, m)
}

// The decoders of roots, records and export files refuse what they cannot take and never panic; what they take is canonical.
func FuzzDF236Decode(f *testing.F) {
	s, err := OpenStore(f.TempDir())
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { s.Close() })
	root, err := s.RecordsCreate("seed")
	if err != nil {
		f.Fatal(err)
	}
	b := RecordBatch{Ops: []RecordOp{{Op: "put", Key: "a", Value: []byte("1")}, {Op: "put", Key: "big", Value: bytes.Repeat([]byte("v"), 70<<10)}}}
	for i := range 300 {
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: fmt.Sprintf("k%03d", i), Value: bytes.Repeat([]byte{byte(i)}, i%40)})
	}
	res, err := s.RecordsCommit(root.ID, &b)
	if err != nil {
		f.Fatal(err)
	}
	var exp bytes.Buffer
	if _, err := s.RecordsExport(&exp, root.ID, 0, 0); err != nil {
		f.Fatal(err)
	}
	node, _ := s.volLoad(res.Root.tree, nil)
	f.Add(res.Root.raw)
	f.Add(node)
	f.Add(exp.Bytes()[:min(exp.Len(), 4096)])
	f.Add(append([]byte{recFormChunked}, bytes.Repeat([]byte{1}, 80)...))
	f.Fuzz(func(t *testing.T, data []byte) {
		if r, err := parseRecordsRoot(data); err == nil && !bytes.Equal(r.raw, data) {
			t.Fatal("a root taken is not its canonical form")
		}
		if v, err := recDecode(data); err == nil && !bytes.Equal(v.encode(), data) {
			t.Fatal("a value taken is not its canonical form")
		}
		if len(data) > 4 {
			if n, err := recMap.parse(data, data[4]); err == nil && !bytes.Equal(n.encode(), data) {
				t.Fatal("a node taken is not its canonical form")
			}
		}
		s.RecordsImport(bytes.NewReader(data), false)
	})
}

// A remote-backed store (DF22, DF167): every generation of a collection, values and map nodes moved to the cold tier and
// offloaded, reads back exactly after a restart with nothing local but stubs and metadata, and the collection goes on.
func TestDF236RecordsRemote(t *testing.T) {
	oldTarget, oldSeal := segTargetBytes, segMinSealBytes
	segTargetBytes, segMinSealBytes = 256<<10, 1 // segments roll and are sealed at close: packs to offload
	t.Cleanup(func() { segTargetBytes, segMinSealBytes = oldTarget, oldSeal })
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	root, err := s.RecordsCreate("remote")
	mustOK(t, err)
	r := rand.New(rand.NewPCG(236, 22))
	models := map[uint64]df236Model{}
	m := df236Model{}
	for g := range 8 {
		b := RecordBatch{}
		seen := map[string]bool{}
		for range 30 + 200*(g%4/3) { // sparse batches, a dense one every fourth
			k := df236Key(r, 400)
			if seen[k] {
				continue
			}
			seen[k] = true
			if _, ok := m[k]; ok && r.IntN(5) == 0 {
				b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
				delete(m, k)
				continue
			}
			v := df236Value(r, g*1000+len(b.Ops))
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: v})
			m[k] = v
		}
		res, err := s.RecordsCommit(root.ID, &b)
		mustOK(t, err)
		models[res.Root.Gen] = m.clone()
	}
	mustOK(t, s.Close())
	_, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	rem := newDF22Remote(t)
	link := &df167Link{upstream: rem.url}
	mustOK(t, RemoteInit(dir, remoteConfig{Endpoint: httptestServer(t, link), Bucket: rem.bucket, Prefix: "df236", Region: "us-east-1"}))
	s = df167Open(t, dir)
	rep, err := s.remoteOffload(df167Opt())
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatalf("nothing offloaded: %+v", rep)
	}
	mustOK(t, s.Close())
	s = df167Open(t, dir) // a restart: nothing local but stubs and metadata
	got0 := link.got.Load()
	for g, m := range models {
		df236Check(t, s, root.ID, g, m)
	}
	if link.got.Load() == got0 {
		t.Fatal("nothing came from the remote")
	}
	after := df236Value(r, 9)
	res, err := s.RecordsCommit(root.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "after", Value: after}}})
	mustOK(t, err)
	m["after"] = after
	df236Check(t, s, root.ID, res.Root.Gen, m)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() || v.RecordsRootCount != len(models)+2 {
		t.Fatalf("verify: %d generations, %+v", v.RecordsRootCount, v.Issues)
	}
	t.Logf("offloaded %d packs (%d bytes); %d bytes read back from the remote for %d generations", rep.Packs, rep.PackBytes, link.got.Load()-got0, len(models))
}

// The command line as OPERATIONS documents it, on an offline store: flags after the arguments, conditions, a file value, a
// batch of JSON lines, reads at old generations, scan and diff lines, export, import as new into a new store, retention.
func TestDF236RecordsCLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir, dir2 := filepath.Join(t.TempDir(), "st"), filepath.Join(t.TempDir(), "st2")
	run := func(want int, args ...string) string {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, append([]string{"records"}, args...)...)
		if code != want {
			t.Fatalf("records %v: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out
	}
	var root struct {
		ID  string `json:"id"`
		Gen uint64 `json:"generation"`
	}
	mustOK(t, json.Unmarshal([]byte(run(0, "create", "-store", dir, "-note", "orders")), &root)) // a new store begins with it
	id := root.ID
	run(0, "put", id, "order/0001", `{"status":"new"}`, "-store", dir, "-if", "absent")
	run(1, "put", id, "order/0001", `{"status":"again"}`, "-if", "absent", "-store", dir) // the condition fails: nothing written
	run(0, "put", "-store", dir, id, "order/0001", `{"status":"paid"}`, "-if", "present")
	big := bytes.Repeat([]byte("0123456789abcdef"), 300)
	f := filepath.Join(t.TempDir(), "v")
	mustOK(t, os.WriteFile(f, big, 0o644))
	run(0, "put", id, "blob", "-file", f, "-store", dir)
	run(0, "put", id, "neg", "-store", dir, "--", "-5") // a value that begins with "-"
	ops := filepath.Join(t.TempDir(), "ops.jsonl")
	mustOK(t, os.WriteFile(ops, []byte(`{"op":"put","key":"order/0002","value":"{}"}
{"op":"check","key":"order/0001","if":"present"}
{"op":"delete","key":"neg"}
`), 0o644))
	run(1, "batch", id, ops, "-expect", "3", "-store", dir) // the head is 5
	run(0, "batch", id, ops, "-expect", "5", "-store", dir)
	if got := run(0, "get", id, "order/0001", "-store", dir); got != `{"status":"paid"}` {
		t.Fatalf("get: %q", got)
	}
	if got := run(0, "get", id, "order/0001", "-gen", "2", "-store", dir); got != `{"status":"new"}` {
		t.Fatalf("get at 2: %q", got)
	}
	if got := run(0, "get", id, "blob", "-store", dir); got != string(big) {
		t.Fatal("get of the file value differs")
	}
	if got := run(0, "get", id, "neg", "-gen", "5", "-store", dir); got != "-5" {
		t.Fatalf("get neg: %q", got)
	}
	run(1, "get", id, "neg", "-store", dir) // deleted at the head
	lines := func(s string) (n int) {
		for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
			var m map[string]any
			mustOK(t, json.Unmarshal([]byte(l), &m))
			n++
		}
		return n
	}
	if n := lines(run(0, "scan", id, "-prefix", "order/", "-values", "-store", dir)); n != 2 {
		t.Fatalf("scan: %d lines", n)
	}
	if n := lines(run(0, "scan", id, "-from", "a", "-to", "order/0002", "-store", dir)); n != 2 { // blob, order/0001
		t.Fatalf("scan of a range: %d lines", n)
	}
	if n := lines(run(0, "diff", id, "-gen", "2", "-to", "6", "-store", dir)); n != 3 { // order/0001 changed, blob and order/0002 new
		t.Fatalf("diff: %d lines", n)
	}
	exp := filepath.Join(t.TempDir(), "all.zrx")
	run(0, "export", id, "-out", exp, "-store", dir)
	run(0, "import", exp, "-as-new", "-store", dir2) // a new store begins with it too
	var list []struct {
		Gens int `json:"generations"`
	}
	mustOK(t, json.Unmarshal([]byte(run(0, "list", "-store", dir2)), &list))
	if len(list) != 1 || list[0].Gens != 6 {
		t.Fatalf("imported: %+v", list)
	}
	run(0, "fork", id, "-gen", "4", "-store", dir)
	run(0, "retain", id, "-keep", "2", "-store", dir)
	run(1, "get", id, "order/0001", "-gen", "2", "-store", dir) // no longer retained
	run(0, "drop", id, "-gen", "5", "-store", dir)
	run(2, "diff", id, "-to", "x", "-store", dir) // -to of a diff is a generation
}
