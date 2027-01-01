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

type plan5327 struct {
	Rows, Dim int
	IDs       []int
	SHA       map[string]string
	Want      map[string][]struct {
		Cells, Top []int
		Distance   []float64
	}
}

func wholeHash5327(a [][]byte) string {
	h := sha256.New()
	for _, b := range a {
		h.Write(b)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

type charges5327 struct {
	Layout, Probes          string
	Window, Queries, Blocks int
	Bytes                   int64
}

func TestNativeCellPhysical5327(t *testing.T) {
	ctx := context.Background()
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_OUT5327"), "oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var p plan5327
	if e = json.Unmarshal(b, &p); e != nil {
		t.Fatal(e)
	}
	base, dim := readFvec5315(t, filepath.Join(os.Getenv("ZS_SIFT5315"), "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(os.Getenv("ZS_SIFT5315"), "siftsmall_query.fvecs"))
	if len(base) != p.Rows || dim != p.Dim || qd != dim || len(p.IDs) != len(base) || wholeHash5327(base) != p.SHA["base"] || wholeHash5327(qs) != p.SHA["query"] {
		t.Fatal("source identity")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	cells := make([]int, len(base))
	for i := range cells {
		cells[i] = i
	}
	sort.SliceStable(cells, func(i, j int) bool { return p.IDs[cells[i]] < p.IDs[cells[j]] })
	var result []charges5327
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
				result = append(result, charges5327{layout, probe, width, len(qs), n, size})
				t.Logf("%s probes %s batch %d blocks %d logical encoded block bytes %d", layout, probe, width, n, size)
			}
		}
		if e = rd.Close(); e != nil {
			t.Fatal(e)
		}
	}
	if len(result) != 12 {
		t.Fatal("all arms")
	}
	b, e = json.MarshalIndent(result, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(os.Getenv("ZS_OUT5327"), "native-plan.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
