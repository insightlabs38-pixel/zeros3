package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type plan5331 struct {
	Rows, Dim int
	IDs       []int
	SHA       map[string]string
	Want      map[string][]struct {
		Cells, Top []int
		Distance   []float64
	}
}

func wholeHash5331(a [][]byte) string {
	h := sha256.New()
	for _, b := range a {
		h.Write(b)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

type charges5331 struct {
	Layout, Probes          string
	Window, Queries, Blocks int
	Bytes                   int64
}

func TestCapturedCellDerivative5331(t *testing.T) {
	ctx := context.Background()
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_OUT5331"), "oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var p plan5331
	if e = json.Unmarshal(b, &p); e != nil {
		t.Fatal(e)
	}
	base, dim := readFvec5315(t, filepath.Join(os.Getenv("ZS_SIFT5315"), "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(os.Getenv("ZS_SIFT5315"), "siftsmall_query.fvecs"))
	if len(base) != p.Rows || dim != p.Dim || qd != dim || len(p.IDs) != len(base) || wholeHash5331(base) != p.SHA["base"] || wholeHash5331(qs) != p.SHA["query"] {
		t.Fatal("source identity")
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
	cells := make([]int, len(base))
	for i := range cells {
		cells[i] = i
	}
	sort.SliceStable(cells, func(i, j int) bool { return p.IDs[cells[i]] < p.IDs[cells[j]] })
	var result []charges5331
	roots := map[string]*RecordsRoot{}
	routeSlots := map[string][]string{}
	for _, layout := range []string{"input", "cell"} {
		order := make([]int, len(base))
		for i := range order {
			order[i] = i
		}
		if layout == "cell" {
			copy(order, cells)
		}
		var schema TypedSchema
		if e = json.Unmarshal([]byte(fmt.Sprintf(`{"fields":[{"name":"slot","type":"int64"},{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)"}],"key":["slot"]}`, dim)), &schema); e != nil {
			t.Fatal(e)
		}
		r, e := s.TypedCreate(&schema, "cell physical reference")
		if e != nil {
			t.Fatal(e)
		}
		rd, e := s.TypedOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		vf, ok := rd.Schema().Field("v")
		idField, ok2 := rd.Schema().Field("id")
		if !ok || !ok2 {
			t.Fatal("fields")
		}
		slots := make([]string, len(base))
		lookup := map[string]int{}
		ops := make([]TypedOp, 0, len(base))
		for slot, id := range order {
			k := []TypedValue{TypedInt(int64(slot))}
			tuple, e := rd.Schema().Tuple(k)
			if e != nil {
				t.Fatal(e)
			}
			slots[id] = string(tuple)
			lookup[string(tuple)] = id
			v, e := VectorValue(vf.Type, floats5315(base[id], dim))
			if e != nil || !bytes.Equal(v.B, base[id]) {
				t.Fatal("vector identity", id, e)
			}
			ops = append(ops, TypedOp{Op: "put", Key: k, Set: []TypedCell{{ID: idField.ID, TypedValue: TypedInt(int64(id))}, {ID: vf.ID, TypedValue: v}}})
		}
		rd.Close()
		start := time.Now()
		rr, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
		if e != nil {
			t.Fatal(e)
		}
		r = rr.Root
		roots[layout] = r
		routeSlots[layout] = append([]string(nil), slots...)
		rd, e = s.TypedOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		seen := make(map[int]bool, len(base))
		blocks := 0
		if e = rd.Vectors(ctx, "v", "", func(v *VectorRows) error {
			blocks++
			for i := 0; i < v.Len(); i++ {
				id, ok := lookup[v.Tuple(i)]
				if !ok || seen[id] || !bytes.Equal(v.Bytes(i), base[id]) {
					return fmt.Errorf("block row identity %d", id)
				}
				seen[id] = true
			}
			return nil
		}); e != nil || len(seen) != len(base) {
			t.Fatal("all vector rows", e, len(seen))
		}
		for slot, id := range order {
			x, ok, e := rd.Get([]TypedValue{TypedInt(int64(slot))}, []string{"id"}, false)
			if e != nil || !ok || len(x.Values) != 1 || x.Values[0].Num != TypedInt(int64(id)).Num {
				t.Fatal("source id", slot, id, e)
			}
		}
		var payload int64
		all, e := rd.vecTasks(vf.ID, nil)
		if e != nil || len(all) != blocks {
			t.Fatal("block census", e, len(all), blocks)
		}
		for _, task := range all {
			v, e := recDecode(task.val)
			if e != nil {
				t.Fatal(e)
			}
			payload += v.length()
		}
		t.Logf("%s root %x blocks %d encoded payload %d build+verify %s", layout, r.Commitment(), blocks, payload, time.Since(start))
		for _, probe := range []string{"4", "16"} {
			wanted := p.Want[probe]
			if len(wanted) != len(qs) {
				t.Fatal("query count")
			}
			each := make([]map[[32]byte]int64, len(qs))
			for j, w := range wanted {
				accepted := map[int]bool{}
				for _, cell := range w.Cells {
					accepted[cell] = true
				}
				var tuples []string
				for id, cell := range p.IDs {
					if accepted[cell] {
						tuples = append(tuples, slots[id])
					}
				}
				sort.Strings(tuples)
				if len(tuples) < 10 {
					t.Fatal("small selection")
				}
				tasks, e := rd.vecTasks(vf.ID, tuples)
				if e != nil {
					t.Fatal(e)
				}
				each[j] = map[[32]byte]int64{}
				for _, task := range tasks {
					v, e := recDecode(task.val)
					if e != nil {
						t.Fatal(e)
					}
					each[j][v.sum()] = v.length()
				}
				got, e := rd.Exact(ctx, "v", VectorL2, qs[j], tuples)
				if e != nil || len(got) != len(tuples) {
					t.Fatal("exact selected", e, len(got), len(tuples))
				}
				sort.Slice(got, func(a, b int) bool {
					if got[a].Distance != got[b].Distance {
						return got[a].Distance < got[b].Distance
					}
					return lookup[got[a].Tuple] < lookup[got[b].Tuple]
				})
				for i := 0; i < 10; i++ {
					id, ok := lookup[got[i].Tuple]
					if !ok || id != w.Top[i] || got[i].Distance != w.Distance[i] {
						t.Fatal("oracle top", layout, probe, j, i, id, w.Top[i], got[i].Distance, w.Distance[i])
					}
				}
			}
			for _, width := range []int{1, 4, 16} {
				n := 0
				var size int64
				for j := 0; j < len(each); j += width {
					unique := map[[32]byte]int64{}
					for _, one := range each[j:min(len(each), j+width)] {
						for d, l := range one {
							if old, ok := unique[d]; ok && old != l {
								t.Fatal("digest/length")
							}
							unique[d] = l
						}
					}
					n += len(unique)
					for _, l := range unique {
						size += l
					}
				}
				result = append(result, charges5331{layout, probe, width, len(qs), n, size})
				t.Logf("%s probes %s batch %d blocks %d logical encoded block bytes %d", layout, probe, width, n, size)
			}
		}
		if e = rd.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if len(result) != 12 || len(roots) != 2 {
		t.Fatal("layout arms and roots")
	}
	src, side := roots["input"], roots["cell"]
	routes, e := s.RecordsCreate("cell-route-proof")
	if e != nil {
		t.Fatal(e)
	}
	at := func(r *RecordsRoot) RecordsAt {
		return RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	type descriptor struct {
		Source, Side                    RecordsAt
		Field, SourceSchema, SideSchema string
		Rows                            int
	}
	desc := descriptor{at(src), at(side), "v", fmt.Sprintf("%x", src.SchemaHash), fmt.Sprintf("%x", side.SchemaHash), len(base)}
	descBytes, e := json.Marshal(desc)
	if e != nil {
		t.Fatal(e)
	}
	var ops []RecordOp
	for i, from := range routeSlots["input"] {
		ops = append(ops, RecordOp{Op: "put", Key: "route/" + from, Value: []byte(routeSlots["cell"][i])})
	}
	ops = append(ops, RecordOp{Op: "put", Key: "!receipt", Value: descBytes})
	rr, e := s.RecordsCommit(routes.ID, &RecordBatch{Expect: routes.Gen, Ops: ops})
	if e != nil {
		t.Fatal(e)
	}
	routes = rr.Root
	// Reopen both source and sidecar and verify all routes independently from committed roots before capture.
	a, e := s.TypedOpen(src.ID, src.Gen)
	if e != nil {
		t.Fatal(e)
	}
	bside, e := s.TypedOpen(side.ID, side.Gen)
	if e != nil {
		t.Fatal(e)
	}
	maprd, e := s.RecordsOpen(routes.ID, routes.Gen)
	if e != nil {
		t.Fatal(e)
	}
	fldA, ok := a.Schema().Field("v")
	if !ok {
		t.Fatal("source field")
	}
	fldB, ok := bside.Schema().Field("v")
	if !ok || fldA.Type != fldB.Type {
		t.Fatal("side type")
	}
	var ca, cb vecAt
	unique := map[string]bool{}
	for i, from := range routeSlots["input"] {
		dst, ok, e := maprd.Get("route/" + from)
		if e != nil || !ok || string(dst) != routeSlots["cell"][i] || unique[string(dst)] {
			t.Fatal("route", i, e)
		}
		unique[string(dst)] = true
		ab, ai, e := ca.find(a, fldA.ID, fldA.Type, from)
		if e != nil || ab == nil || ai >= len(ab.keys) || ab.keys[ai] != from {
			t.Fatal("source verified route", i, e)
		}
		bb, bi, e := cb.find(bside, fldB.ID, fldB.Type, string(dst))
		if e != nil || bb == nil || bi >= len(bb.keys) || bb.keys[bi] != string(dst) {
			t.Fatal("side verified route", i, e)
		}
		if !bytes.Equal(ab.bytes(ai), bb.bytes(bi)) || !bytes.Equal(ab.bytes(ai), base[i]) {
			t.Fatal("committed route data", i)
		}
	}
	maprd.Close()
	bside.Close()
	a.Close()
	cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "cell-layout-proof", Members: []CaptureMember{{Name: "source", Kind: "records", ID: src.ID}, {Name: "sidecar", Kind: "records", ID: side.ID}, {Name: "routes", Kind: "records", ID: routes.ID}}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	exactMembers := func(c *CaptureResult) bool {
		want := map[string]RecordsAt{"source": at(src), "sidecar": at(side), "routes": at(routes)}
		if len(c.Members) != len(want) {
			return false
		}
		for _, m := range c.Members {
			x, ok := want[m.Name]
			if !ok || m.Kind != "records" || x.ID != m.ID || x.Generation != m.Generation || x.Commitment != m.Commitment {
				return false
			}
			delete(want, m.Name)
		}
		return len(want) == 0
	}
	if !exactMembers(cap) {
		t.Fatal("capture adopted wrong heads")
	}
	// Native exact selected round-trip after mutation. Receipts are trusted local builder output, not an attacker-supplied claim.
	run := func(store *Store, asked RecordsAt) error {
		pinned, e := store.CaptureAt(cap.Series, cap.Generation, true)
		if e != nil {
			return e
		}
		if !exactMembers(pinned) || pinned.Commitment != cap.Commitment || len(pinned.Missing) != 0 {
			return fmt.Errorf("capture identity")
		}
		rm, e := store.RecordsOpen(routes.ID, routes.Gen)
		if e != nil {
			return e
		}
		defer rm.Close()
		proof, ok, e := rm.Get("!receipt")
		if e != nil || !ok {
			return fmt.Errorf("missing receipt: %v", e)
		}
		var d descriptor
		if e = json.Unmarshal(proof, &d); e != nil {
			return e
		}
		if d != desc || asked != d.Source {
			return fmt.Errorf("stale or mismatched source")
		}
		rr, e := store.TypedOpen(side.ID, side.Gen)
		if e != nil {
			return e
		}
		defer rr.Close()
		// verify sidecar root/schema independently at open; source values are not read here.
		if at(rr.rd.root) != d.Side || fmt.Sprintf("%x", rr.rd.root.SchemaHash) != d.SideSchema {
			return fmt.Errorf("side root identity")
		}
		for _, probe := range []string{"4", "16"} {
			for j, w := range p.Want[probe] {
				selected := map[int]bool{}
				for _, c := range w.Cells {
					selected[c] = true
				}
				var tuples []string
				back := map[string]int{}
				for i, c := range p.IDs {
					if !selected[c] {
						continue
					}
					dst, ok, e := rm.Get("route/" + routeSlots["input"][i])
					if e != nil || !ok {
						return fmt.Errorf("missing route")
					}
					if _, dupe := back[string(dst)]; dupe {
						return fmt.Errorf("duplicate route")
					}
					back[string(dst)] = i
					tuples = append(tuples, string(dst))
				}
				sort.Strings(tuples)
				got, e := rr.Exact(ctx, "v", VectorL2, qs[j], tuples)
				if e != nil || len(got) != len(tuples) {
					return fmt.Errorf("selected vector count: %v", e)
				}
				sort.Slice(got, func(a, b int) bool {
					if got[a].Distance != got[b].Distance {
						return got[a].Distance < got[b].Distance
					}
					return back[got[a].Tuple] < back[got[b].Tuple]
				})
				for i := 0; i < 10; i++ {
					if back[got[i].Tuple] != w.Top[i] || got[i].Distance != w.Distance[i] {
						return fmt.Errorf("oracle query %d %s rank %d", j, probe, i)
					}
				}
			}
		}
		return nil
	}
	if e = run(s, at(src)); e != nil {
		t.Fatal(e)
	}
	// Change a genuine native row and a route at the current heads; old capture must remain bound.
	a, e = s.TypedOpen(src.ID, src.Gen)
	if e != nil {
		t.Fatal(e)
	}
	fldA, _ = a.Schema().Field("v")
	a.Close()
	changed, e := VectorValue(fldA.Type, floats5315(qs[0], dim))
	if e != nil {
		t.Fatal(e)
	}
	newer, e := s.TypedCommit(src.ID, &TypedBatch{Expect: src.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedInt(0)}, Set: []TypedCell{{ID: fldA.ID, TypedValue: changed}}}}})
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.RecordsCommit(routes.ID, &RecordBatch{Expect: routes.Gen, Ops: []RecordOp{{Op: "put", Key: "route/" + routeSlots["input"][0], Value: []byte(routeSlots["cell"][1])}}})
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{src.ID, side.ID, routes.ID} {
		if _, e = s.RecordsRetain(id, 1); e != nil {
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

	if e = run(s, at(newer.Root)); e == nil {
		t.Fatal("adopted stale derivative")
	}
	if e = run(s, at(src)); e != nil {
		t.Fatal("old capture reopen", e)
	}
	check, e := s.CaptureVerify(cap.Series, cap.Generation)
	if e != nil || len(check.Missing) != 0 || !exactMembers(check) {
		t.Fatal("deep capture", e)
	}
	t.Logf("source=%x side=%x routes=%x capture=%s old/new exact and 400 selected reranks verified after head mutation and retain", src.Commitment(), side.Commitment(), routes.Commitment(), cap.Commitment)
}
