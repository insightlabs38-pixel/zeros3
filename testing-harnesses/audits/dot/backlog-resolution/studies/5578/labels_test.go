package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestNativeLoadedLabelIndex5578(t *testing.T) {
	old := gphLoadedPacked
	defer func() { gphLoadedPacked = old }()
	gphLoadedPacked = true
	var rows []gphLoaded
	// Mix long dense runs, alternating literal blocks, holes, and maximum ID.
	for i := uint64(0); i < 9000; i++ {
		if i%293 == 0 {
			continue
		}
		l := uint32(i / 512)
		if i >= 4096 && i < 6144 {
			l = uint32(i % 7)
		}
		rows = append(rows, gphLoaded{i, l})
	}
	rows = append(rows, gphLoaded{math.MaxUint64 - 1, 9}, gphLoaded{math.MaxUint64, 9})
	var x gphLoadedIndex
	for _, v := range rows {
		x.add(v)
	}
	if len(x.blocks) == 0 || len(x.open) == 0 {
		t.Fatal("block/tail")
	}
	hasL, hasR := false, false
	for _, p := range x.blocks {
		hasL = hasL || len(p.rows) > 0
		hasR = hasR || len(p.runs) > 0
	}
	if !hasL || !hasR {
		t.Fatal("literal/range controls")
	}
	oracle := func(id uint64) (uint32, bool) { return gphLoadedFind(rows, id) }
	c := gphLoadedCursor{}
	for i := uint64(0); i < 9002; i++ {
		a, ok := oracle(i)
		b, ok2 := x.seek(i, &c)
		if a != b || ok != ok2 {
			t.Fatal("monotone gap", i)
		}
		b, ok2 = x.find(i)
		if a != b || ok != ok2 {
			t.Fatal("random lookup", i)
		}
	}
	for _, i := range []uint64{math.MaxUint64 - 2, math.MaxUint64 - 1, math.MaxUint64} {
		a, ok := oracle(i)
		b, ok2 := x.seek(i, &c)
		if a != b || ok != ok2 {
			t.Fatal("maximum id", i)
		}
	}
	rng := rand.New(rand.NewPCG(5578, 260))
	for i := 0; i < 10000; i++ {
		v := uint64(rng.Int64N(9002))
		a, ok := oracle(v)
		b, ok2 := x.find(v)
		if a != b || ok != ok2 {
			t.Fatal("random", v)
		}
	}
	// Old label index is a test-only ablation and has same semantics.
	gphLoadedPacked = false
	var flat gphLoadedIndex
	for _, v := range rows {
		flat.add(v)
	}
	if a, ok := flat.find(math.MaxUint64); !ok || a != 9 {
		t.Fatal("stock")
	}
}
func source5578(t *testing.T, kind string) (GraphSchema, []GraphItem, int, int) {
	t.Helper()
	var items []GraphItem
	var schema GraphSchema
	if kind == "road" {
		schema.Types = []GraphType{{Name: "road", Undirected: true, Unique: true}}
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROAD5556"), "roadNet-PA.txt.gz.subset"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		var nv, ne int
		for sc.Scan() {
			var typ string
			var a, b uint64
			n, _ := fmt.Sscan(sc.Text(), &typ, &a, &b)
			if typ == "v" && n == 2 {
				v := a
				items = append(items, GraphItem{Vertex: &GraphElement{ID: &v}})
				nv++
			} else if typ == "e" && n == 3 {
				items = append(items, GraphItem{Edge: &GraphElement{Type: "road", From: GraphID(a), To: GraphID(b)}})
				ne++
			} else {
				t.Fatal("road source")
			}
		}
		if sc.Err() != nil || nv != 4096 {
			t.Fatal(sc.Err(), nv)
		}
		return schema, items, nv, ne
	}
	g := load5565(os.Getenv("ZS_FLIGHT5565"))
	if len(g.g) != 3214 || g.edges != 36906 {
		t.Fatal("flight source")
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_FLIGHT5565"), "airports.dat"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	all, e := r.ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	country := map[int]string{}
	for _, a := range all {
		i, e := strconv.Atoi(a[0])
		if e == nil {
			country[i] = a[3]
		}
	}
	labels := map[string]string{}
	var allowed []string
	for _, i := range g.ids {
		c := country[i]
		name, ok := labels[c]
		if !ok {
			name = fmt.Sprintf("c%04d", len(labels))
			labels[c] = name
			allowed = append(allowed, name)
			schema.Labels = append(schema.Labels, GraphLabel{Name: name})
		}
		v := uint64(i)
		ls := []string{name}
		items = append(items, GraphItem{Vertex: &GraphElement{ID: &v, Labels: &ls}})
	}
	schema.Types = []GraphType{{Name: "route", Unique: true, From: allowed, To: allowed}}
	for a, es := range g.g {
		for _, v := range es {
			items = append(items, GraphItem{Edge: &GraphElement{Type: "route", From: GraphID(uint64(g.ids[a])), To: GraphID(uint64(g.ids[v.to]))}})
		}
	}
	return schema, items, len(g.ids), g.edges
}
func TestNativeLoadedLabelsGraph5578(t *testing.T) {
	old := gphLoadedPacked
	defer func() { gphLoadedPacked = old }()
	for _, kind := range []string{"road", "country-flight"} {
		t.Run(kind, func(t *testing.T) {
			schema, items, nv, ne := source5578(t, kind)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var first *RecordsRoot
			for _, packed := range []bool{false, true} {
				gphLoadedPacked = packed
				r, e := s.GraphCreate(&schema, "exact loaded labels")
				if e != nil {
					t.Fatal(e)
				}
				i := 0
				source := func() (*GraphItem, error) {
					if i == len(items) {
						return nil, nil
					}
					v := &items[i]
					i++
					return v, nil
				}
				res, e := s.GraphLoad(t.Context(), r.ID, source, GraphLoadOptions{Expect: r.Gen, Memory: 64 << 20})
				if e != nil || !res.Committed || res.Vertices != uint64(nv) || res.Edges != uint64(ne) || i != len(items) {
					t.Fatal("native load", e, res)
				}
				check, e := s.GraphCheck(r.ID, res.Root.Gen)
				if e != nil || check.Vertices != uint64(nv) || check.Edges != uint64(ne) {
					t.Fatal("whole graph", e, check)
				}
				if first != nil && first.tree != res.Root.tree {
					t.Fatal("exact canonical native graph root", first.tree, res.Root.tree)
				}
				first = res.Root
				t.Logf("source%s packed%t vertices%d edges%d root%x", kind, packed, nv, ne, res.Root.tree.sum)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("deep", e, v)
			}
		})
	}
	// Nonmatching required label on a newly loaded end must reject before publication.
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, packed := range []bool{false, true} {
		gphLoadedPacked = packed
		r, e := s.GraphCreate(&GraphSchema{Labels: []GraphLabel{{Name: "a"}, {Name: "b"}}, Types: []GraphType{{Name: "edge", From: []string{"a"}, To: []string{"b"}}}}, "refusal")
		if e != nil {
			t.Fatal(e)
		}
		ls := []string{"a"}
		x, y := uint64(0), uint64(1)
		v := []GraphItem{{Vertex: &GraphElement{ID: &x, Labels: &ls}}, {Vertex: &GraphElement{ID: &y, Labels: &ls}}, {Edge: &GraphElement{Type: "edge", From: GraphID(0), To: GraphID(1)}}}
		i := 0
		source := func() (*GraphItem, error) {
			if i == len(v) {
				return nil, nil
			}
			a := &v[i]
			i++
			return a, nil
		}
		if _, e = s.GraphLoad(t.Context(), r.ID, source, GraphLoadOptions{Expect: r.Gen, Memory: 64 << 20}); e == nil || !strings.Contains(e.Error(), "label") {
			t.Fatal("wrong endpoint label refusal", e)
		}
		got, e := s.RecordsRootAt(r.ID, 0)
		if e != nil || got.Gen != r.Gen || got.Commitment() != r.Commitment() {
			t.Fatal("failed load changed root", e)
		}
	}
}
