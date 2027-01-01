package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type member5356 struct {
	name string
	at   RecordsAt
	only []string
}
type hit5356 struct {
	name, tuple string
	distance    float64
	at          RecordsAt
}

func federate5356(ctx context.Context, s *Store, members []member5356, field string, queries [][]byte, k int) ([][]hit5356, error) {
	if len(members) == 0 || ctx == nil || k < 1 || len(queries) == 0 {
		return nil, fmt.Errorf("arguments")
	}
	seen := map[string]bool{}
	readers := make([]*TypedReader, 0, len(members))
	defer func() {
		for _, r := range readers {
			r.Close()
		}
	}()
	var typ TypedType
	for i, m := range members {
		if m.name == "" || seen[m.name] || m.at.Generation == 0 || m.at.Commitment == "" || !sort.StringsAreSorted(m.only) {
			return nil, fmt.Errorf("member identity/filter")
		}
		seen[m.name] = true
		r, e := s.TypedOpen(m.at.ID, m.at.Generation)
		if e != nil {
			return nil, e
		}
		readers = append(readers, r)
		if fmt.Sprintf("%x", r.rd.root.Commitment()) != m.at.Commitment {
			return nil, fmt.Errorf("member commitment")
		}
		f, ok := r.Schema().Field(field)
		if !ok || !f.Type.vector() {
			return nil, fmt.Errorf("field")
		}
		if i == 0 {
			typ = f.Type
		} else if f.Type != typ {
			return nil, fmt.Errorf("vector type mismatch")
		}
	}
	out := make([][]hit5356, len(queries))
	for i, r := range readers {
		a, _, e := r.Nearest(ctx, &VectorSearch{Field: field, Metric: VectorL2, Queries: queries, K: k, Only: members[i].only})
		if e != nil {
			return nil, e
		}
		for j, one := range a {
			for _, h := range one {
				out[j] = append(out[j], hit5356{members[i].name, h.Tuple, h.Distance, members[i].at})
			}
			sort.Slice(out[j], func(a, b int) bool {
				x, y := out[j][a], out[j][b]
				if x.distance != y.distance {
					return x.distance < y.distance
				}
				if x.name != y.name {
					return x.name < y.name
				}
				return x.tuple < y.tuple
			})
			if len(out[j]) > k {
				out[j] = out[j][:k]
			}
		}
	}
	return out, nil
}
func TestNativeFederatedCapture5379(t *testing.T) {
	ctx := context.Background()
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(src, "siftsmall_query.fvecs"))
	if d != 128 || qd != d {
		t.Fatal("actual SIFT")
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
	var members []member5356
	var roots []*RecordsRoot
	localIDs := map[string]int{}
	globalIDs := map[string]string{}
	localOnly := map[string][]string{}
	var queries [][]byte
	at := func(r *RecordsRoot) RecordsAt {
		return RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	// Two named collections use overlapping local IDs. Full comparison uses ordered composite member+ID.
	var fullSchema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"member","type":"int64"},{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,128)"}],"key":["member","id"]}`), &fullSchema); e != nil {
		t.Fatal(e)
	}
	full, e := s.TypedCreate(&fullSchema, "federated-control")
	if e != nil {
		t.Fatal(e)
	}
	fr, e := s.TypedOpen(full.ID, full.Gen)
	if e != nil {
		t.Fatal(e)
	}
	ff, _ := fr.Schema().Field("v")
	var fullOps []TypedOp
	var fullOnly []string
	for p, name := range []string{"a", "b"} {
		var schema TypedSchema
		if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,128)"}],"key":["id"]}`), &schema); e != nil {
			t.Fatal(e)
		}
		r, e := s.TypedCreate(&schema, "federated-member")
		if e != nil {
			t.Fatal(e)
		}
		tr, e := s.TypedOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		field, _ := tr.Schema().Field("v")
		var ops []TypedOp
		for i := 0; i < 1024; i++ {
			original := p*1024 + i
			if i == 0 {
				original = 0
			}
			val, e := VectorValue(field.Type, floats5315(raw[original], d))
			if e != nil || !bytes.Equal(val.B, raw[original]) {
				t.Fatal("raw value", e)
			}
			lk := []TypedValue{TypedInt(int64(i))}
			lt, e := tr.Schema().Tuple(lk)
			if e != nil {
				t.Fatal(e)
			}
			fk := []TypedValue{TypedInt(int64(p)), TypedInt(int64(i))}
			ft, e := fr.Schema().Tuple(fk)
			if e != nil {
				t.Fatal(e)
			}
			localIDs[name+string(lt)] = original
			globalIDs[string(ft)] = name + string(lt)
			ops = append(ops, TypedOp{Op: "put", Key: lk, Set: []TypedCell{{ID: field.ID, TypedValue: val}}})
			fullOps = append(fullOps, TypedOp{Op: "put", Key: fk, Set: []TypedCell{{ID: ff.ID, TypedValue: val}}})
			if i%7 == 0 {
				localOnly[name] = append(localOnly[name], string(lt))
				fullOnly = append(fullOnly, string(ft))
			}
		}
		tr.Close()
		rr, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
		if e != nil {
			t.Fatal(e)
		}
		roots = append(roots, rr.Root)
		members = append(members, member5356{name, at(rr.Root), nil})
	}
	fr.Close()
	rr, e := s.TypedCommit(full.ID, &TypedBatch{Expect: full.Gen, Ops: fullOps})
	if e != nil {
		t.Fatal(e)
	}
	full = rr.Root
	for _, q := range qs[:8] {
		v, e := VectorValue(ff.Type, floats5315(q, d))
		if e != nil {
			t.Fatal(e)
		}
		queries = append(queries, v.B)
	}
	// Actual repeated source vector at both names with same local ID: tie must keep two named identities.
	queries = append(queries, raw[0])
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "federated-vector-test", Members: []CaptureMember{{Name: "a", Kind: "records", ID: roots[0].ID}, {Name: "b", Kind: "records", ID: roots[1].ID}}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	var otherSchema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,4)"}],"key":["id"]}`), &otherSchema); e != nil {
		t.Fatal(e)
	}
	other, e := s.TypedCreate(&otherSchema, "dimension-control")
	if e != nil {
		t.Fatal(e)
	}
	mixedCap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "federated-dimension-control", Members: []CaptureMember{{Name: "a", Kind: "records", ID: roots[0].ID}, {Name: "other", Kind: "records", ID: other.ID}}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	verify := func(store *Store) {
		t.Helper()
		c, e := store.CaptureAt(cap.Series, cap.Generation, true)
		if e != nil || c.Commitment != cap.Commitment || len(c.Missing) != 0 {
			t.Fatal("capture", e)
		}
		var from []member5356
		for _, m := range c.Members {
			from = append(from, member5356{m.Name, RecordsAt{ID: m.ID, Generation: m.Generation, Commitment: m.Commitment}, nil})
		}
		sort.Slice(from, func(i, j int) bool { return from[i].name < from[j].name })
		if len(from) != 2 || from[0].at != members[0].at || from[1].at != members[1].at {
			t.Fatal("capture source roots")
		}
		ctrl, e := store.TypedOpen(full.ID, full.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer ctrl.Close()
		for _, filter := range []bool{false, true} {
			request := append([]member5356(nil), from...)
			var only []string
			if filter {
				only = append([]string(nil), fullOnly...)
				sort.Strings(only)
				for i := range request {
					request[i].only = append([]string(nil), localOnly[request[i].name]...)
					sort.Strings(request[i].only)
				}
			}
			for _, k := range []int{1, 10, 32} {
				global, _, e := ctrl.Nearest(ctx, &VectorSearch{Field: "v", Metric: VectorL2, Queries: queries, K: k, Only: only})
				if e != nil {
					t.Fatal(e)
				}
				got, e := federate5356(ctx, store, request, "v", queries, k)
				mq := []CaptureVectorMember{{Name: request[1].name, Only: request[1].only}, {Name: request[0].name, Only: request[0].only}}
				native, ne := store.CaptureVectorNearest(ctx, &CaptureVectorRequest{Series: c.Series, Generation: c.Generation, Commitment: c.Commitment, Members: mq, Field: "v", Metric: VectorL2, Queries: queries, K: k})
				if ne != nil || native.Series != c.Series || native.Generation != c.Generation || native.Commitment != c.Commitment || len(native.Hits) != len(got) {
					t.Fatal("native capture query", ne)
				}
				for j, row := range native.Hits {
					if len(row) != len(got[j]) {
						t.Fatal("native count")
					}
					for i, h := range row {
						v := got[j][i]
						if h.Member != v.name || h.At != v.at || h.Tuple != v.tuple || h.Distance != v.distance {
							t.Fatal("native vs reference", j, i, h, v)
						}
					}
				}
				if e != nil {
					t.Fatal(e)
				}
				for j, a := range got {
					if len(a) != len(global[j]) {
						t.Fatal("count")
					}
					for i, h := range a {
						want := global[j][i]
						id := h.name + h.tuple
						if id != globalIDs[want.Tuple] || h.distance != want.Distance {
							t.Fatal("global rank", filter, k, j, i, id, globalIDs[want.Tuple])
						}
						if _, ok := localIDs[id]; !ok || h.at != members[map[string]int{"a": 0, "b": 1}[h.name]].at {
							t.Fatal("provenance")
						}
					}
				}
			}
		}
		base := CaptureVectorRequest{Series: c.Series, Generation: c.Generation, Commitment: c.Commitment, Members: []CaptureVectorMember{{Name: "a"}, {Name: "b"}}, Field: "v", Metric: VectorL2, Queries: queries, K: 10}
		// Real member-scoped predicate, intersected with exact tuples and duplicate control.
		pred := &QueryExpr{Field: "id", Op: "lt", Value: json.RawMessage("5")}
		var wantedOnly []string
		for member := 0; member < 2; member++ {
			for local := 0; local < 5; local++ {
				tup, e := ctrl.Schema().Tuple([]TypedValue{TypedInt(int64(member)), TypedInt(int64(local))})
				if e != nil {
					t.Fatal(e)
				}
				wantedOnly = append(wantedOnly, string(tup))
			}
		}
		sort.Strings(wantedOnly)
		expect, _, e := ctrl.Nearest(ctx, &VectorSearch{Field: "v", Metric: VectorL2, Queries: queries, K: 10, Only: wantedOnly})
		if e != nil {
			t.Fatal(e)
		}
		q := base
		q.Members = []CaptureVectorMember{{Name: "a", Where: pred}, {Name: "b", Where: pred}}
		native, e := store.CaptureVectorNearest(ctx, &q)
		if e != nil {
			t.Fatal("native where", e)
		}
		for j, row := range native.Hits {
			if len(row) != len(expect[j]) {
				t.Fatal("where count")
			}
			for i, h := range row {
				if h.Member+h.Tuple != globalIDs[expect[j][i].Tuple] || h.Distance != expect[j][i].Distance {
					t.Fatal("where rank")
				}
			}
		}
		// Select one key twice, yet return one set member, not a duplicate hit.
		key := localOnly["a"][0]
		q.Members = []CaptureVectorMember{{Name: "a", Where: pred, Only: []string{key, key}}, {Name: "b", Only: []string{}}}
		native, e = store.CaptureVectorNearest(ctx, &q)
		if e != nil {
			t.Fatal(e)
		}
		for _, row := range native.Hits {
			if len(row) != 1 || row[0].Member != "a" || row[0].Tuple != key {
				t.Fatal("intersection/dedup")
			}
		}
		for _, bad := range []CaptureVectorRequest{
			func() CaptureVectorRequest { x := base; x.Commitment = from[0].at.Commitment; return x }(),
			func() CaptureVectorRequest { x := base; x.Generation = 0; return x }(),
			func() CaptureVectorRequest {
				x := base
				x.Members = []CaptureVectorMember{{Name: "a"}, {Name: "a"}}
				return x
			}(),
			func() CaptureVectorRequest { x := base; x.Members = []CaptureVectorMember{{Name: "unknown"}}; return x }(),
			func() CaptureVectorRequest {
				x := base
				x.Members = []CaptureVectorMember{{Name: "a", Only: []string{"z", "a"}}}
				return x
			}(),
			func() CaptureVectorRequest {
				x := base
				x.Series = mixedCap.Series
				x.Generation = mixedCap.Generation
				x.Commitment = mixedCap.Commitment
				x.Members = []CaptureVectorMember{{Name: "a"}, {Name: "other"}}
				return x
			}(),
			func() CaptureVectorRequest { x := base; x.Field = "missing"; return x }(),
		} {
			if got, e := store.CaptureVectorNearest(ctx, &bad); e == nil || got != nil {
				t.Fatal("native refusal", bad)
			}
		}
		can, stop := context.WithCancel(ctx)
		stop()
		if got, e := store.CaptureVectorNearest(can, &base); e == nil || got != nil {
			t.Fatal("native canceled")
		}

		wrong := append([]member5356(nil), from...)
		wrong[0].at.Commitment = from[1].at.Commitment
		if _, e = federate5356(ctx, store, wrong, "v", queries, 10); e == nil {
			t.Fatal("wrong commitment")
		}
		duplicate := append([]member5356(nil), from...)
		duplicate[1].name = duplicate[0].name
		if _, e = federate5356(ctx, store, duplicate, "v", queries, 10); e == nil {
			t.Fatal("duplicate name")
		}
		badOrder := append([]member5356(nil), from...)
		badOrder[0].only = []string{"z", "a"}
		if _, e = federate5356(ctx, store, badOrder, "v", queries, 10); e == nil {
			t.Fatal("unsorted filters")
		}
		dimMismatch := append([]member5356(nil), from...)
		dimMismatch[1].at = at(other)
		if _, e = federate5356(ctx, store, dimMismatch, "v", queries, 10); e == nil {
			t.Fatal("dimension mismatch")
		}
		empty := append([]member5356(nil), from...)
		for i := range empty {
			empty[i].only = []string{}
		}
		got, e := federate5356(ctx, store, empty, "v", queries, 10)
		if e != nil || len(got) != len(queries) {
			t.Fatal("empty filter", e)
		}
		for _, g := range got {
			if len(g) != 0 {
				t.Fatal("empty filter yielded rows")
			}
		}

	}
	verify(s)
	a, e := s.TypedOpen(roots[0].ID, roots[0].Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, _ := a.Schema().Field("v")
	a.Close()
	val, e := VectorValue(f.Type, floats5315(qs[0], d))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.TypedCommit(roots[0].ID, &TypedBatch{Expect: roots[0].Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedInt(0)}, Set: []TypedCell{{ID: f.ID, TypedValue: val}}}}}); e != nil {
		t.Fatal(e)
	}
	for _, r := range roots {
		if _, e = s.RecordsRetain(r.ID, 1); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	verify(s)
	t.Logf("captured exact origin roots %s %s and monolithic control %x: 108 combined exact query cases incl namespace ties, filters, retention/reopen", members[0].at.Commitment, members[1].at.Commitment, full.Commitment())
}
