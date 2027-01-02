package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func buildRoad5568(t *testing.T, s *Store, path string, offset uint64) (*RecordsRoot, []uint64, int64) {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var ids []uint64
	var edges [][2]uint64
	at := map[uint64]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var typ string
		var a, b uint64
		n, _ := fmt.Sscan(sc.Text(), &typ, &a, &b)
		if typ == "v" && n == 2 {
			v := offset + uint64(len(ids))
			ids = append(ids, v)
			at[a] = v
		} else if typ == "e" && n == 3 {
			u, ok := at[a]
			v, ok2 := at[b]
			if !ok || !ok2 {
				t.Fatal("source order")
			}
			edges = append(edges, [2]uint64{u, v})
		} else {
			t.Fatal("source")
		}
	}
	if sc.Err() != nil || len(ids) != 4096 {
		t.Fatal("road source", sc.Err())
	}
	r, e := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "road", Undirected: true, Unique: true}}}, "real road mapping")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: r.Gen}
	for _, i := range ids {
		v := i
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	res, e := s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	b = &GraphBatch{Expect: r.Gen}
	for _, p := range edges {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Type: "road", From: GraphID(p[0]), To: GraphID(p[1])}})
	}
	res, e = s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	return res.Root, ids, int64(len(edges))
}
func TestNativeAdjNumber5568(t *testing.T) {
	oldA, oldB := adjGraphNumberBits, adjStepEdges
	defer func() { adjGraphNumberBits, adjStepEdges = oldA, oldB }()
	// Exercise the existing large-build numbering branch on actual original
	// source while keeping the focused fixture small enough for this machine.
	adjStepEdges = 2048
	for _, kind := range []string{"flights", "road-dense", "road-sparse"} {
		t.Run(kind, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var r *RecordsRoot
			var ids []uint64
			var edgeN int64
			if kind == "flights" {
				g := load5565(os.Getenv("ZS_FLIGHT5565"))
				if len(g.g) != 3214 || g.edges != 36906 {
					t.Fatal("source")
				}
				r = graph5565Build(t, s, g, "int64")
				for _, i := range g.ids {
					ids = append(ids, uint64(i))
				}
				edgeN = int64(g.edges)
			} else {
				off := uint64(0)
				if strings.HasSuffix(kind, "sparse") {
					off = 1 << 36
				}
				r, ids, edgeN = buildRoad5568(t, s, filepath.Join(os.Getenv("ZS_ROAD5556"), "roadNet-PA.txt.gz.subset"), off)
			}
			if _, e = s.GraphCheck(r.ID, r.Gen); e != nil {
				t.Fatal(e)
			}
			rd, e := s.RecordsOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			def, e := s.adjDefOf(AdjacencyDef{Source: r.ID}, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			p, e := def.plan()
			if e != nil {
				t.Fatal(e)
			}
			adjGraphNumberBits = true
			mask := adjNativeEndBits(rd, &def, "")
			if (kind == "road-sparse") != (mask == nil) {
				t.Fatal("dense/sparse admission", kind, len(mask))
			}
			if adjNativeEndBits(rd, &def, adjNames) != nil {
				t.Fatal("forced names admission")
			}
			changed := def
			changed.From.Path = "$key/3"
			if adjNativeEndBits(rd, &changed, "") != nil {
				t.Fatal("custom endpoint admission")
			}
			for _, form := range []string{"", adjNames} {
				var prev *adjWork
				for _, on := range []bool{false, true} {
					adjGraphNumberBits = on
					x := &AdjReader{adjPlan: p, s: s, rd: rd}
					w := x.work(nil)
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					st := time.Now()
					if e = w.number(&adjUpdate{s: s}, rd, form); e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(st)
					runtime.ReadMemStats(&m1)
					t.Logf("number source%s form%q bitmap%t selected%s names%d labels%d alloc%d ns%d", kind, form, on, w.st.Form, w.st.Named, w.st.Labels, m1.TotalAlloc-m0.TotalAlloc, elapsed.Nanoseconds())
					if prev != nil && (!reflect.DeepEqual(prev.st, w.st) || !reflect.DeepEqual(prev.ops, w.ops) || !reflect.DeepEqual(prev.labels, w.labels) || !reflect.DeepEqual(prev.names, w.names)) {
						t.Fatal("exact native numbering state", kind, form)
					}
					prev = w
				}
			}
			var first *AdjResult
			for _, on := range []bool{false, true} {
				adjGraphNumberBits = on
				st := time.Now()
				res, e := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
				if e != nil {
					t.Fatal("actual native build", kind, e)
				}
				ns := time.Since(st).Nanoseconds()
				proof, e := s.AdjVerify(t.Context(), res.ID, res.Root.Gen)
				if e != nil || proof.Edges != edgeN {
					t.Fatal("native whole source proof", e, proof)
				}
				t.Logf("build source%s bitmap%t form%s rootTree%x nodesRead%d written%d ns%d", kind, on, res.State.Form, res.Root.tree.sum, res.NodesRead, res.Written, ns)
				if first != nil {
					if first.Root.tree != res.Root.tree || !reflect.DeepEqual(first.State, res.State) {
						t.Fatal("exact index root/state", kind, first.Root.tree, res.Root.tree)
					}
					for _, v := range []uint64{ids[0], ids[len(ids)/2], ids[len(ids)-1]} {
						for _, in := range []bool{false, true} {
							q := AdjQuery{Vertex: IndexValue(gphAppendID(nil, v)), In: in, Plan: "index"}
							var a, b bytes.Buffer
							for j, z := range []*AdjResult{first, res} {
								dst := []*bytes.Buffer{&a, &b}[j]
								_, e = s.AdjSelect(t.Context(), z.ID, r.Gen, q, func(ed AdjEdge) error {
									raw, e := ed.MarshalJSON()
									if e == nil {
										dst.Write(raw)
										dst.WriteByte('\n')
									}
									return e
								})
								if e != nil {
									t.Fatal(e)
								}
							}
							if !bytes.Equal(a.Bytes(), b.Bytes()) {
								t.Fatal("exact selection", v, in)
							}
						}
					}
				}
				first = res
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("deep", e, v)
			}
		})
	}
}
