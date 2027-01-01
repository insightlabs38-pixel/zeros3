package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestHistoricalIndexAttachment5333(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_SIFT5315")
	base, dim := readFvec5315(t, filepath.Join(root, "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(root, "siftsmall_query.fvecs"))
	if len(base) != 10000 || len(qs) != 100 || dim != 128 || qd != 128 {
		t.Fatal("actual source geometry")
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			_ = s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)"}],"key":["id"]}`, dim)), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "historical-index-reference")
	if e != nil {
		t.Fatal(e)
	}
	rd, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	field, ok := rd.Schema().Field("v")
	if !ok {
		t.Fatal("field")
	}
	rd.Close()
	var ops []TypedOp
	for i, b := range base[:2048] {
		v, e := VectorValue(field.Type, floats5315(b, dim))
		if e != nil || !bytes.Equal(v.B, b) {
			t.Fatal("vector", i, e)
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{ID: field.ID, TypedValue: v}}})
	}
	first, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	old := first.Root
	one, e := s.VectorSnapshotKeep(old.ID, &VectorKeep{Generation: old.Gen, Name: "historical-sift"})
	if e != nil || len(one.Indexes) != 0 {
		t.Fatal("initial indexless snapshot", e)
	}
	series, _, ok := strings.Cut(one.Snapshot, "@")
	if !ok {
		t.Fatal("snapshot series")
	}
	// Mutate current source using actual different vectors; old remains captured.
	ops = nil
	for i, b := range base[2048:2176] {
		v, e := VectorValue(field.Type, floats5315(b, dim))
		if e != nil {
			t.Fatal(e)
		}
		ops = append(ops, TypedOp{Op: "update", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{ID: field.ID, TypedValue: v}}})
	}
	next, e := s.TypedCommit(old.ID, &TypedBatch{Expect: old.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	head := next.Root
	ix, e := s.VectorIndexCreate(ctx, old.ID, &VectorIndexBuild{Field: "v", Metric: VectorL2, Gen: old.Gen, Kind: "cells", Cell: 64, Copies: 1, Without: true})
	if e != nil || !ix.Ready || ix.Head || ix.Source != old.Gen {
		t.Fatal("old rebuilt index", e, ix)
	}
	two, e := s.VectorSnapshotKeep(old.ID, &VectorKeep{Series: series, Generation: old.Gen, Indexes: []string{ix.ID}})
	if e != nil || two.Source != one.Source || two.Snapshot != series+"@2" || len(two.Indexes) != 1 || two.Indexes[0].ID != ix.ID {
		t.Fatal("attach same old source", e, two)
	}
	after, e := s.RecordsRootAt(old.ID, 0)
	if e != nil || after.Commitment() != head.Commitment() {
		t.Fatal("source rewritten", e)
	}
	if _, e = s.VectorSnapshotKeep(old.ID, &VectorKeep{Series: series, Generation: head.Gen, Indexes: []string{ix.ID}}); e == nil {
		t.Fatal("attached stale old index to current snapshot")
	}
	// Independently built index from disjoint actual vectors is not attachable to the old source.
	var otherSchema TypedSchema
	if e = json.Unmarshal([]byte(fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)"}],"key":["id"]}`, dim)), &otherSchema); e != nil {
		t.Fatal(e)
	}
	other, e := s.TypedCreate(&otherSchema, "foreign-layout-reference")
	if e != nil {
		t.Fatal(e)
	}
	oth, e := s.TypedOpen(other.ID, other.Gen)
	if e != nil {
		t.Fatal(e)
	}
	of, _ := oth.Schema().Field("v")
	oth.Close()
	ops = nil
	for i, b := range base[2176:2240] {
		v, e := VectorValue(of.Type, floats5315(b, dim))
		if e != nil {
			t.Fatal(e)
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{ID: of.ID, TypedValue: v}}})
	}
	ores, e := s.TypedCommit(other.ID, &TypedBatch{Expect: other.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	foreign, e := s.VectorIndexCreate(ctx, other.ID, &VectorIndexBuild{Field: "v", Metric: VectorL2, Gen: ores.Root.Gen, Kind: "cells", Cell: 16, Copies: 1, Without: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.VectorSnapshotKeep(old.ID, &VectorKeep{Series: series, Generation: old.Gen, Indexes: []string{foreign.ID}}); e == nil {
		t.Fatal("foreign index attachment accepted")
	}
	cap, e := s.CaptureAt(series, 0, false)
	if e != nil || cap.Generation != 2 {
		t.Fatal("failed attach advanced series", e)
	}
	var raw []json.RawMessage
	for _, q := range qs[:8] {
		j, e := json.Marshal(floats5315(q, dim))
		if e != nil {
			t.Fatal(e)
		}
		raw = append(raw, j)
	}
	verify := func(store *Store) {
		t.Helper()
		first, e := store.VectorSnapshotAt(one.Snapshot)
		if e != nil || len(first.Indexes) != 0 || first.Source != one.Source {
			t.Fatal("old snapshot changed", e)
		}
		second, e := store.VectorSnapshotAt(two.Snapshot)
		if e != nil || !reflect.DeepEqual(second.Indexes, two.Indexes) || second.Source != one.Source || len(second.Missing) != 0 {
			t.Fatal("new derived snapshot", e)
		}
		ask := func(name, way string) (*VectorAnswers, error) {
			oldWay := vtOnly
			vtOnly = way
			defer func() { vtOnly = oldWay }()
			return store.VectorsQuery(ctx, &VectorQuery{Version: 1, Snapshot: name, Field: "v", Metric: VectorL2, Vectors: raw, K: 10, Mode: "complete"})
		}
		original, e := ask(one.Snapshot, "rows")
		if e != nil || original.Root != one.Source || !original.Stats.Complete {
			t.Fatal("original complete", e)
		}
		rebuilt, e := ask(two.Snapshot, "codes")
		if e != nil || rebuilt.Root != one.Source || !rebuilt.Stats.Complete || rebuilt.Stats.IndexAt == nil || *rebuilt.Stats.IndexAt != two.Indexes[0] {
			t.Fatal("historical index query", e)
		}
		if !reflect.DeepEqual(original.Hits, rebuilt.Hits) {
			t.Fatal("derived complete results differ")
		}
	}
	verify(s)
	if _, e = s.RecordsRetain(old.ID, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecordsRetain(ix.ID, 1); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	verify(s)
	t.Logf("old=%s current=%x index=%s series=%s source unchanged; 16 actual complete query pairs before/after retention/reopen", one.Source.Commitment, head.Commitment(), two.Indexes[0].Commitment, series)
}
