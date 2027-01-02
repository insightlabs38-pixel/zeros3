package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type edge5625 struct {
	a, b uint64
	typ  string
}

func term5625(r io.Reader) (string, error) {
	var b [4]byte
	if _, e := io.ReadFull(r, b[:]); e != nil {
		return "", e
	}
	n := binary.BigEndian.Uint32(b[:])
	if n == 0 || n > 1<<24 {
		return "", fmt.Errorf("length")
	}
	a := make([]byte, n)
	_, e := io.ReadFull(r, a)
	return string(a), e
}
func TestNumericKeyedGraphLoad5631(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RDF5625"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	named := map[string]uint64{}
	var terms []string
	var edges []edge5625
	preds := map[string]string{}
	id := func(k string) uint64 {
		if v, ok := named[k]; ok {
			return v
		}
		v := uint64(len(terms))
		named[k] = v
		terms = append(terms, k)
		return v
	}
	for range 120000 {
		a, e := term5625(r)
		b, e2 := term5625(r)
		c, e3 := term5625(r)
		if e != nil || e2 != nil || e3 != nil {
			t.Fatal("real source", e, e2, e3)
		}
		k := preds[b]
		if k == "" {
			h := sha256.Sum256([]byte(b))
			k = fmt.Sprintf("p%x", h)
			preds[b] = k
		}
		edges = append(edges, edge5625{id(a), id(c), k})
	}
	named = nil
	schema := GraphSchema{VertexProperties: []typedFieldJSON{{Name: "term", Type: TypedType{Kind: TypedBinary}}}}
	var labels []string
	for _, k := range preds {
		labels = append(labels, k)
	}
	slices.Sort(labels)
	for _, k := range labels {
		schema.Types = append(schema.Types, GraphType{Name: k})
	}
	// Deterministic first-encounter IDs and exact scoped producer key bytes.
	var first volRef
	var old = gphLabNumericRefs5625
	defer func() { gphLabNumericRefs5625 = old }()
	for _, fast := range []bool{false, true} {
		t.Run(fmt.Sprint(fast), func(t *testing.T) {
			gphLabNumericRefs5625 = fast
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			gr, e := s.GraphCreate(&schema, "real WordNet typed term load")
			if e != nil {
				t.Fatal(e)
			}
			g, e := s.GraphOpen(gr.ID, gr.Gen)
			if e != nil {
				t.Fatal(e)
			}
			field, ok := g.def.property(gphVertices)("term")
			g.Close()
			if !ok {
				t.Fatal("term field")
			}
			i, j := 0, 0
			var live uint64
			next := func() (*GraphItem, error) {
				if i < len(terms) {
					p := i
					i++
					v := uint64(p)
					h := sha256.Sum256([]byte(terms[p]))
					return &GraphItem{Vertex: &GraphElement{ID: &v, Key: fmt.Sprintf("%x", h), Set: []TypedCell{{field, TypedBytes(terms[p])}}}}, nil
				}
				if j < len(edges) {
					v := edges[j]
					j++
					return &GraphItem{Edge: &GraphElement{Type: v.typ, From: GraphID(v.a), To: GraphID(v.b)}}, nil
				}
				runtime.GC()
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				live = m.HeapAlloc
				return nil, nil
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			st := time.Now()
			res, e := s.GraphLoad(t.Context(), gr.ID, next, GraphLoadOptions{Expect: gr.Gen, Memory: 128 << 20})
			elapsed := time.Since(st).Nanoseconds()
			runtime.ReadMemStats(&b)
			if e != nil || !res.Committed || res.Vertices != uint64(len(terms)) || res.Edges != uint64(len(edges)) {
				t.Fatal("native load", e)
			}
			if first.n != 0 && first != res.Root.tree {
				t.Fatal("exact native root")
			}
			first = res.Root.tree
			p, e := s.GraphCheck(gr.ID, res.Root.Gen)
			if e != nil || p.Vertices != uint64(len(terms)) || p.Edges != uint64(len(edges)) {
				t.Fatal("native proof", e)
			}
			t.Logf("fast%t realTerms%d realEdges%d liveSourceEnd%d startingHeap%d alloc%d loadNs%d nodeB%d spill%d root%x exact", fast, len(terms), len(edges), live, a.HeapAlloc, b.TotalAlloc-a.TotalAlloc, elapsed, res.NodeBytes, res.Spilled, res.Root.tree.sum)
			gphLabNumericRefs5625 = fast
			// Sorted publication validation still independently refuses duplicate keys.
			gr2, e := s.GraphCreate(&schema, "duplicate and keyed-ref controls")
			if e != nil {
				t.Fatal(e)
			}
			mk := func(items []*GraphItem) GraphSource {
				return func() (*GraphItem, error) {
					if len(items) == 0 {
						return nil, nil
					}
					v := items[0]
					items = items[1:]
					return v, nil
				}
			}
			u, v := uint64(0), uint64(1)
			_, e = s.GraphLoad(t.Context(), gr2.ID, mk([]*GraphItem{{Vertex: &GraphElement{ID: &u, Key: "duplicate"}}, {Vertex: &GraphElement{ID: &v, Key: "duplicate"}}}), GraphLoadOptions{Expect: gr2.Gen})
			if e == nil {
				t.Fatal("duplicate accepted")
			}
			h, e := s.GraphOpen(gr2.ID, 0)
			if e != nil || h.rd.root.Gen != gr2.Gen {
				t.Fatal("partial duplicate publication", e)
			}
			h.Close()
			items := []*GraphItem{{Vertex: &GraphElement{ID: &u, Key: "a"}}, {Vertex: &GraphElement{ID: &v, Key: "b"}}, {Edge: &GraphElement{Type: labels[0], From: GraphKey("a"), To: GraphKey("b")}}}
			_, e = s.GraphLoad(t.Context(), gr2.ID, mk(items), GraphLoadOptions{Expect: gr2.Gen})
			if fast && e == nil || !fast && e != nil {
				t.Fatal("keyed contract", fast, e)
			}
		})
	}
}
