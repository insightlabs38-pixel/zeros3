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

type plan5345 struct {
	SourceSHA       string `json:"source_sha"`
	QuerySHA        string `json:"query_sha"`
	Axis            int
	Random, Spatial []int
}
type graph5345 struct {
	Name, Source, Index, Contents string
	Generation                    uint64
	Nodes, Links, CodeSame        int
	BuildNS                       int64
	Edges                         map[int][]int
	Entries                       []int
	Recall                        float64
}
type logical5345 struct {
	id int
	d  float64
}

func sha5345(rows [][]byte) string {
	h := sha256.New()
	for _, r := range rows {
		h.Write(r)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func TestNativeForkGraph5345(t *testing.T) {
	ctx := context.Background()
	out := os.Getenv("ZS_OUT5345")
	source := os.Getenv("ZS_SIFT5315")
	b, e := os.ReadFile(filepath.Join(out, "plan.json"))
	if e != nil {
		t.Fatal(e)
	}
	var p plan5345
	if e = json.Unmarshal(b, &p); e != nil {
		t.Fatal(e)
	}
	raw, d := readFvec5315(t, filepath.Join(source, "siftsmall_base.fvecs"))
	qs, qd := readFvec5315(t, filepath.Join(source, "siftsmall_query.fvecs"))
	raw = raw[:4096]
	if d != 128 || qd != d || len(p.Random) != len(raw) || len(p.Spatial) != len(raw) || sha5345(raw) != p.SourceSHA || sha5345(qs) != p.QuerySHA {
		t.Fatal("source geometry")
	}
	qv := make([][]float32, len(qs))
	for j, b := range qs {
		for _, x := range floats5315(b, d) {
			qv[j] = append(qv[j], float32(x))
		}
	}
	values := make([][]float64, len(raw))
	for i, b := range raw {
		values[i] = floats5315(b, d)
	}
	truth := make([][]int, len(qs))
	for j, q := range qs {
		var all []logical5345
		for i, x := range values {
			var sum float64
			for k, a := range x {
				z := a - float64(qv[j][k])
				sum += z * z
			}
			all = append(all, logical5345{i, sum})
		}
		sort.Slice(all, func(a, b int) bool {
			if all[a].d != all[b].d {
				return all[a].d < all[b].d
			}
			return all[a].id < all[b].id
		})
		for _, a := range all[:10] {
			truth[j] = append(truth[j], a.id)
		}
		_ = q
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	type built struct {
		g     graph5345
		ans   [][]logical5345
		codes map[int]annPoint
		root  *RecordsRoot
	}
	makeGraph := func(name string, ids []int, fullCodes map[int]annPoint) built {
		t.Helper()
		var schema TypedSchema
		if e := json.Unmarshal([]byte(fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,%d)"}],"key":["id"]}`, d)), &schema); e != nil {
			t.Fatal(e)
		}
		r, e := s.TypedCreate(&schema, "fork-graph-reference")
		if e != nil {
			t.Fatal(e)
		}
		tr, e := s.TypedOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		field, ok := tr.Schema().Field("v")
		if !ok {
			t.Fatal("field")
		}
		tupleToID := map[string]int{}
		var ops []TypedOp
		for _, id := range ids {
			k := []TypedValue{TypedInt(int64(id))}
			tuple, e := tr.Schema().Tuple(k)
			if e != nil {
				t.Fatal(e)
			}
			tupleToID[string(tuple)] = id
			v, e := VectorValue(field.Type, floats5315(raw[id], d))
			if e != nil || !bytes.Equal(v.B, raw[id]) {
				t.Fatal("true vector", id, e)
			}
			ops = append(ops, TypedOp{Op: "put", Key: k, Set: []TypedCell{{ID: field.ID, TypedValue: v}}})
		}
		tr.Close()
		rr, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: ops})
		if e != nil {
			t.Fatal(e)
		}
		r = rr.Root
		start := time.Now()
		ix, e := s.VectorIndexCreate(ctx, r.ID, &VectorIndexBuild{Field: "v", Metric: VectorL2, Kind: "graph", Degree: 16, Effort: 64, Bits: 8, Without: true})
		if e != nil || !ix.Ready {
			t.Fatal("native graph", name, e)
		}
		elapsed := time.Since(start).Nanoseconds()
		a, e := s.AnnFor(ix.ID, r)
		if e != nil {
			t.Fatal(e)
		}
		defer a.Close()
		st := a.State()
		if a.Answers(r) != "generation" || st.Contents != fmt.Sprintf("%x", r.Contents()) || st.Rows != int64(len(ids)) || st.Vertices != len(ids) || st.Linked == 0 || st.Bits != 8 {
			t.Fatal("native index identity", name, st)
		}
		vs := make([]uint32, a.Nodes())
		for i := range vs {
			vs[i] = uint32(i)
		}
		tuples, live, e := a.Tuples(vs)
		if e != nil {
			t.Fatal(e)
		}
		vertex := make([]int, len(vs))
		seen := map[int]bool{}
		codes := map[int]annPoint{}
		same := 0
		for i, key := range tuples {
			id, ok := tupleToID[key]
			if !ok || !live[i] || seen[id] {
				t.Fatal("tuple mapping", name, i, id)
			}
			seen[id] = true
			vertex[i] = id
			node, ok, e := a.Node(key)
			if e != nil || !ok || node != uint32(i) {
				t.Fatal("node inverse", e)
			}
			pt, e := a.g.point(uint32(i), &annIO{x: a.x})
			if e != nil {
				t.Fatal(e)
			}
			clone := *pt
			clone.c8 = append([]byte(nil), pt.c8...)
			clone.c16 = append([]uint16(nil), pt.c16...)
			codes[id] = clone
			if old, ok := fullCodes[id]; ok && clone.same(&old) {
				same++
			}
		}
		result := graph5345{Name: name, Source: fmt.Sprintf("%x", r.Commitment()), Index: fmt.Sprintf("%x", a.Root().Commitment()), Contents: fmt.Sprintf("%x", r.Contents()), Generation: r.Gen, Nodes: len(vs), CodeSame: same, BuildNS: elapsed, Edges: map[int][]int{}}
		if e = a.Links(vs, func(v uint32, l []uint32) {
			id := vertex[v]
			for _, w := range l {
				if int(w) >= len(vertex) {
					t.Fatal("foreign link")
				}
				result.Edges[id] = append(result.Edges[id], vertex[w])
				result.Links++
			}
		}); e != nil {
			t.Fatal(e)
		}
		for _, v := range a.Entries() {
			if int(v) >= len(vertex) {
				t.Fatal("entry")
			}
			result.Entries = append(result.Entries, vertex[v])
		}
		sr, e := s.RecordsOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer sr.Close()
		var answers [][]logical5345
		matches := 0
		for j, q := range qv {
			ans, e := a.Search(ctx, sr, AnnQuery{Vector: q, K: 10, Effort: 64})
			if e != nil {
				t.Fatal("native graph search", e)
			}
			var hits []logical5345
			for _, h := range ans.Hits {
				id, ok := tupleToID[h.Key]
				if !ok {
					t.Fatal("foreign query")
				}
				hits = append(hits, logical5345{id, h.Distance})
				for _, v := range truth[j] {
					if v == id {
						matches++
					}
				}
			}
			answers = append(answers, hits)
		}
		result.Recall = float64(matches) / float64(len(qv)*10)
		t.Logf("%s nodes%d links%d same-code%d native-query-global-recall %.4f build %s", name, result.Nodes, result.Links, same, result.Recall, time.Duration(elapsed))
		return built{result, answers, codes, r}
	}
	all := make([]int, len(raw))
	for i := range all {
		all[i] = i
	}
	full := makeGraph("full", all, nil)
	outGraphs := []graph5345{full.g}
	for _, branch := range []struct {
		name  string
		split []int
	}{{"random", p.Random}, {"spatial", p.Spatial}} {
		var ids [2][]int
		for i, side := range branch.split {
			if side < 0 || side > 1 {
				t.Fatal("split")
			}
			ids[side] = append(ids[side], i)
		}
		a := makeGraph(branch.name+"-a", ids[0], full.codes)
		b := makeGraph(branch.name+"-b", ids[1], full.codes)
		outGraphs = append(outGraphs, a.g, b.g)
		t.Logf("%s code same %d/%d (observed, not assumed)", branch.name, a.g.CodeSame+b.g.CodeSame, len(raw))
		if a.root.Contents() == full.root.Contents() || b.root.Contents() == full.root.Contents() {
			t.Fatal("source identity accidentally equal")
		}
		n := 0
		for j := range qs {
			hits := append(append([]logical5345(nil), a.ans[j]...), b.ans[j]...)
			sort.Slice(hits, func(a, b int) bool {
				if hits[a].d != hits[b].d {
					return hits[a].d < hits[b].d
				}
				return hits[a].id < hits[b].id
			})
			if len(hits) < 10 {
				t.Fatal("fork results")
			}
			for _, h := range hits[:10] {
				for _, v := range truth[j] {
					if h.id == v {
						n++
					}
				}
			}
		}
		t.Logf("%s independent native-query union recall %.4f", branch.name, float64(n)/float64(len(qs)*10))
	}
	b, e = json.MarshalIndent(outGraphs, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "native-graphs.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
