package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type event5173 struct{ Filename string }
type value5173 struct {
	name string
	vec  []byte
}

func features5173(b []byte) []byte {
	var a [64]uint32
	for _, v := range b {
		a[int(v)&63]++
	}
	z := make([]byte, 0, 256)
	for _, n := range a {
		z = binary.LittleEndian.AppendUint32(z, math.Float32bits(float32(n)))
	}
	return z
}
func TestMultiStageVectorExplicitBase5173(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5173"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var all []value5173
	for len(all) < 768 && sc.Scan() {
		var v event5173
		must(json.Unmarshal(sc.Bytes(), &v))
		all = append(all, value5173{v.Filename, features5173(sc.Bytes())})
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(all) != 768 {
		t.Fatal(len(all))
	}
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1},
		{ID: 2, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1},
		{ID: 3, Name: "vector", Type: TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: 64}, Since: 1},
	}}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	commit := func(id string, r *RecordsRoot, vals []value5173) *RecordsRoot {
		ops := make([]TypedOp, 0, len(vals))
		for i, v := range vals {
			ops = append(ops, TypedOp{Op: "put", Key: key(i), Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(v.name)}, {ID: 3, TypedValue: TypedBytes(v.vec)}}})
		}
		x, e := s.TypedCommit(id, &TypedBatch{Expect: r.Gen, Ops: ops})
		must(e)
		return x.Root
	}
	base, e := s.TypedCreate(schema, "multi-stage reference base")
	must(e)
	base = commit(base.ID, base, all[:256])
	fork := func(r *RecordsRoot, n string) *RecordsRoot { x, e := s.RecordsFork(r.ID, r.Gen, n); must(e); return x }
	at := func(r *RecordsRoot) RecordsAt {
		return RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: hex.EncodeToString(r.commit[:])}
	}
	head := func(id string) *RecordsRoot { r, e := s.RecordsRootAt(id, 0); must(e); return r }
	exact := func(r *RecordsRoot, vals []value5173) {
		rd, e := s.TypedOpen(r.ID, r.Gen)
		must(e)
		defer rd.Close()
		if r.Rows != int64(len(vals)) {
			t.Fatalf("rows %s/%d %d want %d", r.ID, r.Gen, r.Rows, len(vals))
		}
		for i, v := range vals {
			row, ok, e := rd.Get(key(i), []string{"filename", "vector"}, false)
			must(e)
			if !ok || len(row.Values) != 2 || row.Values[0].State != TypedPresent || row.Values[1].State != TypedPresent || !bytes.Equal(row.Values[0].B, []byte(v.name)) || !bytes.Equal(row.Values[1].B, v.vec) {
				t.Fatalf("row %d at %s/%d exact mismatch", i, r.ID, r.Gen)
			}
		}
		_, ok, e := rd.Get(key(len(vals)), nil, false)
		must(e)
		if ok {
			t.Fatal("unexpected row")
		}
	}
	makePart := func(indices []int, vals []value5173, off int64) *VectorPart {
		p := &VectorPart{At: off}
		for i, k := range indices {
			v := vals[i]
			j, e := json.Marshal(map[string]any{"id": k, "filename": v.name})
			must(e)
			p.Rows = append(p.Rows, j)
			p.Vectors = append(p.Vectors, v.vec)
		}
		return p
	}
	load := func(r *RecordsRoot, indices []int, vals []value5173, label string) *RecordsRoot {
		p := makePart(indices, vals, 0)
		h := sha256.New()
		for i, b := range p.Rows {
			h.Write(b)
			h.Write(p.Vectors[i])
		}
		l, e := s.VectorLoadBegin(VectorLoad{To: r.ID, Base: r.Gen, Commitment: hex.EncodeToString(r.commit[:]), Op: "put", Field: "vector", Source: label + hex.EncodeToString(h.Sum(nil))})
		must(e)
		p1 := makePart(indices[:len(indices)/2], vals[:len(indices)/2], 0)
		p2 := makePart(indices[len(indices)/2:], vals[len(indices)/2:], int64(len(indices)/2))
		l, e = s.VectorLoadPart(l.Stage, p1)
		must(e)
		l, e = s.VectorLoadPart(l.Stage, p2)
		must(e)
		again, e := s.VectorLoadPart(l.Stage, p2)
		must(e)
		if again.Generation != l.Generation || again.Rows != int64(len(indices)) {
			t.Fatal("ordinary identical part retry", again, l)
		}
		q := head(l.Stage)
		if q.Gen != l.Generation {
			t.Fatal("stage generation")
		}
		note, ok := vlOf(q)
		if !ok || note.To != r.ID || note.Base != r.Gen || note.Commitment != hex.EncodeToString(r.commit[:]) || note.Rows != int64(len(indices)) || note.Replace || note.Op != "put" {
			t.Fatal("durable stage base receipt", note)
		}
		return q
	}
	var stages []*RecordsRoot
	begin := time.Now()
	for j := 0; j < 4; j++ {
		var ids []int
		var v []value5173
		for i := j; i < 512; i += 4 {
			ids = append(ids, i)
			v = append(v, all[256+i])
		}
		stages = append(stages, load(base, ids, v, fmt.Sprintf("p%d-", j)))
		if h := head(base.ID); h.Gen != base.Gen || h.commit != base.commit {
			t.Fatal("partial target publication")
		}
	}
	loadTime := time.Since(begin)
	scratch := fork(base, "coordinator scratch")
	scratchStart := scratch.Gen
	if scratch.OriginID != base.ID || scratch.OriginGen != base.Gen || scratch.Origin != base.commit {
		t.Fatal("scratch origin")
	}
	baseAt := at(base)
	mergeStage := func(dest, st *RecordsRoot) (*RecordsMerged, error) {
		l, ok := vlOf(st)
		if !ok || l.To != base.ID || l.Base != base.Gen || l.Commitment != hex.EncodeToString(base.commit[:]) || l.Replace || l.Op != "put" || l.Rows <= 0 {
			return nil, fmt.Errorf("stage not of verified common source")
		}
		return s.RecordsMerge(dest.ID, &RecordsMergeRequest{From: at(st), Expect: dest.Gen, Base: &baseAt})
	}

	begin = time.Now()
	for _, st := range stages {
		q, e := mergeStage(scratch, st)
		must(e)
		if q.Status == "conflict" || q.Root == nil {
			t.Fatalf("disjoint stage merge %+v", q)
		}
		scratch = q.Root
		if h := head(base.ID); h.commit != base.commit {
			t.Fatal("scratch affected target")
		}
	}
	mergeTime := time.Since(begin)
	exact(scratch, all[256:768])
	// One independent ordinary full-batch oracle. Its physical vector map may differ; compare exact values regardless.
	oracle := fork(base, "direct oracle")
	oracle = commit(oracle.ID, oracle, all[256:768])
	exact(oracle, all[256:768])
	// Sequential normal stage commits on a separate target, initialized at the same content.
	seq := fork(base, "sequential target")
	seqStart := seq.Gen
	begin = time.Now()
	for j := 0; j < 4; j++ {
		var ids []int
		var v []value5173
		for i := j; i < 512; i += 4 {
			ids = append(ids, i)
			v = append(v, all[256+i])
		}
		stage := load(seq, ids, v, fmt.Sprintf("s%d-", j))
		q, e := s.VectorLoadCommit(ctx, stage.ID, int64(len(ids)), "sequential reference", nil)
		must(e)
		if q.Root == nil {
			t.Fatal("sequential missing root")
		}
		seq = q.Root
	}
	seqTime := time.Since(begin)
	exact(seq, all[256:768])
	if seq.Gen != seqStart+4 {
		t.Fatal("sequential generations", seqStart, seq.Gen)
	}
	tx := func(expect *RecordsRoot, from *RecordsRoot) (TransactionResult, error) {
		return s.Transact(ctx, TransactionRequest{Version: transactionVersionAPI, Roots: []TransactionRoot{{Records: expect.ID, Expect: expect.Gen, Commitment: hex.EncodeToString(expect.commit[:]), From: &TransactionFrom{ID: from.ID, Generation: from.Gen, Commitment: hex.EncodeToString(from.commit[:])}, line: true}}})
	}
	// Native merge conflict on a separate scratch, no target publication.
	bad := load(base, []int{4, 5}, []value5173{all[1], all[2]}, "overlap-")
	other := fork(base, "overlap witness")
	q, e := mergeStage(other, stages[0])
	must(e)
	other = q.Root
	before := other.commit
	q, e = mergeStage(other, bad)
	must(e)
	if q.Status != "conflict" || q.ConflictCount == 0 || head(other.ID).commit != before || head(base.ID).commit != base.commit {
		t.Fatal("conflict publication", q)
	}
	// A valid load of an unrelated target is not authorized by this coordinator's base receipt.
	foreign := load(oracle, []int{4, 5}, []value5173{all[3], all[4]}, "foreign-")
	if _, e = mergeStage(other, foreign); e == nil || head(other.ID).commit != before || head(base.ID).commit != base.commit {
		t.Fatal("foreign stage accepted")
	}
	// Stale destination commitment is rejected before any new root.
	wrong := *base
	wrong.commit[0] ^= 1
	if _, e = tx(&wrong, scratch); e == nil || head(base.ID).commit != base.commit {
		t.Fatal("wrong commitment published", e)
	}
	begin = time.Now()
	res, e := tx(base, scratch)
	must(e)
	publishTime := time.Since(begin)
	final := head(base.ID)
	if len(res.Roots) != 1 || final.Gen != base.Gen+1 || res.Roots[0].Generation != final.Gen {
		t.Fatal("one target generation", res, final.Gen)
	}
	if _, e = tx(base, scratch); e == nil || head(base.ID).commit != final.commit {
		t.Fatal("stale generation accepted", e)
	}
	exact(final, all[256:768])
	exact(base, all[:256])
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	exact(head(base.ID), all[256:768])
	exact(base, all[:256])
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Logf("four independent 128-row stages, base=%d target=%d scratch generations=%d sequential generations=%d load=%s scratch_merge=%s target_publish=%s sequential_load+publish=%s exact trees scratch/oracle=%v scratch/sequential=%v target/scratch=%v; conflicts and stale conditions atomic, historical/reopen/deep exact", base.Gen, final.Gen, scratch.Gen-scratchStart, seq.Gen-seqStart, loadTime, mergeTime, publishTime, seqTime, scratch.tree == oracle.tree, scratch.tree == seq.tree, final.tree == scratch.tree)
}
