package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df261Edge is an edge of the model. Labels and notes: nil is null, df245Missing{} none.
type df261Edge struct {
	from, to any
	label    any
	weight   int64
	note     any
}

type df261Model map[string]df261Edge

func (e df261Edge) json() []byte {
	m := map[string]any{"s": e.from, "d": e.to, "w": e.weight}
	for k, v := range map[string]any{"l": e.label, "n": e.note} {
		if v != (df245Missing{}) {
			m[k] = v
		}
	}
	b, _ := json.Marshal(m)
	return b
}

// line says an edge in the words of the model alone.
func (e df261Edge) line(key string) string {
	show := func(x any) string {
		if x == (df245Missing{}) {
			return "missing"
		}
		return fmt.Sprintf("%T %[1]q %[1]v", x)
	}
	return fmt.Sprintf("%q %s %s %s %d %s", key, show(e.from), show(e.to), show(e.label), e.weight, show(e.note))
}

func df261Value(v IndexValue, typ string) any {
	switch {
	case v == IndexMissing:
		return df245Missing{}
	case v == IndexNull:
		return nil
	case typ == "text":
		return v.bytes()
	}
	var n int64
	json.Unmarshal(idxToJSON(v, typ), &n)
	return n
}

func df261Line(e AdjEdge) string {
	d := e.def
	return df261Edge{df261Value(e.From, d.From.Type), df261Value(e.To, d.To.Type), df261Value(e.Label, "text"), df261Value(e.Include[0], "int").(int64), df261Value(e.Include[1], "text")}.line(e.Key)
}

func df261Def(source, typ string) AdjacencyDef {
	return AdjacencyDef{Source: source, From: IndexField{Path: "s", Type: typ}, To: IndexField{Path: "d", Type: typ}, Label: &IndexField{Path: "l", Type: "text"},
		Include: []IndexField{{Path: "w", Type: "int"}, {Path: "n", Type: "text"}}}
}

// df261Set moves the variables of the section for a test.
func df261Set(t testing.TB, page, names, step int) {
	a, b, c, d := adjPageBytes, adjNamesBytes, adjStepEdges, adjStepBytes
	adjPageBytes, adjNamesBytes, adjStepEdges = page, names, step
	t.Cleanup(func() { adjPageBytes, adjNamesBytes, adjStepEdges, adjStepBytes = a, b, c, d })
}

var df261Texts = []string{"", "a", "a\x00", "a\x00b", "b", "é", "https://example.org/a/very/long/path/that/is/shared/1", "https://example.org/a/very/long/path/that/is/shared/2", strings.Repeat("x", 300), strings.Repeat("x", 300) + "y"}

// df261Vertex makes ends of a kind: few, so that there are hubs, parallel edges and loops.
func df261Vertex(r *rand.Rand, kind string, n int) any {
	i := int(float64(n) * r.Float64() * r.Float64() * r.Float64())
	switch kind {
	case "small":
		return int64(i * 3)
	case "wide": // no small numbers
		return []int64{-1, 1 << 61, 1<<62 + 5, -1 << 63, 1<<63 - 1}[i%5]/int64(1+i/5) + int64(i%2)
	}
	if i < len(df261Texts) {
		return df261Texts[i]
	}
	return fmt.Sprintf("v%03d", i)
}

func df261New(r *rand.Rand, kind string, n int) df261Edge {
	return df261Edge{df261Vertex(r, kind, n), df261Vertex(r, kind, n), []any{"knows", "knows", "likes", "", nil, df245Missing{}, fmt.Sprint("l", r.IntN(4))}[r.IntN(7)],
		r.Int64N(1000) - 500, []any{nil, df245Missing{}, "", "note", strings.Repeat("n", r.IntN(40))}[r.IntN(5)]}
}

// df261Batch changes a model and gives the batch that does the same.
func df261Batch(r *rand.Rand, m df261Model, kind string, edits, n int) *RecordBatch {
	b := &RecordBatch{}
	keys := slices.Sorted(maps.Keys(m))
	done := map[string]bool{}
	for range edits {
		var k string
		if len(keys) > 0 && r.IntN(3) > 0 {
			k = keys[r.IntN(len(keys))]
		} else {
			k = fmt.Sprintf("%s%d", []string{"e", "edge/with/a/long/shared/prefix/", "\x00"}[r.IntN(3)], r.IntN(1<<20))
		}
		if done[k] {
			continue
		}
		done[k] = true
		e, had := m[k]
		switch {
		case had && r.IntN(2) == 0:
			delete(m, k)
			b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
			continue
		case had && r.IntN(2) == 0: // the edge stays, its values do not
			e.weight++
		default:
			e = df261New(r, kind, n)
		}
		m[k] = e
		b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: e.json()})
	}
	return b
}

// df261Select asks page by page.
func df261Select(t *testing.T, s *Store, id string, gen uint64, q AdjQuery) (lines []string, last *AdjAnswer) {
	t.Helper()
	for {
		ans, err := s.AdjSelect(t.Context(), id, gen, q, func(e AdjEdge) error { lines = append(lines, df261Line(e)); return nil })
		if err != nil {
			t.Fatalf("%+v: %v", q, err)
		}
		if q.After = ans.Next; ans.Next == "" {
			return lines, ans
		}
	}
}

// df261Agree asks for the edges of every vertex, both ways, with labels and without, and compares them with the model's.
func df261Agree(t *testing.T, what string, s *Store, id string, gen uint64, m df261Model, kind string, r *rand.Rand, plan string) {
	t.Helper()
	typ := "int"
	if kind == "text" {
		typ = "text"
	}
	ends := map[any]bool{df261Vertex(r, kind, 1000): true}
	labels := map[any]bool{"absent": true}
	lists := [2]map[any][]string{{}, {}}
	for k, e := range m {
		ends[e.from], ends[e.to], labels[e.label] = true, true, true
		lists[0][e.from] = append(lists[0][e.from], e.line(k))
		lists[1][e.to] = append(lists[1][e.to], e.line(k))
	}
	x := slices.Collect(maps.Keys(labels))
	same := func(what string, have, want []string) {
		t.Helper()
		have, want = slices.Sorted(slices.Values(have)), slices.Sorted(slices.Values(want))
		if !slices.Equal(have, want) {
			t.Fatalf("%s: %d edges, want %d\n%q\n%q", what, len(have), len(want), have, want)
		}
	}
	for v := range ends {
		for dir, in := range []bool{false, true} {
			q := AdjQuery{Vertex: df245Encode(v, typ), In: in, Limit: 1 + r.IntN(20), Plan: plan, Values: r.IntN(3) == 0}
			have, _ := df261Select(t, s, id, gen, q)
			same(fmt.Sprintf("%s: %v in %v", what, v, in), have, lists[dir][v])
			if len(x) == 0 || r.IntN(3) > 0 {
				continue
			}
			l := map[any]bool{x[r.IntN(len(x))]: true, x[r.IntN(len(x))]: true}
			for a := range l {
				q.Labels = append(q.Labels, df245Encode(a, "text"))
			}
			var want []string
			for k, e := range m {
				if l[e.label] && (in && e.to == v || !in && e.from == v) {
					want = append(want, e.line(k))
				}
			}
			have, _ = df261Select(t, s, id, gen, q)
			same(fmt.Sprintf("%s: %v in %v with %v", what, v, in, l), have, want)
		}
	}
	if plan == "scan" {
		return
	}
	src := df245Must(s.RecordsOpen(df245Must(s.AdjOpen(id, 0))(t).def.Source, gen))(t)
	defer src.Close()
	rd := df245Must(s.AdjFor(t.Context(), id, src.root, -1))(t)
	defer rd.Close()
	var nums []uint64
	var names []any
	for v := range ends {
		if n, ok, err := rd.Vertex(df245Encode(v, typ)); err != nil {
			t.Fatal(err)
		} else if ok {
			nums, names = append(nums, n), append(names, v)
			if back, err := rd.Name(n); err != nil || back != df245Encode(v, typ) {
				t.Fatalf("%s: vertex %v is %d, and that %x, %v", what, v, n, back, err)
			}
		} else if len(lists[0][v])+len(lists[1][v]) > 0 {
			t.Fatalf("%s: no vertex %v", what, v)
		}
	}
	for dir, in := range []bool{false, true} {
		met := 0
		err := rd.Expand(t.Context(), in, nums, nil, func(i int, it *AdjIter) error {
			met++
			var have []string
			var was *adjEnt
			for it.Next() {
				k, err := it.Edge()
				if err != nil {
					return err
				}
				e, ok := m[k]
				far := e.to
				if in {
					far = e.from
				}
				if n, _, _ := rd.Vertex(df245Encode(far, typ)); !ok || n != it.Neighbor() {
					t.Fatalf("%s: edge %q of %v leads to %d", what, k, names[i], it.Neighbor())
				}
				now := &adjEnt{label: it.Label(), b: it.Neighbor(), key: k}
				if was != nil && adjCmp(was, now) >= 0 {
					t.Fatalf("%s: %v after %v", what, now, was)
				}
				was = now
				have = append(have, e.line(k))
			}
			same(fmt.Sprintf("%s: %v expanded in %v", what, names[i], in), have, lists[dir][names[i]])
			n, err := rd.Degree(in, nums[i], nil)
			if int(n) != len(have) {
				t.Fatalf("%s: degree %d of %v, want %d", what, n, names[i], len(have))
			}
			return err
		})
		if err != nil || met != len(nums) {
			t.Fatalf("%s: %d of %d vertices, %v", what, met, len(nums), err)
		}
	}
}

// Every generation of a changing multigraph is answered for as a model has it, in both directions, by the index that was made for it, by a bridge from an older one and by a scan; with pages and
// steps so small that runs, folds over several generations, hubs over many pages and names that come later are all there.
func TestDF261Model(t *testing.T) {
	for i, kind := range []string{"text", "small", "wide", "text"} {
		t.Run(fmt.Sprint(kind, i), func(t *testing.T) {
			t.Parallel()
			s, _ := OpenStore(t.TempDir())
			defer s.Close()
			r := rand.New(rand.NewPCG(261, uint64(i)))
			m := df261Model{}
			src := df245Must(s.RecordsCreate(""))(t).ID
			n := []int{40, 90, 30, 200}[i]
			first := df261Batch(r, m, kind, []int{900, 400, 300, 30}[i], n)
			df245Must(s.RecordsCommit(src, first))(t)
			typ := "int"
			if kind == "text" {
				typ = "text"
			}
			res := df245Must(s.AdjCreate(df261Def(src, typ), AdjRefreshOptions{}))(t)
			id := res.ID
			if want := map[string]string{"small": adjNumbers}[kind]; res.State.Form != max(want, adjNames) && res.State.Form != want {
				t.Fatalf("form %q", res.State.Form)
			}
			old := maps.Clone(m)
			hows := map[string]int{}
			for round := range 24 {
				edits := []int{1, 2, 7, 30, 120}[r.IntN(5)]
				if b := df261Batch(r, m, kind, edits, n); len(b.Ops) > 0 {
					df245Must(s.RecordsCommit(src, b))(t)
				}
				what := fmt.Sprintf("round %d", round)
				if round%4 == 1 {
					df261Agree(t, what+", bridged", s, id, 0, m, kind, r, "")
				}
				if round%3 == 0 { // let some changes come together
					continue
				}
				res := df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
				hows[res.How]++
				if _, err := s.AdjVerify(t.Context(), id, 0); err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				df261Agree(t, what, s, id, 0, m, kind, r, "index")
			}
			df261Agree(t, "scan", s, id, 0, m, kind, r, "scan")
			df261Agree(t, "the first generation", s, id, 2, old, kind, r, "index")
			if hows["refreshed"] == 0 {
				t.Fatalf("%v", hows)
			}
			if left := s.vols.readers; len(left) > 1 { // the one that df261Agree leaves
				t.Logf("readers %v", left)
			}
		})
	}
}

func TestDF261Small(t *testing.T) {
	df261Set(t, 220, 90, 60)
	t.Run("pages", TestDF261Model)
	t.Run("resume", TestDF261Resume)
}

// A build, a refresh and a fold that stop after any generation go on where they were, answer nothing wrong in between, and end as if they had not stopped.
func TestDF261Resume(t *testing.T) {
	df261Set(t, 220, 90, 60)
	adjStepBytes = 3000
	dir := t.TempDir()
	s, _ := OpenStore(dir)
	defer func() { s.Close() }()
	r := rand.New(rand.NewPCG(261, 77))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 700, 80)))(t)
	res, err := s.AdjCreate(df261Def(src, "text"), AdjRefreshOptions{Steps: 1})
	if !errors.Is(err, errAdjPaused) {
		t.Fatal(err)
	}
	id := res.ID
	folds, partial := 0, 0
	for i := 0; errors.Is(err, errAdjPaused); i++ {
		x := df245Must(s.AdjOpen(id, 0))(t)
		if st := x.State(); !st.Complete {
			partial++
			if _, err := s.AdjSelect(t.Context(), id, 0, AdjQuery{Vertex: IndexText("a")}, nil); !errors.Is(err, errAdjStale) {
				t.Fatalf("a partial generation answers: %v", err)
			}
			if i%5 == 0 {
				df261Agree(t, "fallback", s, id, 0, m, "text", r, "scan")
			}
		} else if st.Fold != nil {
			if folds++; folds%4 == 1 {
				df261Agree(t, fmt.Sprintf("in a fold at %d %x", st.Fold.Dir, st.Fold.Place), s, id, 0, m, "text", r, "index")
				if _, err := s.AdjVerify(t.Context(), id, 0); err != nil {
					t.Fatal(err)
				}
			}
		}
		x.Close()
		if i%7 == 3 {
			s.Close()
			s, _ = OpenStore(dir)
		}
		if i == 9 { // the source goes on meanwhile; the build ends for its generation first
			df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 40, 80)))(t)
		}
		_, err = s.AdjRefresh(id, AdjRefreshOptions{Steps: 1})
	}
	if err != nil || folds < 3 || partial < 5 {
		t.Fatalf("%d generations in a fold, %d partial, %v", folds, partial, err)
	}
	df261Agree(t, "after all", s, id, 0, m, "text", r, "index")
	df245Must(s.AdjVerify(t.Context(), id, 0))(t)
}

// Pages come back as they were written, and bytes that are none are refused or give a page that is in order.
func TestDF261Pages(t *testing.T) {
	r := rand.New(rand.NewPCG(261, 2))
	for range 3000 {
		l, edits := df261Ents(r)
		page := adjEncode(l, edits, 2)
		p, err := adjPageOf(page, edits, 2)
		if err != nil {
			t.Fatalf("%x: %v", page, err)
		}
		have, err := (&AdjReader{}).ents(p)
		if err != nil || !slices.Equal(have, l) {
			t.Fatalf("%x\n%+v\n%+v %v", page, l, have, err)
		}
		for range 8 {
			bad := slices.Clone(page)
			if i := r.IntN(len(bad)); r.IntN(4) == 0 {
				bad = bad[:i]
			} else {
				bad[i] ^= 1 << r.IntN(8)
			}
			df261Any(t, bad, edits)
		}
	}
}

// Forms that no writer makes, one by one.
func TestDF261Forms(t *testing.T) {
	for what, b := range map[string][]byte{
		"two lists of one vertex without a label": {0, 2, 2, 10, 0, 1, 0, 0, 1, 0, 0}, "a label that is 0": {0, 1, 1, 11, 0, 0, 1, 0}, "no list": {0, 0, 0}, "edges that no list has": {0, 2, 1, 10, 0, 1, 0},
		"an edit of no kind": {1, 1, 1, 10, 0, 1, 0, 3}, "edits after the last edge": {1, 1, 1, 10, 0, 1, 0, 1 | 1<<2}, "flags": {4, 1, 1, 10, 0, 1, 0}, "more after the end": {0, 1, 1, 10, 0, 1, 0, 0},
		"texts longer than they say": {2, 1, 1, 10, 0, 1, 0, 1, 3, 2, 'a', 'b'}, "an other end below 0": {0, 1, 1, 2, 0, 1, 7},
	} {
		p, err := adjPageOf(b, b[0]&1 != 0, 0)
		if err == nil {
			_, err = (&AdjReader{}).ents(p)
		}
		if !errors.Is(err, errAdjCorrupt) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, err := adjPageOf([]byte{0, 1, 1, 10, 0, 1, 0}, false, 0); err != nil {
		t.Error(err) // a page that is right
	}
	for _, l := range [][]string{{"b", "a"}, {"a", "a"}, {""}} {
		if _, err := adjNamesOf(adjPutTexts([]byte{0, byte(len(l))}, len(l), func(i int) string { return l[i] })); !errors.Is(err, errAdjCorrupt) {
			t.Errorf("names %q: %v", l, err)
		}
	}
}

func df261Ents(r *rand.Rand) (l []adjEnt, edits bool) {
	edits = r.IntN(2) == 0
	word := func() string {
		return strings.Repeat(string(rune('a'+r.IntN(3))), []int{0, 1, 3, 14, 15, 16, 40, 300}[r.IntN(8)])
	}
	num := func() uint64 {
		return []uint64{0, 1, 127, 128, 1 << 33, adjNumberMax - 1, r.Uint64N(50), r.Uint64N(50)}[r.IntN(8)]
	}
	for range 1 + r.IntN(60) {
		e := adjEnt{a: num(), b: num(), label: []uint32{0, 0, 1, 7, 1<<32 - 1}[r.IntN(5)], op: adjAdded, key: word()}
		if edits {
			e.op = uint8(r.IntN(3))
		}
		if e.op != adjGone {
			e.inc = string(IndexInt64(r.Int64()>>r.IntN(64))) + string(IndexText(word()))
		}
		l = append(l, e)
	}
	slices.SortFunc(l, func(a, b adjEnt) int { return adjCmp(&a, &b) })
	return slices.CompactFunc(l, func(a, b adjEnt) bool { return adjCmp(&a, &b) == 0 }), edits
}

func df261Any(t *testing.T, b []byte, edits bool) {
	p, err := adjPageOf(b, edits, 2)
	if err != nil {
		if !errors.Is(err, errAdjCorrupt) {
			t.Fatal(err)
		}
		return
	}
	l, err := (&AdjReader{}).ents(p)
	if err != nil {
		if !errors.Is(err, errAdjCorrupt) {
			t.Fatal(err)
		}
		return
	}
	if len(l) != p.rows {
		t.Fatalf("%x: %d of %d edges", b, len(l), p.rows)
	}
	for i := 1; i < len(l); i++ {
		if x, y := &l[i-1], &l[i]; x.a > y.a || x.a == y.a && (x.label > y.label || x.label == y.label && x.b > y.b) {
			t.Fatalf("%x: edges out of order", b)
		}
	}
}

func FuzzDF261Page(f *testing.F) {
	r := rand.New(rand.NewPCG(261, 3))
	for range 40 {
		l, edits := df261Ents(r)
		f.Add(adjEncode(l, edits, 2))
	}
	f.Add(adjPutTexts([]byte{0, 2}, 2, func(i int) string { return []string{"\x05a\x00", "\x05b\x00"}[i] }))
	f.Fuzz(func(t *testing.T, b []byte) {
		df261Any(t, b, len(b) > 0 && b[0]&1 != 0)
		if p, err := adjNamesOf(b); err == nil && p.names.n == 0 {
			t.Fatal("no names")
		}
		adjPlaceOf(string(b))
	})
}

// Places order as the edges do, and one between two edges is after the first and not after the second.
func TestDF261Places(t *testing.T) {
	r := rand.New(rand.NewPCG(261, 4))
	for range 3000 {
		l, _ := df261Ents(r)
		for i := 1; i < len(l); i++ {
			x, y := &l[i-1], &l[i]
			px, py := adjPlace(x, 3)+x.key, adjPlace(y, 3)+y.key
			at, ok := adjBetween(x, y)
			e, good := adjPlaceOf(at)
			if px >= py || !ok || at <= px || at > py || !good || adjCmp(x, &e) >= 0 || adjCmp(&e, y) > 0 {
				t.Fatalf("%x between %x and %x", at, px, py)
			}
		}
	}
	x, y := adjEnt{key: strings.Repeat("k", adjPlaceMax) + "a"}, adjEnt{key: strings.Repeat("k", adjPlaceMax) + "b"}
	if _, ok := adjBetween(&x, &y); ok {
		t.Fatal("a place with a key of more than adjPlaceMax bytes")
	}
}

const df261Schema = `{"fields":[{"id":1,"name":"src","type":"text"},{"id":2,"name":"kind","type":"text"},{"id":3,"name":"dst","type":"text"},{"id":4,"name":"n","type":"int64"},
	{"id":5,"name":"weight","type":"float64","nullable":true},{"id":6,"name":"since","type":"timestamp","optional":true}],"key":["src","kind","dst","n"]}`

// An index of a typed collection takes fields by name; what the primary key says of an edge is not in the pages; conditions on included fields are those of relations.
func TestDF261Typed(t *testing.T) {
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	src := df245Must(s.TypedCreate(df244Schema(t, df261Schema), ""))(t).ID
	put := func(rows string) *RecordsRoot {
		t.Helper()
		var b TypedBatch
		mustOK(t, json.Unmarshal([]byte(`{"ops":[`+rows+`]}`), &b))
		return df245Must(s.TypedCommit(src, &b))(t).Root
	}
	var rows []string
	for i := range 300 {
		rows = append(rows, fmt.Sprintf(`{"op":"put","row":{"src":"p%d","kind":"%s","dst":"p%d","n":%d,"weight":%d.5}}`, i%7, []string{"knows", "likes"}[i%2], i%11, i/154, i))
	}
	put(strings.Join(rows, ","))
	d := AdjacencyDef{Source: src, From: IndexField{Path: "src"}, To: IndexField{Path: "dst"}, Label: &IndexField{Path: "kind"}, Include: []IndexField{{Path: "weight"}, {Path: "since"}}}
	res := df245Must(s.AdjCreate(d, AdjRefreshOptions{}))(t)
	x := df245Must(s.AdjOpen(res.ID, 0))(t)
	defer x.Close()
	if !slices.Equal(x.def.KeyParts, []string{"from", "label", "to"}) || x.def.Format != "typed" {
		t.Fatalf("%+v", x.def)
	}
	where := RelOf("and", RelOf("ge", RelName("weight"), RelLit("100")), RelOf("is_missing", RelName("since")))
	for _, plan := range []string{"index", "scan"} {
		n := 0
		ans := df245Must(s.AdjSelect(t.Context(), res.ID, 0, AdjQuery{Vertex: IndexText("p3"), Labels: []IndexValue{IndexText("likes")}, Where: &where, Plan: plan, Values: true}, func(e AdjEdge) error {
			n++
			if e.From != IndexText("p3") || e.Label != IndexText("likes") || e.Include[0] < IndexFloat64(100) || e.Record == nil {
				t.Fatalf("%+v", e)
			}
			return nil
		}))(t)
		want := 0
		for i := 100; i < 300; i++ {
			want += b2i(i%7 == 3 && i%2 == 1)
		}
		if n != want || ans.Rows != want || ans.Plan != plan {
			t.Fatalf("%s: %d edges, want %d: %+v", plan, n, want, ans)
		}
	}
	// A schema that has gained a field is another generation of the same edges: the index follows, and the definition's fields are what they were.
	b := df247Evolve(`{"op":"rename","name":"weight","to":"heft"}`)
	mustOK(t, json.Unmarshal([]byte(`[{"op":"put","row":{"src":"new","kind":"knows","dst":"p1","n":0,"heft":null,"since":"2027-01-01T00:00:00Z"}}]`), &b.Raw))
	if _, err := s.TypedCommit(src, b); err != nil {
		t.Fatal(err)
	}
	res = df245Must(s.AdjRefresh(res.ID, AdjRefreshOptions{}))(t)
	df245Must(s.AdjVerify(t.Context(), res.ID, 0))(t)
	if res.How != "refreshed" || res.Changes != 1 || res.State.New != 1 {
		t.Fatalf("%+v", res)
	}
	n := 0
	y := df245Must(s.AdjOpen(res.ID, 0))(t)
	defer y.Close()
	p1, _, _ := y.Vertex(IndexText("p1"))
	op := y.Edges(t.Context(), true, []uint64{p1}, y.Labels([]IndexValue{IndexText("knows")}))
	for {
		b, err := op.Next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			break
		}
		for _, r := range b.Places() {
			n++
			if string(b.Cols[0].Bytes(r)) == "new" && (b.Cols[4].At(r) || b.Cols[5].I[r] != 1798761600000000) {
				t.Fatal("the new edge's values")
			}
		}
	}
	mustOK(t, op.Close())
	if d, _ := y.Degree(true, p1, y.Labels([]IndexValue{IndexText("knows")})); int(d) != n || n < 10 {
		t.Fatalf("%d edges, degree %d", n, d)
	}
}

// Ends and labels may be elements of the key, as in graphs that are one root: then no value is read, and pages leave them out.
func TestDF261Keys(t *testing.T) {
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	src := df245Must(s.RecordsCreate(""))(t).ID
	key := func(from, typ, to, id uint64) string {
		return string(IndexInt(false, from) + IndexInt(false, typ) + IndexInt(false, to) + IndexInt(false, id))
	}
	b := &RecordBatch{}
	for i := range uint64(500) {
		b.Ops = append(b.Ops, df246Put(key(i%5, i%3, i%13*1000, i), "no JSON"))
	}
	df245Must(s.RecordsCommit(src, b))(t)
	u := func(n int) IndexField { return IndexField{Path: fmt.Sprint("$key/", n), Type: "uint"} }
	label := u(2)
	d := AdjacencyDef{Source: src, From: u(1), To: u(3), Label: &label}
	id := df245Must(s.AdjCreate(d, AdjRefreshOptions{}))(t).ID
	df245Must(s.AdjVerify(t.Context(), id, 0))(t)
	x := df245Must(s.AdjOpen(id, 0))(t)
	defer x.Close()
	if !slices.Equal(x.def.KeyParts, []string{"from", "label", "to"}) || x.read {
		t.Fatalf("%+v", x.def)
	}
	for _, plan := range []string{"index", "scan"} {
		n := 0
		df245Must(s.AdjSelect(t.Context(), id, 0, AdjQuery{Vertex: IndexInt(false, 5000), In: true, Labels: []IndexValue{IndexInt(false, 2)}, Plan: plan}, func(e AdjEdge) error {
			n++
			if !strings.HasPrefix(e.Key, string(e.From+e.Label+e.To)) || e.To != IndexInt(false, 5000) || e.Label != IndexInt(false, 2) {
				t.Fatalf("%+v", e)
			}
			return nil
		}))(t)
		want := 0
		for i := range 500 {
			want += b2i(i%13 == 5 && i%3 == 2)
		}
		if n != want {
			t.Fatalf("%s: %d edges, want %d", plan, n, want)
		}
	}
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put("bad", "")}}))(t)
	if err := df261Err(s.AdjRefresh(id, AdjRefreshOptions{})); !errors.Is(err, errAdjValue) {
		t.Fatal(err)
	}
}

// What is no edge is refused and named; what is no index, no question or of another state, too.
func TestDF261Refusals(t *testing.T) {
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	src := df245Must(s.RecordsCreate(""))(t).ID
	put := func(k, v string) { df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put(k, v)}}))(t) }
	def := df261Def(src, "text")
	for _, change := range []func(d *AdjacencyDef){
		func(d *AdjacencyDef) { d.Version = 2 }, func(d *AdjacencyDef) { d.To.Type = "int" }, func(d *AdjacencyDef) { d.From.Type, d.To.Type = "float64", "float64" },
		func(d *AdjacencyDef) { d.Include[1].Path = "w" }, func(d *AdjacencyDef) { d.Include[0].Path = "from" }, func(d *AdjacencyDef) { d.KeyParts = []string{"from", "from"} },
		func(d *AdjacencyDef) { d.Label, d.KeyParts = nil, []string{"label"} }, func(d *AdjacencyDef) { d.Source = "x" }, func(d *AdjacencyDef) { d.From.Desc = true },
	} {
		d := df261Def(src, "text")
		if change(&d); df261Err(s.AdjCreate(d, AdjRefreshOptions{})) == nil {
			t.Fatalf("made: %+v", d)
		}
	}
	id := df245Must(s.AdjCreate(def, AdjRefreshOptions{}))(t).ID // of nothing
	if l, _ := df261Select(t, s, id, 0, AdjQuery{Vertex: IndexText("a")}); len(l) != 0 {
		t.Fatal(l)
	}
	put("one", `{"s":"a","d":"b","w":1}`)
	df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	for _, bad := range []string{`{"s":"a","w":1}`, `{"s":null,"d":"b","w":1}`, `{"s":5,"d":"b","w":1}`, `{"s":"a","d":"b","l":7,"w":1}`, `[]`, `no`, `{"s":"a","d":"` + strings.Repeat("x", adjNameMax) + `","w":1}`} {
		put("bad", bad)
		_, err := s.AdjRefresh(id, AdjRefreshOptions{})
		if !errors.Is(err, errAdjValue) || !strings.Contains(err.Error(), `"bad"`) {
			t.Fatalf("%.40s: %v", bad, err)
		}
		if l, _ := df261Select(t, s, id, 2, AdjQuery{Vertex: IndexText("a")}); len(l) != 1 {
			t.Fatalf("the index does not answer for where it was: %q", l)
		}
	}
	put("bad", `{"s":"a","d":"c","w":2}`)
	put("two", `{"s":"a","d":"d","w":2}`)
	df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	q := AdjQuery{Vertex: IndexText("a"), Limit: 1}
	ans := df245Must(s.AdjSelect(t.Context(), id, 0, q, func(AdjEdge) error { return nil }))(t)
	if ans.Next == "" || ans.Match != "generation" {
		t.Fatalf("%+v", ans)
	}
	for _, change := range []func(q *AdjQuery){func(q *AdjQuery) { q.In = true }, func(q *AdjQuery) { q.Vertex = IndexText("b") }, func(q *AdjQuery) { q.Plan = "scan" }, func(q *AdjQuery) { q.After += "AA"; q.Labels = []IndexValue{IndexNull} },
		func(q *AdjQuery) { q.After = "?" }} {
		x := q
		x.After = ans.Next
		if change(&x); !errors.Is(df261Err(s.AdjSelect(t.Context(), id, 0, x, func(AdjEdge) error { return nil })), errAdjToken) {
			t.Fatalf("a token of another question: %+v", x)
		}
	}
	for _, x := range []AdjQuery{{}, {Vertex: IndexNull}, {Vertex: IndexInt64(1)}, {Vertex: IndexText("a"), Limit: -1}, {Vertex: IndexText("a"), Plan: "x"}, {Vertex: IndexText("a"), Labels: []IndexValue{IndexInt64(1)}}} {
		if err := df261Err(s.AdjSelect(t.Context(), id, 0, x, func(AdjEdge) error { return nil })); !errors.Is(err, errAdj) {
			t.Fatalf("%+v: %v", x, err)
		}
	}
	if err := df261Err(s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{df246Put("k", "v")}})); !errors.Is(err, errIndexRecords) {
		t.Fatalf("an ordinary batch on an index: %v", err)
	}
	if err := df261Err(s.RecordsCommit(src, &RecordBatch{Note: adjNote + "x", Ops: []RecordOp{df246Put("k", "v")}})); !errors.Is(err, errRecords) {
		t.Fatalf("a note that says index: %v", err)
	}
	if err := df261Err(s.AdjOpen(src, 0)); !errors.Is(err, errNoAdj) {
		t.Fatal(err)
	}
	if err := df261Err(s.AdjCreate(df261Def(id, "text"), AdjRefreshOptions{})); !errors.Is(err, errAdj) {
		t.Fatalf("an index of an index: %v", err)
	}
	if err := df261Err(s.IndexOpen(id, 0)); !errors.Is(err, errNoIndex) {
		t.Fatal(err)
	}
}

func df261Err[T any](_ T, err error) error { return err }

// An index answers for equal records wherever they are, for other generations by a bridge as far as that is allowed, and never for what it was not told of. Generations of the source that go take nothing from it but the way to refresh.
func TestDF261Lifecycle(t *testing.T) {
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	r := rand.New(rand.NewPCG(261, 5))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 300, 50)))(t)
	id := df245Must(s.AdjCreate(df261Def(src, "text"), AdjRefreshOptions{}))(t).ID
	was := maps.Clone(m)
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 60, 50)))(t)
	ask := func(gen uint64, q AdjQuery) (*AdjAnswer, error) {
		q.Vertex = IndexText("a")
		return s.AdjSelect(t.Context(), id, gen, q, func(AdjEdge) error { return nil })
	}
	if _, err := ask(0, AdjQuery{Bridge: -1}); !errors.Is(err, errAdjStale) {
		t.Fatal(err)
	}
	if _, err := ask(0, AdjQuery{Bridge: 3}); !errors.Is(err, errAdjStale) {
		t.Fatal(err)
	}
	if ans, err := ask(0, AdjQuery{Bridge: 3, Fallback: true}); err != nil || ans.Plan != "scan" {
		t.Fatalf("%+v %v", ans, err)
	}
	if ans, err := ask(0, AdjQuery{}); err != nil || ans.Match != "bridge" || ans.Bridged == 0 || ans.Source.Gen != 3 {
		t.Fatalf("%+v %v", ans, err)
	}
	fork := df245Must(s.RecordsFork(src, 2, ""))(t) // the records of generation 2
	x := df245Must(s.AdjFor(t.Context(), id, fork, 0))(t)
	if x.Answers(fork) != "contents" {
		t.Fatal("a fork of the source is not answered for")
	}
	mustOK(t, x.Close())
	refreshed := df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	if refreshed.How != "refreshed" || refreshed.Shared == 0 {
		t.Fatalf("%+v", refreshed)
	}
	df261Agree(t, "the old generation by its own index", s, id, 2, was, "text", r, "index")
	copied := df245Must(s.RecordsFork(id, 0, ""))(t)
	df261Agree(t, "a fork of the index", s, copied.ID, 0, m, "text", r, "index")
	if n := df245Must(s.RecordsRetain(src, 1))(t); n == 0 {
		t.Fatal("nothing went")
	}
	if n := df245Must(s.AdjPrune(id))(t); n != 1 {
		t.Fatalf("%d pruned", n)
	}
	for range 2 {
		df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 20, 50)))(t)
	}
	if n := df245Must(s.RecordsRetain(src, 1))(t); n == 0 { // and with it the generation that the index was made from
		t.Fatal("nothing went")
	}
	if _, err := ask(0, AdjQuery{}); !errors.Is(err, errAdjStale) {
		t.Fatal(err)
	}
	if res := df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t); res.How != "rebuilt" {
		t.Fatalf("%+v", res)
	}
	df261Agree(t, "rebuilt", s, id, 0, m, "text", r, "index")
	if v := df245Must(s.Verify(true))(t); len(v.Issues) > 0 {
		t.Fatalf("verify: %v", v.Issues)
	}
	// As a file in another store, with its source.
	other, _ := OpenStore(t.TempDir())
	defer other.Close()
	for _, one := range []string{src, id} {
		var b strings.Builder
		df245Must(s.RecordsExport(&b, one, 0, 0))(t)
		df245Must(other.RecordsImport(strings.NewReader(b.String()), false))(t)
	}
	df261Agree(t, "elsewhere", other, id, 0, m, "text", r, "index")
}

// The index follows its source in the same transaction, or neither changes.
func TestDF261Transaction(t *testing.T) {
	df261Set(t, 400, 200, 100)
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	r := rand.New(rand.NewPCG(261, 6))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 200, 50)))(t)
	id := df245Must(s.AdjCreate(df261Def(src, "text"), AdjRefreshOptions{}))(t).ID
	for i := range 12 {
		b := df261Batch(r, m, "text", 1+r.IntN(20), 50)
		if _, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: src, Batch: b.Ops, Indexes: []string{id}}}}); err != nil {
			t.Fatal(err)
		}
		if i%4 == 0 {
			df261Agree(t, fmt.Sprint("transaction ", i), s, id, 0, m, "text", r, "index")
		}
		df245Must(s.AdjVerify(t.Context(), id, 0))(t)
	}
	before := df245Must(s.RecordsRootAt(src, 0))(t).Gen
	many := df261Batch(r, maps.Clone(m), "text", 400, 50)
	bad := &RecordBatch{Ops: []RecordOp{df246Put("bad", `{"s":"a"}`)}}
	for _, b := range []*RecordBatch{many, bad} {
		if _, err := s.Transact(t.Context(), TransactionRequest{Version: 3, Roots: []TransactionRoot{{Records: src, Batch: b.Ops, Indexes: []string{id}}}}); !errors.Is(err, errAdj) && !errors.Is(err, errAdjValue) {
			t.Fatal(err)
		}
	}
	if now := df245Must(s.RecordsRootAt(src, 0))(t).Gen; now != before {
		t.Fatal("the source went on alone")
	}
	df261Agree(t, "after refusals", s, id, 0, m, "text", r, "index")
}

// Pages that are damaged, or that are another's, end an answer with an error or are found by the proof; no answer is wrong in silence where the page's form says so.
func TestDF261Damage(t *testing.T) {
	df261Set(t, 300, 100, 1<<19)
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	r := rand.New(rand.NewPCG(261, 7))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 300, 40)))(t)
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 60, 300)))(t)
	id := df245Must(s.AdjCreate(df261Def(src, "text"), AdjRefreshOptions{Gen: 2}))(t).ID
	df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	rd := df245Must(s.RecordsOpen(id, 0))(t)
	defer rd.Close()
	rows := map[string][]byte{}
	for after, more := "", true; more; more = after != "" {
		after = df245Must(rd.Scan(RecordsScan{Values: true, After: after}, func(r Record) error { rows[r.Key] = r.Value; return nil }))(t)
	}
	keys := slices.Sorted(maps.Keys(rows))
	kinds := map[byte]int{}
	for _, k := range keys {
		if k[0] == 0 || kinds[k[0]] > 12 {
			continue
		}
		kinds[k[0]]++
		for way := range 3 {
			v := slices.Clone(rows[k])
			op := RecordOp{Op: "put", Key: k}
			switch way {
			case 0:
				v[r.IntN(len(v))] ^= 1 << r.IntN(8)
			case 1:
				v = v[:len(v)-1]
			case 2:
				op, v = RecordOp{Op: "delete", Key: k}, nil
			}
			op.Value = v
			bad := df245Must(s.RecordsFork(id, 0, ""))(t)
			df245Must(s.RecordsCommit(bad.ID, &RecordBatch{index: true, Note: rd.root.Note, Ops: []RecordOp{op}}))(t)
			if _, err := s.AdjVerify(t.Context(), bad.ID, 0); err == nil {
				t.Fatalf("way %d on %x is not found", way, k)
			} else if !errors.Is(err, errAdjCorrupt) && !errors.Is(err, errIndex) {
				t.Fatalf("way %d on %x: %v", way, k, err)
			}
			mustOK(t, s.RecordsDelete(bad.ID))
		}
	}
	if len(kinds) < 6 {
		t.Fatalf("kinds of rows: %v", kinds)
	}
	// A page in another's place: who asks for a vertex there learns of it.
	x := df245Must(s.AdjOpen(id, 0))(t)
	defer x.Close()
	prefix, last, met := adjPrefix(0, 0), "", 0
	for _, k := range keys {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		at, _ := adjPlaceOf(k[len(prefix):])
		if before, _ := adjPlaceOf(last); last != "" && before.a < at.a && !strings.HasPrefix(k[len(prefix):], adjPlace(&before, 1)) {
			bad := df245Must(s.RecordsFork(id, 0, ""))(t)
			df245Must(s.RecordsCommit(bad.ID, &RecordBatch{index: true, Note: rd.root.Note, Ops: []RecordOp{{Op: "put", Key: k, Value: rows[prefix+last]}}}))(t)
			if err := df261Err(s.AdjSelect(t.Context(), bad.ID, 0, AdjQuery{Vertex: df245Must(x.Name(at.a))(t)}, func(AdjEdge) error { return nil })); !errors.Is(err, errAdjCorrupt) {
				t.Fatalf("the page of %x at %x: %v", last, k, err)
			}
			met++
		}
		last = k[len(prefix):]
	}
	if met < 5 {
		t.Fatal(met)
	}
}

// Questions, refreshes and bridges at the same time: each answer is that of the generation it names.
func TestDF261Beside(t *testing.T) {
	s, _ := OpenStore(t.TempDir())
	defer s.Close()
	r := rand.New(rand.NewPCG(261, 8))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 300, 50)))(t)
	id := df245Must(s.AdjCreate(df261Def(src, "text"), AdjRefreshOptions{}))(t).ID
	var mu sync.Mutex
	want := map[uint64]int{}
	count := func(m df261Model) (n int) {
		for _, e := range m {
			n += b2i(e.from == "a")
		}
		return n
	}
	want[2] = count(m)
	ctx, stop := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for ctx.Err() == nil {
				n := 0
				ans, err := s.AdjSelect(context.Background(), id, 0, AdjQuery{Vertex: IndexText("a")}, func(AdjEdge) error { n++; return nil })
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				if w, ok := want[ans.Source.Gen]; !ok || w != n {
					t.Errorf("generation %d has %d edges, want %d (%v)", ans.Source.Gen, n, w, ok)
				}
				mu.Unlock()
			}
		})
	}
	for i := range 25 {
		b := df261Batch(r, m, "text", 15, 50)
		mu.Lock()
		root, err := s.RecordsCommit(src, b)
		if err == nil {
			want[root.Root.Gen] = count(m)
		}
		mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 {
			df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
		}
	}
	stop()
	wg.Wait()
}

// The server and owners: an index is its owner's, and so is what it names.
func TestDF261Server(t *testing.T) {
	s := newTestStore(t)
	srv, _ := newTestServerAndSignerFor(t, s)
	h := httptest.NewServer(srv)
	t.Cleanup(h.Close)
	c := syncClientConfig{Endpoint: h.URL, Creds: srv.creds, Region: "us-east-1"}
	df231Owner(t, s, "a")
	df231Owner(t, s, "b")
	ca, cb := df231At(c, "a"), df231At(c, "b")
	call := func(c syncClientConfig, method, op string, q url.Values, body, out any) error {
		_, err := df239Call(c, method, zeros3RecordsPrefix+op, q, body, out)
		return err
	}
	var src RecordsRoot
	mustOK(t, call(ca, "POST", "create", nil, nil, &src))
	batch := func(ops ...RecordOp) {
		t.Helper()
		mustOK(t, call(ca, "POST", "batch", url.Values{"id": {src.ID}}, RecordBatch{Ops: ops}, nil))
	}
	batch(df246Put("1", `{"s":"a","d":"b","l":"x","w":1}`), df246Put("2", `{"s":"a","d":"c","w":2}`), df246Put("3", `{"s":"c","d":"a","l":"x","w":3}`))
	def := df261Def(src.ID, "text")
	var res AdjResult
	mustOK(t, call(ca, "POST", "adjacency/create", url.Values{"id": {src.ID}}, def, &res))
	if o := s.ownerOf("records", res.ID); o == nil || o.rec.Name != "a" || res.State.Records != 3 {
		t.Fatalf("%+v", res)
	}
	var page struct {
		Edges []map[string]any
		Rows  int
		Match string
	}
	at := url.Values{"id": {res.ID}}
	query := func(c syncClientConfig, op, q string, out any) error {
		page.Edges = nil
		return call(c, "GET", "adjacency/"+op, url.Values{"id": {res.ID}, "q": {q}}, nil, out)
	}
	mustOK(t, query(ca, "edges", `{"vertex":"a","labels":[{"missing":true}]}`, &page))
	if page.Rows != 1 || page.Edges[0]["edge"] != "2" || page.Edges[0]["to"] != "c" || page.Match != "generation" {
		t.Fatalf("%+v", page)
	}
	mustOK(t, query(ca, "edges", `{"vertex":"a","in":true,"values":true,"where":{"op":"eq","args":[{"field":"w"},{"value":3}]}}`, &page))
	if page.Rows != 1 || page.Edges[0]["record"] == nil {
		t.Fatalf("%+v", page)
	}
	var deg AdjDegree
	mustOK(t, query(ca, "degree", `{"vertex":"a"}`, &deg))
	if deg.Out != 2 || deg.In != 1 {
		t.Fatalf("%+v", deg)
	}
	mustOK(t, query(ca, "degree", `{"vertex":"a","labels":["absent"]}`, &deg))
	if deg.Out != 0 || deg.In != 0 {
		t.Fatalf("%+v", deg)
	}
	for _, op := range []string{"show", "verify", "list"} {
		mustOK(t, call(ca, "GET", "adjacency/"+op, map[bool]url.Values{true: nil, false: at}[op == "list"], nil, nil))
	}
	for _, x := range [][2]string{{`{"vertex":7}`, "InvalidArgument"}, {`{}`, "InvalidArgument"}, {`{"vertex":"a","after":"x"}`, "InvalidToken"}, {`{"vertex":"a","where":{"field":"nothing"}}`, "InvalidArgument"}} {
		if err := query(ca, "edges", x[0], nil); err == nil || !strings.Contains(err.Error(), x[1]) {
			t.Errorf("%s: %v", x[0], err)
		}
	}
	if err := call(ca, "GET", "adjacency/show", url.Values{"id": {src.ID}}, nil, nil); err == nil || !strings.Contains(err.Error(), "NotAnIndex") {
		t.Error(err)
	}
	// Another owner.
	df231Refused(t, "another owner's index", query(cb, "edges", `{"vertex":"a"}`, nil))
	df231Refused(t, "an index of another owner's collection", call(cb, "POST", "adjacency/create", url.Values{"id": {src.ID}}, def, nil))
	var list []AdjInfo
	mustOK(t, call(cb, "GET", "adjacency/list", nil, nil, &list))
	if len(list) != 0 {
		t.Fatalf("another owner lists %+v", list)
	}
	var file strings.Builder
	df245Must(s.RecordsExport(&file, res.ID, 0, 0))(t)
	var got RecordsImportResult
	resp, data, err := cb.signAndDo(t.Context(), http.MethodPost, zeros3RecordsPrefix+"import?as_new=1", []byte(file.String()), nil)
	mustOK(t, err)
	if resp.StatusCode != 200 || json.Unmarshal(data, &got) != nil {
		t.Fatalf("import: %d %s", resp.StatusCode, data)
	}
	for _, op := range []string{"edges", "degree"} {
		df231Refused(t, "an index that names another owner's collection", call(cb, "GET", "adjacency/"+op, url.Values{"id": {got.ID}, "q": {`{"vertex":"a"}`}}, nil, nil))
	}
	df231Refused(t, "its refresh", call(cb, "POST", "adjacency/refresh", url.Values{"id": {got.ID}}, nil, nil))
	batch(df246Put("4", `{"s":"a","d":"b","w":4}`))
	if err := query(ca, "edges", `{"vertex":"a","bridge":-1}`, nil); err == nil || !strings.Contains(err.Error(), "IndexStale") {
		t.Errorf("stale: %v", err)
	}
	mustOK(t, call(ca, "POST", "adjacency/refresh", at, nil, &res))
	if res.How != "refreshed" {
		t.Errorf("%+v", res)
	}
	mustOK(t, call(ca, "POST", "adjacency/prune", at, nil, nil))
}

func TestDF261CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := filepath.Join(t.TempDir(), "s")
	s := df245Must(OpenStore(dir))(t)
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, &RecordBatch{Ops: []RecordOp{df246Put("1", `{"s":1,"d":2,"l":"x"}`), df246Put("2", `{"s":1,"d":3,"l":"y"}`)}}))(t)
	mustOK(t, s.Close())
	run := func(want int, args ...string) string {
		t.Helper()
		out, errOut, code := runZeros3CLI(t, bin, append(append([]string{"records", "adjacency"}, args...), "-store", dir)...)
		if code != want {
			t.Fatalf("%q: exit %d, want %d: %s %s", args, code, want, out, errOut)
		}
		return out
	}
	var res AdjResult
	mustOK(t, json.Unmarshal([]byte(run(0, "create", src, "-from", "s:int", "-to", "d:int", "-label", "l:text")), &res))
	if out := run(0, "edges", res.ID, "1", "-label", `"y"`); out != `{"edge":"2","from":1,"to":3,"label":"y"}`+"\n" {
		t.Fatal(out)
	}
	if out := run(0, "edges", res.ID, "2", "-in", "-plan", "scan"); !strings.Contains(out, `"edge":"1"`) {
		t.Fatal(out)
	}
	if out := run(0, "degree", res.ID, "1"); !strings.Contains(out, `"out": 2`) {
		t.Fatal(out)
	}
	if out := run(0, "verify", res.ID); !strings.Contains(out, `"edges": 2`) {
		t.Fatal(out)
	}
	run(0, "list", src)
	run(0, "show", res.ID)
	run(0, "refresh", res.ID, "-rebuild")
	run(0, "prune", res.ID)
	run(1, "edges", src, "1")
	run(2, "edges", res.ID)
}

// Where packs are remote the pages of many vertices are read before the first of them is given, in few requests, and damage on the way ends the answer.
func TestDF261Remote(t *testing.T) {
	df261Set(t, 1200, 1200, 1<<19)
	dir := t.TempDir()
	s := df245Must(OpenStore(dir))(t)
	r := rand.New(rand.NewPCG(261, 10))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "text", 6000, 4000)))(t)
	id := df245Must(s.AdjCreate(df261Def(src, "text"), AdjRefreshOptions{}))(t).ID
	mustOK(t, s.Close())
	net := df255Cold(t, dir, true)
	s = df255Fresh(t, dir, net)
	defer func() { s.Close(); closeRemoteStore(dir) }()
	x := df245Must(s.AdjOpen(id, 0))(t)
	defer x.Close()
	var nums []uint64
	want, edges := 0, 0
	for n := uint64(0); n < uint64(x.st.Named) && len(nums) < adjAhead; n += 5 {
		nums = append(nums, n)
	}
	names := df245Must(x.Names(t.Context(), nums))(t)
	for _, e := range m {
		want += b2i(slices.Contains(names, IndexText(e.from.(string))))
	}
	pages, before := x.Pages.Load(), int64(0) // read when the first vertex is given
	ask := func() error {
		edges, before = 0, 0
		return x.Expand(t.Context(), false, nums, nil, func(i int, it *AdjIter) error {
			if edges == 0 {
				before = x.Pages.Load() - pages
			}
			for it.Next() {
				edges++
			}
			return nil
		})
	}
	mustOK(t, ask())
	if gets := net.gets.Load(); edges != want || before < 20 || gets == 0 || gets > 15 {
		t.Fatalf("%d edges, want %d; %d of %d pages were read ahead, %d requests", edges, want, before, x.Pages.Load()-pages, gets)
	}
	closeRemoteStore(dir)
	s.purgeReadCaches()
	s.vols.adj = adjCache{}
	net.bad.Store(true)
	if err := ask(); err == nil {
		t.Fatal("damage on the way is not seen")
	}
	net.bad.Store(false)
	closeRemoteStore(dir)
	mustOK(t, ask())
	if edges != want {
		t.Fatalf("%d edges, want %d", edges, want)
	}
}

// An end that is no small number turns an index by numbers into one by names; a difference as large as the source is built anew; and when most names came one by one, they get numbers in order again.
func TestDF261Anew(t *testing.T) {
	s := df245Must(OpenStore(t.TempDir()))(t)
	defer s.Close()
	r := rand.New(rand.NewPCG(261, 11))
	m := df261Model{}
	src := df245Must(s.RecordsCreate(""))(t).ID
	df245Must(s.RecordsCommit(src, df261Batch(r, m, "small", 400, 60)))(t)
	id := df245Must(s.AdjCreate(df261Def(src, "int"), AdjRefreshOptions{}))(t).ID
	put := func(ops ...RecordOp) { df245Must(s.RecordsCommit(src, &RecordBatch{Ops: ops}))(t) }
	m["far"] = df261Edge{from: int64(-5), to: int64(6), label: nil, weight: 1, note: nil}
	put(df246Put("far", string(m["far"].json())))
	if _, err := s.AdjSelect(t.Context(), id, 0, AdjQuery{Vertex: IndexInt64(6)}, func(AdjEdge) error { return nil }); !errors.Is(err, errAdjStale) {
		t.Fatalf("a bridge to an end that is no number: %v", err)
	}
	res := df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	if res.How != "rebuilt" || res.State.Form != adjNames || res.State.New != 0 {
		t.Fatalf("%+v", res)
	}
	df261Agree(t, "by names", s, id, 0, m, "wide", r, "index")
	var ops []RecordOp
	for i := range 600 {
		k := fmt.Sprint("more", i)
		m[k] = df261Edge{from: int64(1000 + i), to: int64(-i), label: "x", weight: 1, note: nil}
		ops = append(ops, df246Put(k, string(m[k].json())))
	}
	put(ops...)
	if res = df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t); res.How != "rebuilt" {
		t.Fatalf("%+v", res)
	}
	df261Agree(t, "after many", s, id, 0, m, "wide", r, "index")
	put(df246Put("far", string(m["far"].json())), RecordOp{Op: "delete", Key: "more1"})
	delete(m, "more1")
	if res = df245Must(s.AdjRefresh(id, AdjRefreshOptions{Rebuild: true}))(t); res.How != "rebuilt" || res.State.Records != int64(len(m)) {
		t.Fatalf("%+v", res)
	}
	df245Must(s.AdjVerify(t.Context(), id, 0))(t)
	// Everything goes, and something comes.
	ops = nil
	for k := range m {
		ops = append(ops, RecordOp{Op: "delete", Key: k})
	}
	put(ops...)
	df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	df245Must(s.AdjVerify(t.Context(), id, 0))(t)
	m = df261Model{"one": {from: int64(3), to: int64(3), label: "self", weight: 2, note: nil}}
	put(df246Put("one", string(m["one"].json())))
	df245Must(s.AdjRefresh(id, AdjRefreshOptions{}))(t)
	df261Agree(t, "one loop", s, id, 0, m, "wide", r, "index")
}
