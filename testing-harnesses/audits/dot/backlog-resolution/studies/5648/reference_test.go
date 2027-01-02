package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type event5648 struct {
	key     string
	role    uint32
	term    RDFTerm
	blank   string
	ordinal int
}
type assignment5648 struct {
	e  event5648
	id uint64
}
type quad5648 struct {
	from, to, graph uint64
	pred            string
}
type model5648 struct {
	ids   map[string]assignment5648
	edges map[quad5648]uint64
	pred  map[string]uint32
}

func digest5648(s string) string {
	h := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(h[:])
}
func iri5648(s string) string {
	if len(s) > rdfMaxKey {
		return "<" + digest5648(s)
	}
	return s
}

// Semantic keys here include the role explicitly. They are not stored graph keys.
// Blank graph-name grouping uses semantic blank identity until numeric assignment.
func termKey5648(t RDFTerm, scope string, doc int) string {
	switch t.Kind {
	case rdfIRI:
		return "I" + t.Value
	case rdfLiteral:
		return fmt.Sprintf("L%q,%q,%q,%q", t.Value, t.Type, t.Lang, t.Dir)
	case rdfBlank:
		if scope == "" {
			return fmt.Sprintf("B%d:%s", doc, t.Value)
		}
		return "S" + scope + " " + t.Value
	}
	panic("term kind")
}
func (m *model5648) plan(t *testing.T, raw []byte, scope string, doc int, next [2]uint64) (uint64, int) {
	r, e := NewRDFReader(bytes.NewReader(raw), "nquads")
	if e != nil {
		t.Fatal(e)
	}
	var qs []RDFQuad
	var ev []event5648
	event := func(x RDFTerm, role uint32, key, blank string) {
		ev = append(ev, event5648{key, role, x, blank, len(ev)})
	}
	addTerm := func(x RDFTerm) string {
		k := termKey5648(x, scope, doc)
		role := uint32(rdfIsIRI)
		if x.Kind == rdfBlank {
			role = rdfIsBlank
		} else if x.Kind == rdfLiteral {
			role = rdfIsLiteral
		}
		event(x, role, k, "")
		return k
	}
	for {
		q, ok, e := r.Next()
		if e != nil {
			t.Fatal("positive source", e)
		}
		if !ok {
			break
		}
		qs = append(qs, q)
		addTerm(q.S)
		addTerm(q.O)
		if q.G.Kind != 0 {
			k := termKey5648(q.G, scope, doc)
			b := ""
			if q.G.Kind == rdfBlank {
				b = addTerm(q.G)
			}
			event(q.G, rdfIsGraph, "G"+k, b)
		}
	}
	// Sort groups by semantic key, retain exact first encounter, then sort novel groups by ordinal.
	slices.SortFunc(ev, func(a, b event5648) int {
		if a.key != b.key {
			return strings.Compare(a.key, b.key)
		}
		return a.ordinal - b.ordinal
	})
	var fresh []event5648
	for i := 0; i < len(ev); {
		j := i + 1
		for j < len(ev) && ev[j].key == ev[i].key {
			if ev[j].term != ev[i].term || ev[j].role != ev[i].role || ev[j].blank != ev[i].blank {
				t.Fatal("semantic identity collision")
			}
			j++
		}
		if a, ok := m.ids[ev[i].key]; ok {
			if a.e.term != ev[i].term || a.e.role != ev[i].role || a.e.blank != ev[i].blank {
				t.Fatal("head identity mismatch")
			}
		} else {
			fresh = append(fresh, ev[i])
		}
		i = j
	}
	slices.SortFunc(fresh, func(a, b event5648) int { return a.ordinal - b.ordinal })
	for i, v := range fresh {
		m.ids[v.key] = assignment5648{v, next[0] + uint64(i)}
	}
	var added uint64
	for i, q := range qs {
		a, b := m.ids[termKey5648(q.S, scope, doc)].id, m.ids[termKey5648(q.O, scope, doc)].id
		g := uint64(gphNoID)
		if q.G.Kind != 0 {
			g = m.ids["G"+termKey5648(q.G, scope, doc)].id
		}
		if _, ok := m.pred[q.P.Value]; !ok {
			m.pred[q.P.Value] = uint32(len(m.pred) + 1)
		}
		key := quad5648{a, b, g, q.P.Value}
		if _, ok := m.edges[key]; !ok {
			m.edges[key] = next[1] + uint64(i)
			added++
		}
	}
	return added, len(qs)
}
func (m *model5648) check(t *testing.T, g *GraphReader) {
	t.Helper()
	byid := map[uint64]assignment5648{}
	for _, a := range m.ids {
		if _, ok := byid[a.id]; ok {
			t.Fatal("duplicate assigned ID")
		}
		byid[a.id] = a
	}
	seen := 0
	if e := g.Vertices(GraphScan{}, func(v *GraphVertex) error {
		a, ok := byid[v.ID]
		if !ok {
			return fmt.Errorf("unplanned vertex id %d", v.ID)
		}
		x := a.e
		want := x.term
		var key string
		switch x.role {
		case rdfIsIRI:
			key = iri5648(want.Value)
		case rdfIsLiteral:
			key = "\"" + digest5648(want.String())
		case rdfIsBlank:
			want = RDFTerm{Kind: rdfBlank, Value: "b" + strconv.FormatUint(v.ID, 10)}
			if strings.HasPrefix(x.key, "S") {
				key = x.key[1:]
				key = "_:" + key
			}
		case rdfIsGraph:
			if x.blank != "" {
				id := m.ids[x.blank].id
				key = "@_:" + strconv.FormatUint(id, 10)
				want = RDFTerm{Kind: rdfBlank, Value: "b" + strconv.FormatUint(id, 10)}
			} else {
				key = "@" + iri5648(want.Value)
			}
		}
		got, label, e := rdfTermOf(v)
		if e != nil || label != x.role || got != want || key != v.Key {
			return fmt.Errorf("vertex %d role/key/term mismatch %d/%d %q/%q %v/%v error%v", v.ID, x.role, label, key, v.Key, want, got, e)
		}
		seen++
		return nil
	}); e != nil || seen != len(byid) {
		t.Fatal("vertices", seen, len(byid), e)
	}
	gotEdges := 0
	if e := g.Edges(GraphScan{}, func(e *GraphEdge) error {
		if int(e.Type) > len(g.def.Types) || len(e.Values) != 1 {
			return fmt.Errorf("shape")
		}
		p := g.def.Types[e.Type-1].Name
		if m.pred[p] != e.Type {
			return fmt.Errorf("predicate identity")
		}
		gg := uint64(gphNoID)
		if e.Values[0].State == TypedPresent {
			gg = e.Values[0].Uint()
		}
		id, ok := m.edges[quad5648{e.From, e.To, gg, p}]
		if !ok || id != e.ID {
			return fmt.Errorf("unplanned edge %d expected %d", e.ID, id)
		}
		gotEdges++
		return nil
	}); e != nil || gotEdges != len(m.edges) {
		t.Fatal("edges", gotEdges, len(m.edges), e)
	}
}
func TestRDFRoleFirstEncounter5648(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZS_RDF5648"), "*.nq"))
	if e != nil || len(files) != 12 {
		t.Fatal("fixture count", e, len(files))
	}
	slices.Sort(files)
	var whole []byte
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		whole = append(append(whole, b...), '\n')
	}
	// Original RDF1.2 directional literal syntax controls are appended unchanged.
	for _, p := range []string{"nquads-langdir-1.nq", "nquads-langdir-2.nq"} {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_RDF5648_LANG"), p))
		if e != nil {
			t.Fatal(e)
		}
		whole = append(append(whole, b...), '\n')
	}
	// Explicit long IRI boundary and role-overlap control, not claimed as producer data.
	long := "http://example/" + strings.Repeat("long/", rdfMaxKey/5+2)
	whole = append(whole, []byte(fmt.Sprintf("<%s> <http://example/p> <http://example/o> <%s> .\n", long, long))...)
	for _, scopeSeq := range [][]string{{"", "", ""}, {"shared", "shared", "different"}, {"", "shared", "shared"}} {
		t.Run(fmt.Sprint(scopeSeq), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			r, e := s.RDFCreate("actual role plan control")
			if e != nil {
				t.Fatal(e)
			}
			m := model5648{map[string]assignment5648{}, map[quad5648]uint64{}, map[string]uint32{}}
			for i, scope := range scopeSeq {
				before, e := s.GraphOpen(r.ID, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				next := before.st.next
				before.Close()
				added, rows := m.plan(t, whole, scope, i, next)
				res, e := s.RDFLoad(t.Context(), r.ID, bytes.NewReader(whole), RDFLoadOptions{Scope: scope, Expect: r.Gen, Memory: 8 << 20})
				if e != nil || res.Inserted != int64(added) || res.Present != int64(rows)-int64(added) {
					t.Fatal("load counts", e, res, added, rows)
				}
				if res.Root != nil {
					r = res.Root
				}
				g, e := s.GraphOpen(r.ID, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				m.check(t, g)
				g.Close()
				ch, e := s.GraphCheck(r.ID, r.Gen)
				if e != nil || ch.Edges != uint64(len(m.edges)) {
					t.Fatal("whole proof", e)
				}
				t.Logf("doc%d scope%q rows%d inserted%d vertices%d edges%d exact", i, scope, rows, added, len(m.ids), len(m.edges))
			}
		})
	}
}
