package main

// Tests of section 16zz29 (DF267): RDF datasets, sheets of graphs, NEAREST. What a dataset is, is judged by W3C's own cases (testdata/df267) and by sets of lines: a model here knows a dataset as the quads that were
// written, and no vertices, keys or edges. Sheets and answers of NEAREST are made again from those lines and from the vectors by themselves.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type df267Case struct {
	Suite, Type, Name, In string
	Out                   *string
}

func df267Cases(t *testing.T) (l []df267Case) {
	t.Helper()
	mustOK(t, json.Unmarshal(must2(os.ReadFile("testdata/df267/w3c.json")), &l))
	return l
}

func df267Read(text, format string, fn func(*RDFQuad) error) error {
	r, err := NewRDFReader(strings.NewReader(text), format)
	for err == nil {
		var q RDFQuad
		var ok bool
		if q, ok, err = r.Next(); err != nil || !ok {
			break
		}
		err = fn(&q)
	}
	return err
}

func df267Canon(t *testing.T, text string) string {
	t.Helper()
	var w bytes.Buffer
	must2(rdfCanonize(t.Context(), t.TempDir(), 0, func(fn func(*RDFQuad) error) error { return df267Read(text, "nquads", fn) }, &w))
	return w.String()
}

// W3C's cases of N-Triples and N-Quads, 1.1 and 1.2, and of their canonical form: all are as they should be, but for triples as terms, which are refused by name.
func TestDF267Syntax(t *testing.T) {
	n, refused := 0, 0
	for _, c := range df267Cases(t) {
		if c.Suite == "canon" {
			continue
		}
		n++
		format := "nquads"
		if strings.Contains(c.Suite, "t") {
			format = "ntriples"
		}
		var out []string
		err := df267Read(c.In, format, func(q *RDFQuad) error { out = append(out, string(q.append(nil))); return nil })
		if errors.Is(err, errRDFOffers) && strings.Contains(c.In, "<<(") {
			refused++
			continue
		}
		if neg := strings.Contains(c.Type, "Negative"); neg != (err != nil) || neg && !errors.Is(err, errRDFSyntax) && !errors.Is(err, errRDFOffers) {
			t.Errorf("%s %s %s: %v", c.Suite, c.Type, c.Name, err)
		}
		if c.Out != nil && strings.Join(out, "") != *c.Out {
			slices.Sort(out)
			if want := strings.SplitAfter(*c.Out, "\n"); !slices.Equal(out, slices.Sorted(slices.Values(want[:len(want)-1]))) {
				t.Errorf("%s %s: %q, not %q", c.Suite, c.Name, out, *c.Out)
			}
		}
		// What was read and written is read and written the same.
		var again []string
		if mustOK(t, df267Read(strings.Join(out, ""), "nquads", func(q *RDFQuad) error { again = append(again, string(q.append(nil))); return nil })); !slices.Equal(out, again) {
			t.Errorf("%s: written again %q", c.Name, again)
		}
	}
	if n < 300 || refused > 30 {
		t.Fatalf("%d cases, %d refused", n, refused)
	}
	for text, want := range map[string]string{
		"<http://a> <http://p> \"x\"@en .\r\r\n<http://a> <http://p> \"y\" . # c\r<http://a> <http://p> \"z\" .": "3",
		"<http://a> <http://p> \"a\\u0041\\U0001F600\\n\" .":                                                     "1",
		"<http://a> <http://p> \"x\"^^<http://www.w3.org/1999/02/22-rdf-syntax-ns#langString> .":                 "language tag",
		"<http://a> <http://p> \"\\uD83D\\uDE00\" .":                                                             "no character",
		"<http://a\\u003e> <http://p> <http://b> .":                                                              "no U+003E",
		"<http://a> <http://p> \"\xff\" .":                                                                       "UTF-8",
		"<a> <http://p> <http://b> .":                                                                            "not absolute",
		"<http://a> <http://p> <http://b> <http://g> <http://h> .":                                               "expected the .",
		"VERSION \"1.3\"\n": "version",
		"<http://a> <http://p> \"" + strings.Repeat("long \\\" ", 1<<16) + "\" .": "1",
	} {
		n := 0
		err := df267Read(text, "nquads", func(*RDFQuad) error { n++; return nil })
		if got := fmt.Sprint(n); err == nil && got != want || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%.80q: %d, %v", text, n, err)
		}
	}
}

// RDFC-1.0: W3C's cases, and datasets whose nodes are named anew and whose lines are shuffled.
func TestDF267Canonical(t *testing.T) {
	n := 0
	for _, c := range df267Cases(t) {
		if c.Suite != "canon" {
			continue
		}
		n++
		var w bytes.Buffer
		_, err := rdfCanonize(t.Context(), t.TempDir(), 0, func(fn func(*RDFQuad) error) error { return df267Read(c.In, "nquads", fn) }, &w)
		if c.Type == "NegativeEvalTest" {
			if !errors.Is(err, errRDFHard) {
				t.Errorf("%s: %v", c.Name, err)
			}
			continue
		}
		if err != nil || w.String() != *c.Out {
			t.Errorf("%s: %v\n%s\nnot\n%s", c.Name, err, w.String(), *c.Out)
		}
	}
	if n < 60 {
		t.Fatal(n, "cases")
	}
	r := rand.New(rand.NewPCG(7, 1))
	for range 60 {
		var lines []string
		for range 2 + r.IntN(14) { // few predicates and nodes: many are alike
			lines = append(lines, fmt.Sprintf("_:n%d <http://p/%d> _:n%d %s.\n", r.IntN(6), r.IntN(2), r.IntN(6), []string{"", "_:n1 ", "<http://g> "}[r.IntN(3)]))
		}
		a := df267Canon(t, strings.Join(lines, ""))
		p := r.Perm(6)
		for i, l := range lines {
			for k := range 6 {
				l = strings.ReplaceAll(l, fmt.Sprintf("_:n%d ", k), fmt.Sprintf("_:m%d ", p[k]))
			}
			lines[i] = l
		}
		r.Shuffle(len(lines), func(i, j int) { lines[i], lines[j] = lines[j], lines[i] })
		if b := df267Canon(t, strings.Join(append(lines, lines[0]), "")); a != b {
			t.Fatalf("%s\nis not\n%s", a, b)
		}
		lines[0] = strings.Replace(lines[0], "<http://p/", "<http://q/", 1)
		if b := df267Canon(t, strings.Join(lines, "")); a == b {
			t.Fatal("another dataset has the same form")
		}
	}
}

// ---- a model: a dataset is a set of lines -------------------------------------------------------------------------

func df267Lines(t *testing.T, s *Store, id string, gen uint64) map[string]bool {
	t.Helper()
	d := must2(s.RDFOpen(id, gen))
	defer d.Close()
	var w bytes.Buffer
	n := must2(d.Write(t.Context(), &w, "nquads", RDFPattern{}))
	m := map[string]bool{}
	for _, l := range strings.SplitAfter(w.String(), "\n") {
		if l != "" {
			if m[l] {
				t.Fatalf("%q is there twice", l)
			}
			m[l] = true
		}
	}
	if int64(len(m)) != n || d.Graph().st.n[1] != uint64(n) {
		t.Fatalf("%d quads, %d written", d.Graph().st.n[1], n)
	}
	return m
}

func df267Term(r *rand.Rand, place byte) string {
	iri := func() string {
		if r.IntN(12) == 0 {
			return "<http://long/" + strings.Repeat("x", 1100) + fmt.Sprint(r.IntN(3)) + ">"
		}
		return fmt.Sprintf("<http://e/%d>", r.IntN(9))
	}
	if place == 'p' {
		return fmt.Sprintf("<http://p/%d>", r.IntN(5))
	}
	if place == 'g' && r.IntN(2) == 0 {
		return ""
	}
	if r.IntN(3) == 0 {
		return fmt.Sprintf("_:n%d", r.IntN(6))
	}
	if place == 'o' && r.IntN(2) == 0 {
		return []string{`"1"`, `"1"@en`, `"1"@en--rtl`, `"1"^^<http://www.w3.org/2001/XMLSchema#integer>`, `"01"^^<http://www.w3.org/2001/XMLSchema#integer>`, `""`, `"a\n\"\\\u0001é"`, `"` + strings.Repeat("big ", 900) + `"`}[r.IntN(8)]
	}
	return iri()
}

func df267Quad(r *rand.Rand) string {
	return strings.Join([]string{df267Term(r, 's'), df267Term(r, 'p'), df267Term(r, 'o'), df267Term(r, 'g')}, " ") + " .\n"
}

// admit reads a generation as one from elsewhere.
func df267Admit(t *testing.T, s *Store, id string, gen uint64) {
	t.Helper()
	if _, err := s.graphAdmit(must2(s.RecordsRootAt(id, gen)), nil); err != nil {
		t.Fatal(err)
	}
}

// Loads and patches through random states: each generation is the set that the model has, by lines and, where new nodes came, by the canonical form.
func TestDF267Model(t *testing.T) {
	s := newTestStore(t)
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(seed, 267))
		id := must2(s.RDFCreate("")).ID
		scoped := map[string]bool{} // what the scope "s" has said so far, with its labels
		var texts []string          // and the loads without one: each has nodes of its own
		for load := range 4 {
			var doc strings.Builder
			for range r.IntN(40) {
				doc.WriteString(df267Quad(r))
			}
			o := RDFLoadOptions{}
			if load%2 == 0 {
				o.Scope = "s"
			}
			must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), o))
			if o.Scope != "" {
				for _, l := range strings.SplitAfter(doc.String(), "\n") {
					scoped[l] = true
				}
			} else {
				texts = append(texts, strings.ReplaceAll(doc.String(), "_:n", fmt.Sprintf("_:doc%dn", load)))
			}
		}
		now := df267Lines(t, s, id, 0)
		if a, b := df267Canon(t, strings.Join(slices.Collect(maps.Keys(now)), "")), df267Canon(t, strings.Join(append(texts, slices.Collect(maps.Keys(scoped))...), "")); a != b {
			t.Fatalf("seed %d: loaded\n%s\nnot\n%s", seed, a, b)
		}
		df267Admit(t, s, id, 0)
		states := map[uint64]map[string]bool{must2(s.RecordsRootAt(id, 0)).Gen: now}
		for range 12 {
			now = maps.Clone(now)
			all := slices.Sorted(maps.Keys(now))
			var b strings.Builder
			b.WriteString("TX .\n")
			inserted, deleted := 0, 0
			for range 1 + r.IntN(8) {
				l := df267Quad(r)
				for k := range 6 { // a node that is there, or was
					l = strings.ReplaceAll(l, fmt.Sprintf("_:n%d ", k), fmt.Sprintf("_:b%d ", k+1))
				}
				if i := r.IntN(3); i < 2 && len(all) > 0 {
					l = all[r.IntN(len(all))]
				}
				q := ""
				mustOK(t, df267Read(l, "nquads", func(x *RDFQuad) error { q = string(x.append(nil)); return nil }))
				if r.IntN(2) == 0 {
					b.WriteString("D " + l)
					delete(now, q)
				} else {
					b.WriteString("A " + l)
					now[q] = true
				}
			}
			b.WriteString("TC .\n")
			for _, l := range all {
				if !now[l] {
					deleted++
				}
			}
			inserted = len(now) - len(all) + deleted
			p := must2(ReadRDFPatch(strings.NewReader(b.String())))
			p.IDs = true
			res, err := s.RDFApply(t.Context(), id, p)
			if errors.Is(err, errRecordsConflict) { // b1 to b6 may be other terms
				now = states[must2(s.RecordsRootAt(id, 0)).Gen]
				continue
			}
			mustOK(t, err)
			if res.Inserted != int64(inserted) || res.Deleted != int64(deleted) || res.Quads != uint64(len(now)) || res.Committed != (inserted+deleted > 0) {
				t.Fatalf("seed %d: %+v, not %d and %d of %d", seed, res, inserted, deleted, len(now))
			}
			if got := df267Lines(t, s, id, 0); !maps.Equal(got, now) {
				t.Fatalf("seed %d: after\n%s\n%v\nnot\n%v", seed, b.String(), got, now)
			}
			states[res.Root.Gen] = now
			df267Admit(t, s, id, 0)
		}
		// Terms are those that quads have.
		d := must2(s.RDFOpen(id, 0))
		terms := map[string]bool{}
		for l := range now {
			mustOK(t, df267Read(l, "nquads", func(q *RDFQuad) error {
				terms[q.S.String()], terms[q.O.String()] = true, true
				if q.G.Kind == rdfBlank {
					terms[q.G.String()] = true
				}
				return nil
			}))
		}
		show := must2(d.Show())
		names := must2(d.Graphs())
		for _, n := range names { // an empty graph with a blank name keeps the node
			if n.Kind == rdfBlank {
				terms[n.String()] = true
			}
		}
		if n := show.Terms["iri"] + show.Terms["blank"] + show.Terms["literal"]; n != int64(len(terms)) || show.Terms["graph"] != int64(len(names)) {
			t.Fatalf("%d terms, not %d; %+v", n, len(terms), show)
		}
		// Patterns are filters of the set.
		for range 20 {
			l := slices.Sorted(maps.Keys(now))
			if len(l) == 0 {
				break
			}
			var q RDFQuad
			mustOK(t, df267Read(l[r.IntN(len(l))], "nquads", func(x *RDFQuad) error { q = *x; return nil }))
			var p RDFPattern
			mask := r.IntN(16)
			for i, to := range []**RDFTerm{&p.S, &p.P, &p.O, &p.G} {
				if mask>>i&1 == 1 {
					*to = []*RDFTerm{&q.S, &q.P, &q.O, &q.G}[i]
				}
			}
			n := 0
			for _, l := range l {
				mustOK(t, df267Read(l, "nquads", func(x *RDFQuad) error {
					if (p.S == nil || *p.S == x.S) && (p.P == nil || *p.P == x.P) && (p.O == nil || *p.O == x.O) && (p.G == nil || *p.G == x.G) {
						n++
					}
					return nil
				}))
			}
			mustOK(t, d.Quads(t.Context(), p, func(x *RDFQuad) error {
				if n--; !now[string(x.append(nil))] {
					t.Errorf("%s is no quad", x.append(nil))
				}
				return nil
			}))
			if n != 0 {
				t.Fatalf("pattern %04b of %s: %d missing", mask, q.append(nil), n)
			}
		}
		d.Close()
		// A patch between any two generations makes one of the other.
		gens := slices.Sorted(maps.Keys(states))
		for range 6 {
			a, b := gens[r.IntN(len(gens))], gens[r.IntN(len(gens))]
			x, y := must2(s.RDFOpen(id, a)), must2(s.RDFOpen(id, b))
			var w bytes.Buffer
			gone, came, err := RDFDiff(t.Context(), x, y, &w)
			mustOK(t, err)
			x.Close()
			y.Close()
			fork := must2(s.GraphFork(id, a, "")).ID
			res := must2(s.RDFApply(t.Context(), fork, must2(ReadRDFPatch(&w))))
			if res.Inserted != came || res.Deleted != gone || res.Present+res.Absent != 0 || !maps.Equal(df267Lines(t, s, fork, 0), states[b]) {
				t.Fatalf("seed %d: %d to %d: %+v", seed, a, b, res)
			}
			df267Admit(t, s, fork, 0)
		}
	}
}

// What a set is: what comes again, in a load, in a patch, or after it had gone, changes nothing, and of several rows on one quad the last counts.
func TestDF267Set(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RDFCreate("")).ID
	doc := "<http://a> <http://p> <http://b> .\n<http://a> <http://p> <http://b> <http://g> .\n_:x <http://p> \"1\" _:x .\n"
	load := func(text string) *RDFResult {
		t.Helper()
		return must2(s.RDFLoad(t.Context(), id, strings.NewReader(text), RDFLoadOptions{Scope: "s"}))
	}
	load(doc)
	if r := load(doc); r.Committed || r.Inserted != 0 || r.Present != 3 || r.Root.Gen != 2 {
		t.Fatalf("again: %+v", r)
	}
	if r := load(doc + "<http://a> <http://p> <http://b> <http://h> .\n<http://a> <http://new> <http://b> .\n"); r.Inserted != 2 || r.Present != 3 || r.Quads != 5 {
		t.Fatalf("some of it: %+v", r)
	}
	df267Admit(t, s, id, 0)
	apply := func(rows string) *RDFResult {
		t.Helper()
		return must2(s.RDFApply(t.Context(), id, must2(ReadRDFPatch(strings.NewReader(rows)))))
	}
	q := "<http://a> <http://p> <http://b> ."
	if r := apply("D " + q + "\nA " + q); r.Committed || r.Present != 1 {
		t.Fatalf("gone and back in one patch: %+v", r)
	}
	if r := apply("A <http://z> <http://p> <http://b> .\nD <http://z> <http://p> <http://b> ."); r.Committed || r.Absent != 1 {
		t.Fatalf("come and gone in one patch: %+v", r)
	}
	apply("D " + q)
	apply("A " + q)
	x, y := must2(s.RDFOpen(id, 3)), must2(s.RDFOpen(id, 5))
	defer x.Close()
	defer y.Close()
	var w bytes.Buffer
	if gone, came, err := RDFDiff(t.Context(), x, y, &w); err != nil || gone+came != 0 || strings.Contains(w.String(), "\nD ") || must2(x.Canonical(t.Context(), io.Discard, 0)).SHA256 != must2(y.Canonical(t.Context(), io.Discard, 0)).SHA256 {
		t.Fatal(gone, came, err, w.String())
	}
}

// Two forks change one dataset, nodes of their own among it; patches bring both together, twice without harm, and nobody gives a number again that another one gave.
func TestDF267Forks(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RDFCreate("")).ID
	must2(s.RDFLoad(t.Context(), id, strings.NewReader("_:a <http://p> <http://x> .\n_:a <http://q> _:b _:b .\n<http://x> <http://p> \"1\" .\n"), RDFLoadOptions{}))
	fork := must2(s.GraphFork(id, 0, "")).ID
	apply := func(id, rows string, ids bool) *RDFResult {
		t.Helper()
		p := must2(ReadRDFPatch(strings.NewReader(rows)))
		p.IDs = ids
		return must2(s.RDFApply(t.Context(), id, p))
	}
	apply(fork, "D <http://x> <http://p> \"1\" .\nA _:new <http://p> <http://x> _:new .\nA <http://x> <http://r> _:new .", false)
	apply(id, "A _:own <http://p> \"2\" .", false)
	between := func(a, b string, ga, gb uint64) *RDFPatch {
		x, y := must2(s.RDFOpen(a, ga)), must2(s.RDFOpen(b, gb))
		defer x.Close()
		defer y.Close()
		var w bytes.Buffer
		if _, _, err := RDFDiff(t.Context(), x, y, &w); err != nil {
			t.Fatal(err)
		}
		return must2(ReadRDFPatch(&w))
	}
	p := between(id, fork, 2, 0)
	if res := must2(s.RDFApply(t.Context(), id, p)); res.Inserted != 2 || res.Deleted != 1 || res.Terms != 2 || res.TermsGone != 1 {
		t.Fatalf("%+v", res)
	}
	if res := must2(s.RDFApply(t.Context(), id, p)); res.Committed || res.Present != 2 || res.Absent != 1 {
		t.Fatalf("again: %+v", res)
	}
	must2(s.RDFApply(t.Context(), fork, between(id, id, 2, 0)))
	a, b := df267Lines(t, s, id, 0), df267Lines(t, s, fork, 0)
	if !maps.Equal(a, b) || len(a) != 5 {
		t.Fatalf("%v\n%v", a, b)
	}
	apply(id, "A _:n <http://p> \"3\" .", false)
	apply(fork, "A _:n <http://p> \"4\" .", false)
	must2(s.RDFApply(t.Context(), id, between(id, fork, 2, 0)))
	if l := df267Lines(t, s, id, 0); len(l) != 7 {
		t.Fatal(l)
	}
	df267Admit(t, s, id, 0)
	// A patch of a dataset that is no relation is refused, as is one between two such.
	other := must2(s.RDFCreate("")).ID
	must2(s.RDFLoad(t.Context(), other, strings.NewReader("_:a <http://p> <http://x> .\n"), RDFLoadOptions{}))
	if _, err := s.RDFApply(t.Context(), other, p); !errors.Is(err, errRecordsConflict) {
		t.Fatal(err)
	}
	x, y := must2(s.RDFOpen(id, 0)), must2(s.RDFOpen(other, 0))
	defer x.Close()
	defer y.Close()
	if _, _, err := RDFDiff(t.Context(), x, y, io.Discard); !errors.Is(err, errRecordsBase) {
		t.Fatal(err)
	}
	// Dropping a graph takes its quads, its name and what only they had.
	res := must2(s.RDFApply(t.Context(), other, &RDFPatch{Rows: []RDFChange{{RDFQuad: RDFQuad{RDFTerm{Kind: 'i', Value: "http://s"}, RDFTerm{Kind: 'i', Value: "http://p"}, RDFTerm{Kind: 'l', Value: "v"}, RDFTerm{Kind: 'i', Value: "http://g"}}}}}))
	if res = must2(s.RDFApply(t.Context(), other, &RDFPatch{Drop: []RDFTerm{{Kind: 'i', Value: "http://g"}}})); res.Deleted != 1 || res.TermsGone != 3 || res.Quads != 1 {
		t.Fatalf("%+v", res)
	}
	df267Admit(t, s, other, 0)
}

// What a graph may do and a dataset may not is refused; what is no dataset is not taken for one from elsewhere.
func TestDF267Admission(t *testing.T) {
	s := newTestStore(t)
	root := must2(s.RDFCreate("n"))
	id := root.ID
	if !slices.Contains(s.formatSnapshot().Features, rdfFeature) {
		t.Fatal("no feature")
	}
	long := "http://e/" + strings.Repeat("l", 1200)
	must2(s.RDFLoad(t.Context(), id, strings.NewReader("<http://a> <http://p> \"1\"@en <http://g> .\n<http://a> <http://p> _:b _:b .\n<http://a> <http://p> <"+long+"> .\n"), RDFLoadOptions{}))
	plain := `{"op":"insert","vertex":{"key":"http://z","labels":["iri"]}}`
	for what, err := range map[string]error{
		"a batch":     df260Err(s.GraphCommit(id, df260Batch(t, plain))),
		"a load":      df260Err(s.GraphLoad(t.Context(), id, GraphLines(strings.NewReader(`{"vertex":{"key":"http://z","labels":["iri"]}}`)), GraphLoadOptions{})),
		"transaction": df260Err(s.Transact(t.Context(), TransactionRequest{Version: transactionVersionAPI, Roots: []TransactionRoot{{Records: id, Expect: 2, Graph: df260Batch(t, plain)}}})),
		"a schema":    df260Err(s.GraphCommit(id, &GraphBatch{Evolve: &GraphEvolve{Labels: []GraphLabel{{Name: "x"}}}})),
	} {
		if !errors.Is(err, errRDFPlain) {
			t.Errorf("%s: %v", what, err)
		}
	}
	graph := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	for what, err := range map[string]error{"load": df260Err(s.RDFLoad(t.Context(), graph, strings.NewReader(""), RDFLoadOptions{})), "apply": df260Err(s.RDFApply(t.Context(), graph, &RDFPatch{})), "open": df260Err(s.RDFOpen(graph, 0))} {
		if !errors.Is(err, errNoRDF) {
			t.Errorf("%s: %v", what, err)
		}
	}
	g := must2(s.GraphOpen(id, 0))
	defer g.Close()
	vertex := func(id uint64, label uint32, key string, vals ...string) RecordOp {
		l := make([]TypedValue, 4)
		for i, v := range vals {
			if l[i] = (TypedValue{State: TypedMissing}); v != "-" {
				l[i] = TypedBytes(v)
				l[i].Size = int64(len(v))
			}
		}
		for i := len(vals); i < 4; i++ {
			l[i].State = TypedMissing
		}
		b, _, err := g.def.encode(0, []uint32{label}, key, l, nil)
		mustOK(t, err)
		return RecordOp{Op: "put", Key: gphVertexKey(id), Value: b}
	}
	find := func(key string) uint64 {
		v, ok, err := g.VertexByKey(key)
		if mustOK(t, err); !ok {
			t.Fatal(key)
		}
		return v
	}
	a := find("http://a")
	lit := find(`"` + rdfDigest(`"1"@en`))
	b := uint64(math.MaxUint64)
	mustOK(t, g.Vertices(GraphScan{Label: rdfIsBlank}, func(v *GraphVertex) error { b = v.ID; return nil }))
	named := find("@_:" + fmt.Sprint(b))
	for what, ops := range map[string][]RecordOp{
		"literal of another key":  {vertex(lit, 3, `"`+rdfDigest(`"1"@en`), "2", "-", "en")},
		"a tag in upper case":     {vertex(lit, 3, `"`+rdfDigest(`"1"@EN`), "1", "-", "EN"), {Op: "delete", Key: gphNameKey(0, `"`+rdfDigest(`"1"@en`))}, {Op: "put", Key: gphNameKey(0, `"`+rdfDigest(`"1"@EN`)), Value: gphAppendID(nil, lit)}},
		"xsd:string said":         {vertex(lit, 3, `"`+rdfDigest(`"1"^^<`+rdfXSD+`string>`), "1", rdfXSD+"string"), {Op: "delete", Key: gphNameKey(0, `"`+rdfDigest(`"1"@en`))}, {Op: "put", Key: gphNameKey(0, `"`+rdfDigest(`"1"^^<`+rdfXSD+`string>`)), Value: gphAppendID(nil, lit)}},
		"an IRI that is relative": {vertex(a, 1, "a b"), {Op: "delete", Key: gphNameKey(0, "http://a")}, {Op: "put", Key: gphNameKey(0, "a b"), Value: gphAppendID(nil, a)}},
		"an IRI with a text":      {vertex(a, 1, "http://a", "x")},
		"a blank node by a key":   {vertex(b, 2, "x"), {Op: "put", Key: gphNameKey(0, "x"), Value: gphAppendID(nil, b)}},
		"a graph of no node":      {vertex(named, 4, "@_:"+fmt.Sprint(a)), {Op: "delete", Key: gphNameKey(0, "@_:"+fmt.Sprint(b))}, {Op: "put", Key: gphNameKey(0, "@_:"+fmt.Sprint(a)), Value: gphAppendID(nil, named)}},
	} {
		if whole, against := df260Plant(t, s, id, "", ops...); !errors.Is(whole, errRecordsNode) || !errors.Is(against, errRecordsNode) || !strings.Contains(whole.Error(), "vertex") && !strings.Contains(whole.Error(), "graph has the name") {
			t.Errorf("%s: %v; %v", what, whole, against)
		}
	}
	edge := func(l gphLink, graph uint64) []RecordOp {
		v := TypedValue{State: TypedMissing}
		if graph != gphNoID {
			v = TypedUint(graph)
		}
		b, _, err := g.def.encode(1, nil, "", []TypedValue{v}, nil)
		mustOK(t, err)
		return []RecordOp{{Op: "put", Key: l.key(), Value: b}, {Op: "put", Key: l.in()}, {Op: "put", Key: gphPlaceKey(l.id), Value: l.ends()}}
	}
	for what, x := range map[string]struct {
		l     gphLink
		graph uint64
	}{"a quad twice": {gphLink{a, lit, 9, 1}, find("@http://g")}, "a graph that is a term": {gphLink{a, lit, 9, 1}, a}} {
		if whole, against := df260Plant(t, s, id, fmt.Sprintf("%s%d 10 %d %d", gphNote, g.st.next[0], g.st.n[0], g.st.n[1]+1), edge(x.l, x.graph)...); !errors.Is(whole, errRecordsNode) || !errors.Is(against, errRecordsNode) || !strings.Contains(whole.Error(), "edge 9") {
			t.Errorf("%s: %v; %v", what, whole, against)
		}
	}
	if whole, against := df260Plant(t, s, id, fmt.Sprintf("%s%d 10 %d %d", gphNote, g.st.next[0], g.st.n[0], g.st.n[1]+1), edge(gphLink{a, lit, 9, 1}, gphNoID)...); whole != nil || against != nil {
		t.Error("the same triple in the default graph:", whole, against)
	}
	for _, bad := range []string{"TX .\nA <http://a> <http://p> <http://b> .\n", "A <http://a> <http://p> <http://b> .\nH a <http://b> .\n", "PA x <http://b> .\n", "TC .\n", "A <http://a> .\n", "TX .\nTC .\nTX .\n", "A\n", "H blank \"x\" .\n"} {
		if _, err := ReadRDFPatch(strings.NewReader(bad)); err == nil {
			t.Errorf("%q is a patch", bad)
		}
	}
	if _, err := s.RDFApply(t.Context(), id, must2(ReadRDFPatch(strings.NewReader("D _:b <http://p> <http://b> .")))); !errors.Is(err, errRDF) {
		t.Error("a new node went:", err)
	}
	// More predicates than a graph has types, and a name that is too long for one.
	var many strings.Builder
	for i := range gphMaxLabels {
		fmt.Fprintf(&many, "<http://a> <http://many/%d> <http://a> .\n", i)
	}
	for _, doc := range []string{many.String(), "<http://a> <http://" + strings.Repeat("p", 300) + "> <http://a> ."} {
		if _, err := s.RDFLoad(t.Context(), id, strings.NewReader(doc), RDFLoadOptions{}); !errors.Is(err, errRDF) {
			t.Error(err)
		}
	}
	if r := must2(s.RecordsRootAt(id, 0)); r.Gen != 2 {
		t.Fatal("something was written:", r.Gen)
	}
	// Only on request is a line passed over, and then it is said.
	bad := "<http://a> <http://p> <http://{x}> .\n<http://a> <http://p> <http://ok> .\n<http://a> <http://p> \"\xff\" .\n<a> <b> <c> .\n"
	if _, err := s.RDFLoad(t.Context(), id, strings.NewReader(bad), RDFLoadOptions{}); !errors.Is(err, errRDFSyntax) {
		t.Error(err)
	}
	if r := must2(s.RDFLoad(t.Context(), id, strings.NewReader(bad), RDFLoadOptions{Skip: true})); r.Inserted != 1 || r.Skipped != 3 || len(r.First) != 3 || !strings.HasPrefix(r.First[1], "line 3: ") {
		t.Errorf("%+v", r)
	}
}

// ---- sheets ----------------------------------------------------------------------------------------------------------

const df267Sheet = `{"class":"http://c/Thing","columns":[{"name":"label","path":["http://p/label"],"type":"text","language":"en","many":"least"},{"name":"n","path":["http://p/n"],"type":"int64","bad":"null","many":"least"},
{"name":"made","path":["http://p/made"],"type":"timestamp","utc":true,"many":"least"},{"name":"deep","path":["http://p/part","http://p/part","http://p/label"],"type":"text","many":"least"}],
"vectors":[{"name":"v","type":"vector(float32,4)","of":["label","deep"]}]}`

func df267Def(t *testing.T, text string) *GraphSheet {
	t.Helper()
	d := &GraphSheet{}
	mustOK(t, exactJSON([]byte(text), d))
	return d
}

// rows of a sheet but for its vectors, as text by _id.
func df267Rows(t *testing.T, s *Store, id string) (rows map[uint64]string, vecs map[uint64][]byte) {
	t.Helper()
	x := must2(s.TypedOpen(id, 0))
	defer x.Close()
	rows, vecs = map[uint64]string{}, map[uint64][]byte{}
	for q := (TypedScan{}); ; {
		st := must2(x.Scan(q, func(r *TypedRow) error {
			k, n := r.Values[0].Num.lo, len(r.Values)
			for i, v := range r.Values[1 : n-1] {
				if v.State == TypedPresent {
					rows[k] += fmt.Sprintf("%d=%s%d;", i, v.B, v.Num.lo)
				} else {
					rows[k] += ";"
				}
			}
			if v := &r.Values[n-1]; v.State == TypedPresent {
				vecs[k] = bytes.Clone(v.B)
			}
			return nil
		}))
		if q.After = st.Next; st.Next == "" {
			break
		}
	}
	return rows, vecs
}

// df267Want makes the rows of df267Sheet from the lines of a dataset.
func df267Want(t *testing.T, lines map[string]bool) map[string]string {
	t.Helper()
	out := map[[2]string][]RDFTerm{}
	things := map[string]bool{}
	for l := range lines {
		mustOK(t, df267Read(l, "nquads", func(q *RDFQuad) error {
			k := [2]string{q.S.String(), q.P.Value}
			if out[k] = append(out[k], q.O); q.P.Value == rdfSyntax+"type" && q.O.Value == "http://c/Thing" {
				things[q.S.String()] = true
			}
			return nil
		}))
	}
	label := func(s string) (best string) {
		for _, o := range out[[2]string{s, "http://p/label"}] {
			if o.Lang == "en" && (best == "" || o.Value < best) {
				best = o.Value
			}
		}
		return best
	}
	rows := map[string]string{}
	for s := range things {
		cell := func(i int, v string, n uint64, ok bool) string {
			if !ok {
				return ";"
			}
			return fmt.Sprintf("%d=%s%d;", i, v, n)
		}
		name := strings.Trim(s, "<>")
		l := label(s)
		least, ok := int64(math.MaxInt64), false
		for _, o := range out[[2]string{s, "http://p/n"}] {
			var n int64
			if _, err := fmt.Sscan(o.Value, &n); err == nil && o.Type == rdfXSD+"integer" {
				least, ok = min(least, n), true
			}
		}
		deep := ""
		for _, a := range out[[2]string{s, "http://p/part"}] {
			for _, b := range out[[2]string{a.String(), "http://p/part"}] {
				if x := label(b.String()); x != "" && (deep == "" || x < deep) {
					deep = x
				}
			}
		}
		rows[s] = cell(0, name, 0, true) + cell(1, l, 0, l != "") + cell(2, "", uint64(least), ok) + ";" + cell(4, deep, 0, deep != "")
	}
	return rows
}

// A sheet that follows its dataset through random patches, alone or in one decision, has the rows that the lines give, and no vector of a text that changed.
func TestDF267Sheets(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(3, 267))
	id := must2(s.RDFCreate("")).ID
	quad := func() string {
		node := func() string {
			if k := r.IntN(14); k > 10 {
				return fmt.Sprintf("_:n%d", k)
			} else {
				return fmt.Sprintf("<http://e/%d>", k)
			}
		}
		g := []string{"", "", "<http://g> "}[r.IntN(3)]
		switch r.IntN(6) {
		case 0:
			return node() + " <" + rdfSyntax + "type> <http://c/" + []string{"Thing", "Thing", "Other"}[r.IntN(3)] + "> " + g + ".\n"
		case 1:
			return fmt.Sprintf("%s <http://p/label> \"w%d\"@%s %s.\n", node(), r.IntN(30), []string{"en", "EN", "de"}[r.IntN(3)], g)
		case 2:
			return fmt.Sprintf("%s <http://p/n> \"%s\"^^<%s%s> %s.\n", node(), []string{"7", "-3", "+12", "x", "99999999999999999999"}[r.IntN(5)], rdfXSD, []string{"integer", "string"}[r.IntN(2)], g)
		default:
			return node() + " <http://p/part> " + node() + " " + g + ".\n"
		}
	}
	var doc strings.Builder
	for range 70 {
		doc.WriteString(quad())
	}
	must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), RDFLoadOptions{Scope: "x"}))
	sheet := must2(s.GraphSheetCreate(t.Context(), id, 0, df267Def(t, df267Sheet))).Records
	check := func(what string) {
		t.Helper()
		want := df267Want(t, df267Lines(t, s, id, 0))
		rows, _ := df267Rows(t, s, sheet)
		d := must2(s.RDFOpen(id, 0))
		defer d.Close()
		got := map[string]string{}
		ids := slices.Collect(maps.Keys(rows))
		mustOK(t, d.resolve(ids))
		for _, k := range ids {
			x := d.terms[k]
			got[x.String()] = rows[k]
		}
		if !maps.Equal(got, want) {
			t.Fatalf("%s:\n%v\nnot\n%v", what, got, want)
		}
		b, _, ok := sheetOf(must2(s.RecordsRootAt(sheet, 0)).Note)
		if head := must2(s.RecordsRootAt(id, 0)); !ok || b.Generation != head.Gen || b.Commitment != fmt.Sprintf("%x", head.commit) {
			t.Fatalf("%s: bound to %+v", what, b)
		}
	}
	check("made")
	vectorsOf := func(gen uint64) (n int64) {
		x := must2(s.TypedOpen(sheet, gen))
		defer x.Close()
		var w bytes.Buffer
		n = must2(x.GraphSheetPending(t.Context(), "v", &w))
		vecs := make([]byte, 16*n)
		for i := range n {
			binary.LittleEndian.PutUint32(vecs[16*i:], math.Float32bits(float32(i+1)))
		}
		set, passed, _, err := s.GraphSheetVectors(t.Context(), sheet, SheetVectors{"v", x.rd.root.Gen}, bytes.NewReader(vecs))
		if mustOK(t, err); set+passed != n {
			t.Fatal(set, passed, n)
		}
		return set
	}
	if vectorsOf(0) == 0 {
		t.Fatal("no vectors")
	}
	check("with vectors")
	cleared := int64(0)
	for i := range 30 {
		lines := slices.Sorted(maps.Keys(df267Lines(t, s, id, 0)))
		var p strings.Builder
		for range 1 + r.IntN(3) {
			if r.IntN(2) == 0 {
				p.WriteString("D " + lines[r.IntN(len(lines))])
			} else {
				p.WriteString("A " + strings.ReplaceAll(quad(), "_:n", "_:b10")) // nodes of any kind are new, or other terms
			}
		}
		patch := must2(ReadRDFPatch(strings.NewReader(p.String())))
		patch.IDs = true
		before, had := df267Rows(t, s, sheet)
		var with []string
		if i%2 == 0 {
			with = []string{sheet}
		}
		_, err := s.RDFApplyWith(t.Context(), id, patch, with)
		if errors.Is(err, errRecordsConflict) {
			continue
		}
		mustOK(t, err)
		if with == nil {
			did := must2(s.GraphSheetRefresh(t.Context(), sheet, 0))
			cleared += did.Cleared
		}
		check(fmt.Sprint("patch ", i, "\n", p.String()))
		rows, vecs := df267Rows(t, s, sheet)
		for k, v := range had {
			f := func(m map[uint64]string) string {
				l := strings.SplitAfter(m[k], ";")
				if len(l) < 5 {
					return "none"
				}
				return l[1] + l[4]
			}
			if same := f(before) == f(rows); same != bytes.Equal(vecs[k], v) {
				t.Fatalf("patch %d: row %d %q to %q, its vector %x to %x", i, k, before[k], rows[k], v, vecs[k])
			}
		}
		if i%5 == 4 {
			vectorsOf(0)
		}
	}
	if cleared == 0 {
		t.Fatal("no vector was cleared")
	}
	// Vectors of an older generation come only where nothing changed since; a label of another language is none.
	old := must2(s.RDFApplyWith(t.Context(), id, must2(ReadRDFPatch(strings.NewReader("A <http://v/1> <"+rdfSyntax+"type> <http://c/Thing> .\nA <http://v/1> <http://p/label> \"a\"@en .\nA <http://v/2> <"+rdfSyntax+"type> <http://c/Thing> .\nA <http://v/2> <http://p/label> \"b\"@en .\nA <http://v/3> <"+rdfSyntax+"type> <http://c/Thing> .\nA <http://v/3> <http://p/label> \"c\"@de ."))), []string{sheet}))
	gen := must2(s.RecordsRootAt(sheet, 0)).Gen
	check("before the vectors")
	at := must2(s.TypedOpen(sheet, gen))
	pend := must2(at.GraphSheetPending(t.Context(), "v", io.Discard))
	at.Close()
	must2(s.RDFApplyWith(t.Context(), id, must2(ReadRDFPatch(strings.NewReader("D <http://v/1> <http://p/label> \"a\"@en .\nA <http://v/1> <http://p/label> \"other\"@en ."))), []string{sheet}))
	set, passed, _, err := s.GraphSheetVectors(t.Context(), sheet, SheetVectors{"v", gen}, bytes.NewReader(bytes.Repeat([]byte{0, 0, 128, 63}, int(4*pend))))
	if mustOK(t, err); passed != 1 || set != pend-1 || pend < 2 || !old.Committed {
		t.Fatal(pend, set, passed)
	}
	_, vecs := df267Rows(t, s, sheet)
	for k, want := range map[string]bool{"http://v/1": false, "http://v/2": true, "http://v/3": false} {
		g := must2(s.GraphOpen(id, 0))
		v, _, err := g.VertexByKey(k)
		if mustOK(t, err); (vecs[v] != nil) != want {
			t.Errorf("%s: vector %x", k, vecs[v])
		}
		g.Close()
	}
	// The generation that a sheet is of may be gone: all is read again.
	must2(s.RDFApply(t.Context(), id, must2(ReadRDFPatch(strings.NewReader("A <http://e/new> <"+rdfSyntax+"type> <http://c/Thing> .")))))
	must2(s.RecordsRetain(id, 1))
	if did := must2(s.GraphSheetRefresh(t.Context(), sheet, 0)); !did.Whole || did.Inserted != 1 || did.Updated+did.Deleted != 0 {
		t.Fatalf("%+v", did)
	}
	check("whole")
	if did := must2(s.GraphSheetRefresh(t.Context(), sheet, 0)); did.Committed {
		t.Fatalf("%+v", did)
	}
	// A graph with properties has sheets too, which a transaction takes along.
	graph := must2(s.GraphCreate(df260Schema(t, df260SchemaText), "")).ID
	df260Do(t, s, graph, `{"op":"insert","vertex":{"key":"a","labels":["A"],"properties":{"n":1,"s":"x"}}}`, `{"op":"insert","vertex":{"key":"b","labels":["B"],"properties":{"s":"y"}}}`, `{"op":"insert","edge":{"type":"und","from":"b","to":"a"}}`)
	side := must2(s.GraphSheetCreate(t.Context(), graph, 0, df267Def(t, `{"label":"A","columns":[{"name":"n","property":"n","type":"int64"},{"name":"other","path":["und"],"property":"s","type":"text"}]}`))).Records
	must2(s.Transact(t.Context(), TransactionRequest{Version: transactionVersionAPI, Roots: []TransactionRoot{{Records: graph, Expect: 2, Indexes: []string{side}, Graph: df260Batch(t, `{"op":"update","vertex":{"key":"b","properties":{"s":"z"}}}`, `{"op":"insert","vertex":{"labels":["A"]}}`)}}}))
	y := must2(s.TypedOpen(side, 0))
	defer y.Close()
	var got []string
	must2(y.Scan(TypedScan{}, func(r *TypedRow) error {
		got = append(got, fmt.Sprintf("%d %s %d %s", r.Values[0].Num.lo, r.Values[1].B, r.Values[2].Num.lo, r.Values[3].B))
		return nil
	}))
	if b, _, _ := sheetOf(y.rd.root.Note); !slices.Equal(got, []string{"0 a 1 z", "2  0 "}) || b.Generation != 3 {
		t.Fatal(got, b)
	}
	for _, bad := range []string{`{"label":"A","columns":[{"name":"_id","property":"n","type":"int64"}]}`, `{"label":"A","columns":[{"name":"n","property":"n","type":"text"}]}`, `{"label":"Z","columns":[]}`, `{"class":"http://c/T","columns":[]}`, `{"label":"A","columns":[{"name":"n","path":["no"],"property":"n","type":"int64"}]}`,
		`{"label":"A","columns":[{"name":"n","property":"n","type":"int64"}],"vectors":[{"name":"v","type":"vector(float32,4)","of":["m"]}]}`} {
		if _, err := s.GraphSheetCreate(t.Context(), graph, 0, df267Def(t, bad)); !errors.Is(err, errGraph) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

// What a literal is in a column, by its datatype.
func TestDF267Values(t *testing.T) {
	typ := func(s string) (x TypedType) { mustOK(t, json.Unmarshal([]byte(`"`+s+`"`), &x)); return x }
	for _, c := range [][4]string{{"007", "integer", "int64", "7"}, {"-0", "integer", "int64", "0"}, {" 12 ", "int", "int32", "12"}, {"12", "", "int64", "!"}, {"1.0", "decimal", "int64", "!"}, {"1.", "integer", "int64", "!"}, {"2147483648", "integer", "int32", "!"}, {"-1", "integer", "uint64", "!"},
		{"1.50", "decimal", "decimal(5,2)", `"1.50"`}, {".5", "decimal", "decimal(5,2)", `"0.50"`}, {"1.005", "decimal", "decimal(5,2)", "!"}, {"3", "integer", "decimal(5,2)", `"3.00"`}, {"1e3", "decimal", "decimal(9,2)", "!"},
		{"1e3", "double", "float64", "1000.0"}, {"INF", "double", "float64", `"Infinity"`}, {"inf", "double", "float64", "!"}, {"0x1p3", "double", "float64", "!"}, {"1", "integer", "float64", "!"}, {"1", "boolean", "bool", "true"}, {"TRUE", "boolean", "bool", "!"},
		{"2024-02-29", "date", "timestamp", "!"}, {"2024-02-29Z", "date", "timestamp", `"2024-02-29T00:00:00Z"`}, {"2024-02-29T10:00:00.5+02:00", "dateTime", "timestamp", `"2024-02-29T08:00:00.5Z"`}, {"2024-02-30T10:00:00Z", "dateTime", "timestamp", "!"}, {"2024", "gYear", "timestamp", "!"}, {"x", "string", "text", `"x"`}} {
		l := RDFTerm{Kind: rdfLiteral, Value: c[0], Type: rdfXSD + c[1]}
		if c[1] == "" {
			l.Type = ""
		}
		v, err := rdfValue(&l, typ(c[2]), false)
		got := "!"
		if err == nil {
			mustOK(t, typ(c[2]).holds(&v))
			got = string(typ(c[2]).appendJSON(nil, &v))
		}
		if got != c[3] {
			t.Errorf("%q as %s in %s: %s (%v), not %s", c[0], c[1], c[2], got, err, c[3])
		}
	}
}

// ---- patterns and vectors ------------------------------------------------------------------------------------------------

func df267Ask(t *testing.T, s *Store, req *SQLRequest) (rows [][]any, head *SQLHead, stats string, err error) {
	t.Helper()
	req.Version = sqlVersion
	end, err := s.SQL(t.Context(), req, func(h *SQLHead) error { head = h; return nil }, func(b []byte) error {
		var r []any
		rows = append(rows, r)
		return json.Unmarshal(b, &rows[len(rows)-1])
	})
	if end != nil {
		stats = string(end.Stats)
	}
	return rows, head, stats, err
}

// The nearest among what a pattern of the dataset selects: against all distances, exactly and with an index; filters hold whatever is approximate; generations that do not belong together are refused.
func TestDF267Nearest(t *testing.T) {
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(5, 267))
	id := must2(s.RDFCreate("")).ID
	const n, dim = 3000, 8
	var doc strings.Builder
	kind := make([]int, n)
	for i := range n {
		kind[i] = r.IntN(40)
		fmt.Fprintf(&doc, "<http://e/%d> <%stype> <http://c/Thing> .\n<http://e/%d> <http://p/label> \"thing %d\"@en .\n<http://e/%d> <http://p/kind> <http://k/%d> .\n", i, rdfSyntax, i, i, i, kind[i])
	}
	for k := 1; k < 40; k++ {
		fmt.Fprintf(&doc, "<http://k/%d> <http://p/broader> <http://k/%d> .\n", k, k/2)
	}
	must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), RDFLoadOptions{}))
	sheet := must2(s.GraphSheetCreate(t.Context(), id, 0, df267Def(t, strings.ReplaceAll(`{"class":"http://c/Thing","columns":[{"name":"label","path":["http://p/label"],"type":"text"}],"vectors":[{"name":"v","type":"vector(float32,DIM)","of":["label"]}]}`, "DIM", fmt.Sprint(dim))))).Records
	var raw []byte
	vecs := map[string][]float32{} // by IRI
	var names []string
	x := must2(s.TypedOpen(sheet, 0))
	must2(x.Scan(TypedScan{}, func(y *TypedRow) error { names = append(names, string(y.Values[1].B)); return nil }))
	x.Close()
	for _, k := range names {
		for range dim {
			f := float32(r.NormFloat64())
			vecs[k] = append(vecs[k], f)
			raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(f))
		}
	}
	must2(s.RecordsRootAt(sheet, 1))
	if set, _, _, err := s.GraphSheetVectors(t.Context(), sheet, SheetVectors{"v", 1}, bytes.NewReader(raw)); err != nil || set != n {
		t.Fatal(set, err)
	}
	from := map[string]SQLFrom{"g": {Records: id}, "s": {Records: sheet}}
	below := func(top int) map[int]bool { // kinds whose broader ones lead to top
		m := map[int]bool{top: true}
		for k := 1; k < 40; k++ {
			for at := k; ; at /= 2 {
				if at == top {
					m[k] = true
				}
				if at == 0 {
					break
				}
			}
		}
		return m
	}
	ask := func(top, k int, more string) (got []string, dist []float64, want []string, stats string) {
		t.Helper()
		q := make([]float32, dim)
		for i := range q {
			q[i] = float32(r.NormFloat64())
		}
		param := must2(json.Marshal(string(must2(json.Marshal(q)))))
		text := `SELECT n.rank, x.iri, n.distance, x.hops FROM NEAREST (s BY v TO $1 METRIC L2SQ LIMIT ` + fmt.Sprint(k) + more + ` BOUND TO g AMONG (SELECT id FROM GRAPH_TABLE (g MATCH (a IS iri)-[IS "http://p/kind"]->(b)-[IS "http://p/broader"]->*(c WHERE c._key = 'http://k/` + fmt.Sprint(top) + `') COLUMNS (a._id AS id)))) AS n
JOIN GRAPH_TABLE (g MATCH (a IS iri)-[IS "http://p/kind"]->(b), p = ANY SHORTEST (b)-[IS "http://p/broader"]->*(c WHERE c._key = 'http://k/` + fmt.Sprint(top) + `') COLUMNS (a._id AS id, a._key AS iri, path_length(p) AS hops)) AS x ON x.id = n._id ORDER BY n.rank`
		text = strings.ReplaceAll(text, "]->*(c", "]->{0,6}(c")
		rows, _, stats, err := df267Ask(t, s, &SQLRequest{SQL: text, Params: []json.RawMessage{param}, From: from})
		mustOK(t, err)
		in := below(top)
		type hit struct {
			d   float64
			iri string
		}
		var all []hit
		for i := range n {
			if iri := fmt.Sprintf("http://e/%d", i); in[kind[i]] {
				d := 0.0
				for j, v := range vecs[iri] {
					e := float64(v) - float64(q[j])
					d += e * e
				}
				all = append(all, hit{d, iri})
			}
		}
		slices.SortFunc(all, func(a, b hit) int { return df267Cmp(a.d, b.d) })
		for i := range min(k, len(all)) {
			want = append(want, all[i].iri)
		}
		for i, y := range rows {
			if y[0].(float64) != float64(i+1) {
				t.Fatal("ranks:", rows)
			}
			iri := y[1].(string)
			var e int
			fmt.Sscanf(iri, "http://e/%d", &e)
			if !in[kind[e]] {
				t.Fatalf("%s is of kind %d, which is not below %d", iri, kind[e], top)
			}
			got, dist = append(got, iri), append(dist, y[2].(float64))
		}
		for i := range got {
			at := slices.IndexFunc(all, func(h hit) bool { return h.iri == got[i] })
			if math.Abs(all[at].d-dist[i]) > 1e-9*all[at].d {
				t.Fatalf("distance of %s: %v, not %v", got[i], dist[i], all[at].d)
			}
		}
		return got, dist, want, stats
	}
	for _, top := range []int{0, 1, 2, 5, 30} {
		for _, k := range []int{1, 10, 50} {
			if got, _, want, stats := ask(top, k, ""); !slices.Equal(got, want) || !strings.Contains(stats, "complete (exact)") {
				t.Fatalf("below %d, %d: %v, not %v; %s", top, k, got, want, stats)
			}
		}
	}
	// An index leads, and the filter stays what it is.
	must2(s.AnnCreate(df267Ann(sheet), AnnRefreshOptions{}))
	was := []int64{nearExact, nearNodePrice, nearLinkPrice}
	usual := func() { nearExact, nearNodePrice, nearLinkPrice = was[0], was[1], was[2] }
	defer usual()
	nearExact, nearNodePrice, nearLinkPrice = 1, 0, 0 // so few rows are not worth a walk
	found, all, walked := 0, 0, false
	for i := range 30 {
		got, _, want, stats := ask(i%3, 10, " APPROXIMATE EFFORT 64")
		walked = walked || strings.Contains(stats, "approximate (walk)")
		for _, x := range want {
			all++
			found += b2i(slices.Contains(got, x))
		}
		if len(got) != 10 {
			t.Fatal(len(got), "rows")
		}
	}
	if !walked || found*100 < 90*all {
		t.Fatalf("walked %v, %d of %d", walked, found, all)
	}
	usual()
	one := func(text string) ([][]any, error) {
		rows, _, _, err := df267Ask(t, s, &SQLRequest{SQL: text, From: from})
		return rows, err
	}
	zero := "'[" + strings.TrimSuffix(strings.Repeat("0,", dim), ",") + "]'"
	first := must2(one("SELECT MIN(_id) FROM s"))[0][0].(float64)
	if rows := must2(one(fmt.Sprintf("SELECT _id, distance FROM NEAREST (s BY v TO ROW %.0f METRIC COSINE LIMIT 3)", first))); len(rows) != 3 || rows[0][0].(float64) != first || math.Abs(rows[0][1].(float64)) > 1e-9 {
		t.Fatal(rows)
	}
	if rows := must2(one("SELECT _id FROM NEAREST (s BY v TO " + zero + " LIMIT 3 AMONG (SELECT 1 WHERE 1 = 0))")); len(rows) != 0 {
		t.Fatal(rows)
	}
	if rows := must2(one(fmt.Sprintf("SELECT _id FROM NEAREST (s BY v TO %s LIMIT 3 AMONG (SELECT _id FROM s WHERE _id = %.0f UNION ALL SELECT %.0f UNION ALL SELECT 999999 UNION ALL SELECT NULLIF(_id, _id) FROM s WHERE _id = %.0f))", zero, first, first, first))); len(rows) != 1 {
		t.Fatal(rows)
	}
	for text, want := range map[string]error{
		"SELECT * FROM NEAREST (s BY label TO " + zero + " LIMIT 3)":                             errSQL,
		"SELECT * FROM NEAREST (s BY v TO '[1,2]' LIMIT 3)":                                      errQuery,
		"SELECT * FROM NEAREST (s BY v TO " + zero + ")":                                         errSQL,
		"SELECT * FROM NEAREST (s BY v TO " + zero + " METRIC HAMMING LIMIT 3)":                  errSQL,
		"SELECT * FROM NEAREST (s BY v TO " + zero + " LIMIT 3 AMONG (SELECT _id, _key FROM s))": errSQL,
		"SELECT * FROM NEAREST (s BY v TO " + zero + " LIMIT 3 AMONG (SELECT -1))":               errSQLValue,
		"SELECT * FROM NEAREST (s BY v TO ROW 999999 LIMIT 3)":                                   errSQLValue,
		"SELECT * FROM s, NEAREST (s BY v TO " + zero + " LIMIT 3 AMONG (SELECT s._id)) AS n":    errSQL,
		"SELECT * FROM NEAREST (g BY v TO " + zero + " LIMIT 3)":                                 errQuery,
		"SELECT * FROM NEAREST (s FOR SYSTEM_VERSION AS OF 9 BY v TO " + zero + " LIMIT 3)":      errNoSuchRecords,
	} {
		if _, err := one(text); !errors.Is(err, want) {
			t.Errorf("%s: %v", text, err)
		}
	}
	// The dataset goes on alone: bound queries are refused, and answered again where both are of one generation.
	must2(s.RDFApply(t.Context(), id, must2(ReadRDFPatch(strings.NewReader("D <http://e/1> <http://p/label> \"thing 1\"@en .\nA <http://e/1> <http://p/label> \"another\"@en .")))))
	bound := "SELECT _id FROM NEAREST (s BY v TO " + zero + " LIMIT 3000 BOUND TO g%s)"
	if _, err := one(fmt.Sprintf(bound, "")); !errors.Is(err, errSQLCut) {
		t.Fatal(err)
	}
	if rows := must2(one(fmt.Sprintf(bound, " FOR SYSTEM_VERSION AS OF 2"))); len(rows) != n {
		t.Fatal(len(rows))
	}
	must2(s.GraphSheetRefresh(t.Context(), sheet, 0))
	if rows := must2(one(fmt.Sprintf(bound, ""))); len(rows) != n-1 { // the vector of the text before is gone
		t.Fatal(len(rows))
	}
}

func df267Ann(sheet string) VectorIndexDef {
	return VectorIndexDef{Source: sheet, Field: IndexField{Path: "v"}, Metric: "l2sq"}
}

func df267Cmp(a, b float64) int {
	if a < b {
		return -1
	}
	return b2i(a > b)
}

// ---- life ---------------------------------------------------------------------------------------------------------------------

// Archives carry a dataset with its sheet and the sheet's index, and another store answers the same; a dataset brought back gives no number twice; a cut leaves dataset and sheet as they were, both.
func TestDF267Lifecycle(t *testing.T) {
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id := must2(s.RDFCreate("")).ID
	var doc strings.Builder
	for i := range 40 {
		fmt.Fprintf(&doc, "_:n%d <%stype> <http://c/Thing> .\n_:n%d <http://p/label> \"l%d\"@en <http://g> .\n", i, rdfSyntax, i, i)
	}
	must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), RDFLoadOptions{}))
	sheet := must2(s.GraphSheetCreate(t.Context(), id, 0, df267Def(t, df267Sheet))).Records
	raw := make([]byte, 40*16)
	for i := range 40 {
		binary.LittleEndian.PutUint32(raw[16*i:], math.Float32bits(float32(i)))
	}
	_, _, _, err := s.GraphSheetVectors(t.Context(), sheet, SheetVectors{"v", 1}, bytes.NewReader(raw))
	mustOK(t, err)
	def := df267Ann(sheet)
	index := must2(s.AnnCreate(def, AnnRefreshOptions{})).Root.ID
	lines := df267Lines(t, s, id, 0)
	rows, _ := df267Rows(t, s, sheet)
	patch := func() *RDFPatch {
		return must2(ReadRDFPatch(strings.NewReader("A <http://e/new> <" + rdfSyntax + "type> <http://c/Thing> .\nA <http://e/new> <http://p/label> \"" + strings.Repeat("z", 20000) + "\"@en .")))
	}
	cut := errors.New("cut off")
	cutAt := func(at string) {
		t.Helper()
		func() {
			defer func() {
				if x := recover(); x != cut {
					t.Fatalf("%s: recovered %v", at, x)
				}
			}()
			withTestHook(t, func(p string) {
				if p == at {
					panic(cut)
				}
			})
			s.RDFApplyWith(t.Context(), id, patch(), []string{sheet})
		}()
		testHook = nil
		s.Close()
		must2(gcCollect(dir, true))
		s = must2(OpenStore(dir))
	}
	cutAt(hookRootTxnStaged)
	if now, _ := df267Rows(t, s, sheet); !maps.Equal(df267Lines(t, s, id, 0), lines) || !maps.Equal(now, rows) {
		t.Fatal("the cut left something")
	}
	x := must2(s.GraphArchive(t.Context(), id, 0, false))
	kinds := map[string]string{}
	for _, y := range x.Indexes {
		kinds[y.Kind] = y.ID
	}
	if !maps.Equal(kinds, map[string]string{"sheet": sheet, "vectors": index}) || len(x.LeftOut) != 0 {
		t.Fatalf("%+v", x)
	}
	roots := []archiveRoot{}
	for _, r := range x.Roots {
		roots = append(roots, archiveRoot{Kind: "records", ID: r.ID, Generation: r.Generation})
	}
	for _, r := range x.Indexes {
		roots = append(roots, archiveRoot{Kind: "records", ID: r.ID, Generation: r.Generation})
	}
	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, roots, f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	o := must2(OpenStore(d))
	defer o.Close()
	if !slices.Contains(o.formatSnapshot().Features, rdfFeature) || !maps.Equal(df267Lines(t, o, id, 0), lines) {
		t.Fatal("the archive has another dataset")
	}
	text := `SELECT _key, distance FROM NEAREST (s BY v TO '[3.2,0,0,0]' LIMIT 3 APPROXIMATE BOUND TO g) JOIN s USING (_id) ORDER BY rank`
	from := map[string]SQLFrom{"g": {Records: id}, "s": {Records: sheet}}
	a, _, _, err := df267Ask(t, s, &SQLRequest{SQL: text, From: from})
	mustOK(t, err)
	b, _, _, err := df267Ask(t, o, &SQLRequest{SQL: text, From: from})
	if mustOK(t, err); len(a) != 3 || fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatal(a, b)
	}
	// Without the index the rows answer the same.
	mustOK(t, o.RecordsDelete(index))
	if b, _, _, err = df267Ask(t, o, &SQLRequest{SQL: text, From: from}); err != nil || fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatal(b, err)
	}
	// Once it is decided both go on, whatever happens then. And back.
	cutAt(hookRootTxnDecided)
	if now, _ := df267Rows(t, s, sheet); len(now) != 41 || len(df267Lines(t, s, id, 0)) != len(lines)+2 {
		t.Fatal(len(now))
	}
	must2(s.recordsOp(t.Context(), "POST revert", "id="+id+"&gen=2", nil))
	if !maps.Equal(df267Lines(t, s, id, 0), lines) {
		t.Fatal("not brought back")
	}
	before := must2(s.RecordsRootAt(id, 0)).Note
	again := must2(s.RDFApply(t.Context(), id, must2(ReadRDFPatch(strings.NewReader("A _:x <http://p> _:x ."))))) // a new node
	for l := range df267Lines(t, s, id, 0) {
		if strings.Contains(l, "<http://p> ") {
			var n uint64
			if fmt.Sscanf(l, "_:b%d", &n); n <= 42 {
				t.Fatal(l, before, again.Root.Note)
			}
		}
	}
	must2(s.GraphSheetRefresh(t.Context(), sheet, 0))
	if now, _ := df267Rows(t, s, sheet); !maps.Equal(now, rows) {
		t.Fatal("the sheet of what was brought back is another")
	}
	s.Close()
	must2(gcCollect(dir, true))
	s = must2(OpenStore(dir))
	defer s.Close()
	if v := must2(s.Verify(true)); !v.OK() || v.UnreachableChunks != 0 {
		t.Fatalf("verify: %d unreachable, %+v", v.UnreachableChunks, v.Issues)
	}
	df267Admit(t, s, id, 0)
}

// Over HTTP, for owners, and by command.
func TestDF267Server(t *testing.T) {
	s := newTestStore(t)
	cfg := df145Serve(t, s)
	df231Owner(t, s, "one")
	df231Owner(t, s, "two")
	call := func(c syncClientConfig, method, op string, q url.Values, body string, want int) []byte {
		t.Helper()
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+op+"?"+q.Encode(), []byte(body), nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: %d %s", method, op, resp.StatusCode, data)
		}
		return data
	}
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	var root RecordsRoot
	mustOK(t, json.Unmarshal(call(a, "POST", "rdf/create", nil, "", 200), &root))
	on := func(l ...string) url.Values {
		q := url.Values{"id": {root.ID}}
		for i := 0; i < len(l); i += 2 {
			q.Set(l[i], l[i+1])
		}
		return q
	}
	doc := "<http://a> <" + rdfSyntax + "type> <http://c/Thing> .\n<http://a> <http://p/label> \"x\"@en <http://g> .\n"
	call(a, "POST", "rdf/load", on(), doc, 200)
	call(a, "POST", "rdf/load", on(), "<a> <b> <c> .", 400)
	call(a, "POST", "rdf/load", on(), "<http://a> <http://p> <<( <http://a> <http://p> <http://b> )>> .", 501)
	call(a, "POST", "graph/batch", on(), `{"ops":[{"op":"insert","vertex":{"labels":["blank"]}}]}`, 409)
	if got := string(call(a, "GET", "rdf/export", on("s", "http://a", "g", "http://g"), "", 200)); got != "<http://a> <http://p/label> \"x\"@en <http://g> .\n" {
		t.Fatal(got)
	}
	call(a, "GET", "rdf/export", on("format", "ntriples"), "", 400)
	if got := string(call(a, "GET", "rdf/export", on("format", "ntriples", "g", "default"), "", 200)); !strings.HasPrefix(got, "<http://a> <"+rdfSyntax) || strings.Count(got, "\n") != 1 {
		t.Fatal(got)
	}
	var did GraphSheetDid
	mustOK(t, json.Unmarshal(call(a, "POST", "graph/sheet", on(), df267Sheet, 200), &did))
	if s.ownerOf("records", did.Records).rec.Name != "one" || did.Inserted != 1 {
		t.Fatalf("%+v", did)
	}
	call(a, "POST", "rdf/apply", on("with", did.Records), "TX .\nA <http://b> <"+rdfSyntax+"type> <http://c/Thing> .\nTC .", 200)
	pending := url.Values{"id": {did.Records}, "field": {"v"}}
	if got := string(call(a, "GET", "graph/pending", pending, "", 200)); got != `{"_id":0,"label":"x","deep":null}`+"\n" {
		t.Fatal(got)
	}
	call(a, "GET", "graph/pending", on("field", "v"), "", 400)
	pending.Set("gen", "2")
	call(a, "POST", "graph/vectors", pending, strings.Repeat("\x00\x00\x80\x3f", 4), 200)
	call(a, "POST", "graph/vectors", pending, "1", 400)
	call(a, "POST", "graph/refresh", url.Values{"id": {did.Records}}, "", 200)
	call(a, "GET", "rdf/diff", on("gen", "2"), "", 200)
	call(a, "GET", "rdf/digest", on(), "", 200)
	if got := string(call(a, "GET", "rdf/graphs", on(), "", 200)); got != `["\u003chttp://g\u003e"]` && strings.TrimSpace(got) != `["<http://g>"]` {
		t.Fatal(got)
	}
	call(a, "POST", "rdf/drop", on("g", "http://g"), "", 200)
	call(a, "POST", "rdf/drop", on("g", "http://g"), "", 404)
	for _, op := range []string{"GET rdf/show", "GET rdf/export", "GET rdf/canonical", "GET rdf/digest", "GET rdf/diff", "GET rdf/graphs", "POST rdf/load", "POST rdf/apply", "POST rdf/drop", "POST graph/sheet"} {
		m, p, _ := strings.Cut(op, " ")
		call(b, m, p, on(), "", 404)
	}
	call(b, "POST", "graph/refresh", url.Values{"id": {did.Records}}, "", 404)
	var own RecordsRoot
	mustOK(t, json.Unmarshal(call(b, "POST", "rdf/create", nil, "", 200), &own))
	call(b, "GET", "rdf/diff", url.Values{"id": {own.ID}, "to_id": {root.ID}}, "", 404)
	call(b, "POST", "rdf/apply", url.Values{"id": {own.ID}, "with": {did.Records}}, "", 404)
	query := fmt.Sprintf(`{"version":1,"sql":"SELECT * FROM NEAREST (s BY v TO '[1,1,1,1]' LIMIT 1)","from":{"s":{"records":%q}}}`, did.Records)
	if got := string(call(a, "POST", "sql", nil, query, 200)); !strings.Contains(got, "[0,0.0,1]") {
		t.Fatal(got)
	}
	call(b, "POST", "sql", nil, query, 404)
}

func TestDF267CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	tmp := t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(tmp, name)
		mustOK(t, os.WriteFile(p, []byte(text), 0o644))
		return p
	}
	run := func(ok bool, args ...string) string {
		t.Helper()
		c := exec.Command(bin, append(args, "-store", filepath.Join(tmp, "s"))...)
		var out, errs bytes.Buffer
		c.Stdout, c.Stderr = &out, &errs
		if err := c.Run(); (err == nil) != ok {
			t.Fatalf("%v: %v %s", args, err, errs.String())
		}
		return out.String()
	}
	var root RecordsRoot
	mustOK(t, json.Unmarshal([]byte(run(true, "rdf", "create")), &root))
	id := root.ID
	doc := "<http://a> <" + rdfSyntax + "type> <http://c/Thing> .\n<http://a> <http://p/label> \"x\"@en .\n_:z <http://p/part> <http://a> .\n"
	run(true, "rdf", "load", id, file("d.nt", doc), "-format", "ntriples", "-graph", "http://g")
	run(false, "rdf", "load", id, file("e.nt", "<http://a> <http://b> <http://c> <http://d> ."), "-format", "ntriples")
	if got := run(true, "rdf", "find", id, "-p", "http://p/label"); got != "<http://a> <http://p/label> \"x\"@en <http://g> .\n" {
		t.Fatal(got)
	}
	out := filepath.Join(tmp, "out")
	run(true, "rdf", "canonical", id, "-out", out)
	if got := string(must2(os.ReadFile(out))); !strings.Contains(got, "_:c14n0 <http://p/part> <http://a> <http://g> .\n") {
		t.Fatal(got)
	}
	var did GraphSheetDid
	mustOK(t, json.Unmarshal([]byte(run(true, "graph", "sheet", id, file("s.json", df267Sheet))), &did))
	run(true, "rdf", "apply", id, file("p", "A <http://b> <"+rdfSyntax+"type> <http://c/Thing> .\nA <http://b> <http://p/label> \"y\"@en ."), "-with", did.Records)
	run(true, "graph", "vectors", did.Records, file("v", strings.Repeat("\x00\x00\x80\x3f", 8)), "-field", "v", "-gen", "2")
	if got := run(true, "sql", "-from", "s="+did.Records, "-format", "arrays", "SELECT COUNT(*) FROM NEAREST (s BY v TO '[0,0,0,0]' LIMIT 5)"); !strings.Contains(got, "[2]") {
		t.Fatal(got)
	}
	if got := run(true, "rdf", "diff", id, "-gen", "2"); strings.Count(got, "\nA ") != 2 || !strings.HasSuffix(got, "TC .\n") {
		t.Fatal(got)
	}
	run(true, "graph", "check", id)
	run(true, "rdf", "drop", id, "http://g")
	if got := run(true, "rdf", "export", id, "-format", "ntriples"); strings.Count(got, "\n") != 2 {
		t.Fatal(got)
	}
	run(false, "rdf", "show", newUUIDv7())
	run(false, "rdf", "nothing")
}

// Whatever is taken for a quad is written so that it is read as the same quad again.
func FuzzDF267Quads(f *testing.F) {
	for _, s := range []string{"<http://a> <http://p> \"x\\u00e9\\n\"@en--ltr <http://g> .", "_:a.b <http://p> _:c .", "<a:b><c:d>\"1\"^^<e:f>.#x", "VERSION \"1.2\"", "A <a:b> <c:d> <e:f> .\nTC ."} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var l []RDFQuad
		if df267Read(s, "nquads", func(q *RDFQuad) error { l = append(l, *q); return nil }) == nil {
			var b []byte
			for i := range l {
				b = l[i].append(b)
			}
			i := 0
			if err := df267Read(string(b), "nquads", func(q *RDFQuad) error {
				if *q != l[i] {
					t.Fatalf("%q is %+v, and was %+v", b, *q, l[i])
				}
				i++
				return nil
			}); err != nil || i != len(l) {
				t.Fatalf("%q: %v", b, err)
			}
		}
		ReadRDFPatch(strings.NewReader(s))
	})
}

// Rows that come after one of more than 64 KiB are found where they are: a sort and a hash join of such rows, in memory and not.
func TestDF267LongRows(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RDFCreate("")).ID
	r := rand.New(rand.NewPCG(1, 1))
	var doc strings.Builder
	want := map[string]bool{}
	for i := range 400 {
		n := []int{3, 40, 65500, 66000, 70000, 100000}[r.IntN(6)]
		l := fmt.Sprintf("<http://e/%d> <http://p> \"%s%d\" .\n", r.IntN(1000), strings.Repeat("x", n), i)
		doc.WriteString(l)
		want[l] = true
	}
	must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), RDFLoadOptions{Memory: 4 << 20}))
	if !maps.Equal(df267Lines(t, s, id, 0), want) {
		t.Fatal("other quads")
	}
	rows, _, _, err := df267Ask(t, s, &SQLRequest{SQL: "SELECT COUNT(*), SUM(LENGTH(a.lexical)) FROM v AS a JOIN v AS b ON a.lexical = b.lexical", From: map[string]SQLFrom{"v": {Records: id, Part: "vertices"}}, Memory: 8 << 20})
	if mustOK(t, err); rows[0][0].(float64) != 400 {
		t.Fatal(rows)
	}
}

// One dataset in every model at one cut: a pattern says which, vectors what is near, ranks (section 16zz26) what matters; then a change of texts alone, which ranks outlive and vectors do not, a change of links, which ends both, and
// the first state again, from history and from an archive.
func TestDF267Workflow(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RDFCreate("")).ID
	r := rand.New(rand.NewPCG(9, 267))
	var doc strings.Builder
	in := make([]int, 60)
	for i := range 60 {
		fmt.Fprintf(&doc, "<http://e/%d> <%stype> <http://c/Thing> .\n<http://e/%d> <http://p/label> \"l%d\"@en <http://g/%d> .\n", i, rdfSyntax, i, i, i%2)
		if i > 0 {
			to := r.IntN(i)
			in[to]++
			fmt.Fprintf(&doc, "<http://e/%d> <http://p/links> <http://e/%d> .\n", i, to)
		}
	}
	must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), RDFLoadOptions{}))
	sheet := must2(s.GraphSheetCreate(t.Context(), id, 0, df267Def(t, strings.Replace(df267Sheet, `"of":["label","deep"]`, `"of":["label"]`, 1)))).Records
	raw := make([]byte, 60*16)
	for i := range 60 {
		binary.LittleEndian.PutUint32(raw[16*i:], math.Float32bits(float32(i)))
	}
	_, _, _, err := s.GraphSheetVectors(t.Context(), sheet, SheetVectors{"v", 1}, bytes.NewReader(raw))
	mustOK(t, err)
	ranks := must2(s.AnalyticsCreate(t.Context(), &AnalyticsRequest{Graph: id, Algorithm: "pagerank", Types: []string{"http://p/links"}, Labels: []string{"iri", "blank"}})).Root.ID
	ask := func(g uint64, sheetGen, rankGen uint64) ([][]any, error) {
		from := map[string]SQLFrom{"g": {Records: id, Generation: g}, "s": {Records: sheet, Generation: sheetGen}, "r": {Records: ranks, Generation: rankGen}}
		rows, _, _, err := df267Ask(t, s, &SQLRequest{From: from, SQL: `SELECT s.label, n.distance, x.fans FROM NEAREST (s BY v TO '[30,0,0,0]' LIMIT 8 BOUND TO g AMONG (SELECT id FROM GRAPH_TABLE (g MATCH (a IS iri)-[e IS "http://p/label"]->(l), (b)-[IS "http://p/links"]->(a) COLUMNS (a._id AS id)))) AS n
JOIN s ON s._id = n._id JOIN r ON r.vertex = n._id JOIN (SELECT id, COUNT(*) AS fans FROM GRAPH_TABLE (g MATCH (b)-[IS "http://p/links"]->(a) COLUMNS (a._id AS id)) GROUP BY id) AS x ON x.id = n._id ORDER BY r.rank DESC, n.rank`})
		return rows, err
	}
	first := must2(ask(2, 2, 1))
	if len(first) != 8 {
		t.Fatal(first)
	}
	for _, y := range first {
		var i int
		fmt.Sscanf(y[0].(string), "l%d", &i)
		if y[2].(float64) != float64(in[i]) || in[i] == 0 {
			t.Fatalf("%v has %d", y, in[i])
		}
	}
	holds := func() string {
		x, how, err := s.AnalyticsFor(t.Context(), ranks, must2(s.RecordsRootAt(id, 0)))
		if err != nil {
			return "stale"
		}
		x.Close()
		return how
	}
	apply := func(text string) {
		must2(s.RDFApplyWith(t.Context(), id, must2(ReadRDFPatch(strings.NewReader(text))), []string{sheet}))
	}
	apply("D <http://e/1> <http://p/label> \"l1\"@en <http://g/1> .\nA <http://e/1> <http://p/label> \"new\"@en <http://g/1> .")
	if _, vecs := df267Rows(t, s, sheet); holds() != "unchanged" || len(vecs) != 59 {
		t.Fatal(holds(), len(vecs))
	}
	apply("A <http://e/1> <http://p/links> <http://e/40> <http://g/new> .")
	if holds() != "stale" {
		t.Fatal(holds())
	}
	if again := must2(ask(2, 2, 1)); fmt.Sprint(again) != fmt.Sprint(first) {
		t.Fatal("history answers otherwise")
	}
	if _, err := ask(0, 2, 1); !errors.Is(err, errSQLCut) {
		t.Fatal(err)
	}
	x := must2(s.GraphArchive(t.Context(), id, 2, false))
	var kinds []string
	roots := []archiveRoot{{Kind: "records", ID: id, Generation: 2}}
	for _, y := range x.Indexes {
		kinds = append(kinds, y.Kind)
		roots = append(roots, archiveRoot{Kind: "records", ID: y.ID, Generation: y.Generation})
	}
	if slices.Sort(kinds); !slices.Equal(kinds, []string{"analytics", "sheet"}) {
		t.Fatal(kinds)
	}
	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, roots, f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	s = must2(OpenStore(d))
	defer s.Close()
	if again := must2(ask(0, 0, 0)); fmt.Sprint(again) != fmt.Sprint(first) {
		t.Fatal("the archive answers otherwise")
	}
}

// An archive of a graph takes what section 16zz28 derives of the generation that is archived, at every instant, and nothing of another one; where it arrives it answers.
func TestDF267Temporal(t *testing.T) {
	s := newTestStore(t)
	id := df266Graph(t, s, 20, 60, 3)
	index := must2(s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "index"}, "")).Root.ID
	result := must2(s.TemporalCreate(t.Context(), id, 0, TemporalDef{Kind: "result"}, "5")).Root.ID
	must2(s.TemporalRefresh(t.Context(), result, TemporalRefreshOptions{At: "9"}))
	late := df266Graph(t, s, 5, 5, 4)
	must2(s.TemporalCreate(t.Context(), late, 0, TemporalDef{Kind: "index"}, ""))
	must2(s.GraphCommit(id, &GraphBatch{Ops: []GraphOp{{Op: "delete", Edge: &GraphElement{Key: "e7"}}}}))
	must2(s.TemporalRefresh(t.Context(), result, TemporalRefreshOptions{At: "9"}))
	x := must2(s.GraphArchive(t.Context(), id, 2, false))
	roots := []archiveRoot{{Kind: "records", ID: id, Generation: 2}}
	n := map[string]int{}
	for _, y := range x.Indexes {
		n[y.Kind+y.ID]++
		roots = append(roots, archiveRoot{Kind: "records", ID: y.ID, Generation: y.Generation})
	}
	if !maps.Equal(n, map[string]int{"temporal" + index: 1, "temporal" + result: 2}) || len(x.LeftOut) != 0 {
		t.Fatalf("%+v", x)
	}
	if y := must2(s.GraphArchive(t.Context(), id, 0, false)); len(y.Indexes) != 1 || len(y.LeftOut) != 1 || y.LeftOut[0].ID != index {
		t.Fatalf("%+v", y)
	}
	name := filepath.Join(t.TempDir(), "a.zsa")
	f := must2(os.Create(name))
	must2(writeArchive(s, nil, roots, f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	d := t.TempDir()
	must2(importArchiveFiles(d, []string{name}, nil))
	o := must2(OpenStore(d))
	defer o.Close()
	for _, at := range []string{"5", "9"} {
		a, b := must2(s.TemporalFor(result, must2(s.RecordsRootAt(id, 2)), at)), must2(o.TemporalFor(result, must2(o.RecordsRootAt(id, 2)), at))
		if a.Root().Contents() != b.Root().Contents() {
			t.Error("at", at)
		}
		a.Close()
		b.Close()
	}
}

// A cyclic pattern (section 16zz27) says among which rows the nearest are: as triangles are counted one by one, whichever way joins take.
func TestDF267Triangles(t *testing.T) {
	s := newTestStore(t)
	id := must2(s.RDFCreate("")).ID
	r := rand.New(rand.NewPCG(27, 267))
	const n = 120
	var doc strings.Builder
	var to [n][n]bool
	for i := range n {
		fmt.Fprintf(&doc, "<http://e/%d> <%stype> <http://c/Thing> .\n<http://e/%d> <http://p/label> \"l%d\"@en .\n", i, rdfSyntax, i, i)
		for range 5 {
			k := r.IntN(n)
			to[i][k] = true
			fmt.Fprintf(&doc, "<http://e/%d> <http://p/links> <http://e/%d> .\n", i, k)
		}
	}
	must2(s.RDFLoad(t.Context(), id, strings.NewReader(doc.String()), RDFLoadOptions{}))
	sheet := must2(s.GraphSheetCreate(t.Context(), id, 0, df267Def(t, df267Sheet))).Records
	raw := make([]byte, n*16) // the vector of the row with the kth ID is k
	for i := range n {
		binary.LittleEndian.PutUint32(raw[16*i:], math.Float32bits(float32(i)))
	}
	_, _, _, err := s.GraphSheetVectors(t.Context(), sheet, SheetVectors{"v", 1}, bytes.NewReader(raw))
	mustOK(t, err)
	_, vecs := df267Rows(t, s, sheet)
	x := must2(s.TypedOpen(sheet, 0))
	defer x.Close()
	at := map[int]float64{}
	must2(x.Scan(TypedScan{}, func(y *TypedRow) error {
		var i int
		fmt.Sscanf(string(y.Values[1].B), "http://e/%d", &i)
		at[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(vecs[y.Values[0].Num.lo])))
		return nil
	}))
	type hit struct {
		d float64
		n int
	}
	var all []hit
	for a := range n {
		c := 0
		for b := range n {
			for d := range n {
				c += b2i(to[a][b] && to[b][d] && to[d][a])
			}
		}
		if c > 0 {
			all = append(all, hit{(at[a] - 50) * (at[a] - 50), c})
		}
	}
	slices.SortFunc(all, func(a, b hit) int { return df267Cmp(a.d, b.d) })
	const tri = `GRAPH_TABLE (g MATCH (a)-[IS "http://p/links"]->(b), (b)-[IS "http://p/links"]->(c), (c)-[IS "http://p/links"]->(a) COLUMNS (a._id AS id))`
	defer func() { mwForce = 0 }()
	for mwForce = range 3 { // as it is chosen, by joins of two, all at once
		rows, _, _, err := df267Ask(t, s, &SQLRequest{From: map[string]SQLFrom{"g": {Records: id}, "s": {Records: sheet}},
			SQL: `SELECT n.rank, n.distance, c.n FROM NEAREST (s BY v TO '[50,0,0,0]' LIMIT 7 BOUND TO g AMONG (SELECT id FROM ` + tri + `)) AS n JOIN (SELECT id, COUNT(*) AS n FROM ` + tri + ` GROUP BY id) AS c ON c.id = n._id ORDER BY n.rank`})
		mustOK(t, err)
		if len(all) < 7 || len(rows) != 7 {
			t.Fatal(len(all), rows)
		}
		for i, y := range rows {
			if y[1].(float64) != all[i].d || i > 0 && all[i].d != all[i-1].d && (i+1 == len(all) || all[i].d != all[i+1].d) && y[2].(float64) != float64(all[i].n) {
				t.Fatalf("%v, not %v", rows, all[:7])
			}
		}
	}
}
