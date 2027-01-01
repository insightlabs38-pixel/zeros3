package main

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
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

func df250Raw(v []float32) (b []byte) {
	for _, x := range v {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(x))
	}
	return b
}

func df250JSON(v []float32) json.RawMessage { b, _ := json.Marshal(v); return b }

// df250Distance is the reference: sums of small multiples of 1/2 are exact in any order, so it shares nothing with the engine's lanes.
func df250Distance(metric string, a, b []float32) (float64, bool) {
	var d2, ab, aa, bb float64
	for i := len(a) - 1; i >= 0; i-- {
		x, y := float64(a[i]), float64(b[i])
		d2, ab, aa, bb = d2+(x-y)*(x-y), ab+x*y, aa+x*x, bb+y*y
	}
	switch metric {
	case "l2sq":
		return d2, true
	case "ip":
		return 0 - ab, true
	}
	return 1 - max(-1, min(1, ab/(math.Sqrt(aa)*math.Sqrt(bb)))), aa > 0 && bb > 0
}

// df250Graph is a graph in memory: each node's nearest, and some at random.
type df250Graph struct {
	key   []string
	vec   [][]float32
	to    [][]uint32
	start uint32
	at    map[string]uint32
	noise float64 // of measure
	hurt  func(to []uint32) []uint32
	q     nearVector // of the request
	cost  int64      // that it says it had to read
	told  map[uint32]bool
}

func df250GraphOf(r *rand.Rand, keys []string, vecs [][]float32, near, far int) *df250Graph {
	g := &df250Graph{key: keys, vec: vecs, at: map[string]uint32{}}
	type nb struct {
		d float64
		n uint32
	}
	for i := range vecs {
		g.at[keys[i]] = uint32(i)
		var l []nb
		for j := range vecs {
			if j != i {
				d := 0.0
				for k, x := range vecs[i] {
					y := float64(x - vecs[j][k])
					d += y * y
				}
				l = append(l, nb{d, uint32(j)})
			}
		}
		slices.SortFunc(l, func(a, b nb) int { return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(a.n, b.n)) })
		var to []uint32
		for _, x := range l[:min(near, len(l))] {
			to = append(to, x.n)
		}
		for range far {
			to = append(to, uint32(r.IntN(len(vecs))))
		}
		g.to = append(g.to, to)
	}
	for i := range g.to { // and back: no row is without a way to it
		for _, n := range g.to[i][:min(near, len(g.to[i]))] {
			if !slices.Contains(g.to[n], uint32(i)) && len(g.to[n]) < 4*near {
				g.to[n] = append(g.to[n], uint32(i))
			}
		}
	}
	return g
}

func (g *df250Graph) nodes() int                          { return len(g.key) }
func (g *df250Graph) entries() ([]uint32, error)          { return []uint32{g.start}, nil }
func (g *df250Graph) Close() error                        { return nil }
func (g *df250Graph) read() int64                         { return g.cost }
func (g *df250Graph) node(k string) (uint32, bool, error) { n, ok := g.at[k]; return n, ok, nil }
func (g *df250Graph) keys(of []uint32, out []string) error {
	for i, n := range of {
		out[i] = g.key[n]
		if g.told != nil && g.told[n] { // asked again, it names the next row
			out[i] = g.key[(int(n)+1)%len(g.key)]
		} else if g.told != nil {
			g.told[n] = true
		}
	}
	return nil
}
func (g *df250Graph) links(of []uint32, each func(int, []uint32) error) error {
	for i, n := range of {
		to := g.to[n]
		if g.hurt != nil {
			to = g.hurt(to)
		}
		if err := each(i, to); err != nil {
			return err
		}
	}
	return nil
}
func (g *df250Graph) measure(of []uint32, out []float64) (bool, error) {
	for i, n := range of {
		d, _ := df250Distance(g.q.metric, g.q.v, g.vec[n])
		out[i] = d * (1 + g.noise*float64(int(n%7)-3))
	}
	return g.noise == 0, nil
}

// df250Priced says another price for each row.
type df250Priced struct {
	nearVectors
	each int64
}

func (x *df250Priced) price(rows int64) int64 { return rows * x.each }

// df250Use gives requests the graph g. exact is nearExact; set is nearSetRows, 0: no set is made; price is that of a row.
func df250Use(t *testing.T, g *df250Graph, exact, set, price int64) {
	was, v, x, n, j, sp := nearGraphOf, nearVectorsOf, nearExact, nearSetRows, nearJudge, nearSparse
	t.Cleanup(func() {
		nearGraphOf, nearVectorsOf, nearExact, nearSetRows, nearJudge, nearSparse = was, v, x, n, j, sp
	})
	nearSparse = math.MaxInt64 // the collections are small
	nearVectorsOf = func(r *nearRun, f *tqField) (nearVectors, error) {
		y, err := v(r, f)
		return &df250Priced{y, price}, err
	}
	if nearExact, nearSetRows = exact, set; set == 0 {
		nearJudge = 0 // however few rows there are, they are judged one by one
	}
	nearGraphOf = func(r *nearRun, _ *tqField) (nearGraph, string, error) {
		x := *g
		x.q = nearVector{metric: r.q.Metric}
		err := json.Unmarshal(r.q.Vector, &x.q.v)
		return &x, "", err
	}
}

type df250Line struct {
	D   float64 `json:"distance"`
	Row map[string]json.RawMessage
}

func df250Lines(t *testing.T, res *NearestResult) (l []df250Line) {
	t.Helper()
	for _, x := range res.Rows {
		var y df250Line
		mustOK(t, json.Unmarshal(x, &y))
		l = append(l, y)
	}
	return l
}

// Random rows, expressions, metrics and ways to find the rows, at a generation that is not the head any more: exact answers equal the
// reference, row by row and distance by distance; approximate ones have no row that is not selected, none that is measured wrongly, and as many as there are.
func TestDF250NearestModel(t *testing.T) {
	s := newTestStore(t)
	paths := map[string]int{}
	defer func(n int64) { nearSplit = n }(nearSplit)
	fields := append(slices.Clone(df247Fields), tqField{Name: "vec", Type: TypedType{Kind: TypedBinary}})
	for seed := range 6 {
		r := rand.New(rand.NewPCG(uint64(seed), 250))
		ref := df247Table(r, 30+seed*50)
		dim := 1 + r.IntN(9)
		vec := func() []float32 {
			v := make([]float32, dim)
			for i := range v {
				v[i] = float32(r.IntN(7)-3) / 2
			}
			return v
		}
		vecs := map[string][]float32{}
		lines := map[string]string{}
		for _, k := range ref.keys {
			j := string(ref.rows[k].json())
			switch r.IntN(9) {
			case 0: // missing
			case 1:
				j = strings.TrimSuffix(j, "}") + `,"vec":null}`
			default:
				vecs[k] = vec()
				j = strings.TrimSuffix(j, "}") + `,"vec":"` + base64.StdEncoding.EncodeToString(df250Raw(vecs[k])) + `"}`
			}
			lines[k] = strings.Replace(j, "{,", "{", 1)
		}
		root, err := s.RecordsCreate("")
		mustOK(t, err)
		b, tb := &RecordBatch{}, &TypedBatch{}
		for _, k := range ref.keys {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: []byte(lines[k])})
			tb.Raw = append(tb.Raw, json.RawMessage(strings.Replace(`{"op":"put","row":{"id":`+string(df247JSON("id", k))+`,`+lines[k][1:]+`}`, ",}", "}", 1)))
		}
		res, err := s.RecordsCommit(root.ID, b)
		mustOK(t, err)
		at := RecordsAt{ID: root.ID, Generation: res.Root.Gen}
		x := &TypedSchema{}
		text := `{"key":["id"],"fields":[`
		for i, f := range fields {
			text += fmt.Sprintf(`%s{"name":%q,"type":%q,"nullable":%t,"optional":%t}`, map[bool]string{true: ","}[i > 0], f.Name, f.Type, i > 0, i > 0)
		}
		mustOK(t, x.UnmarshalJSON([]byte(text+"]}")))
		tr, err := s.TypedCreate(x, "")
		mustOK(t, err)
		tres, err := s.TypedCommit(tr.ID, tb)
		mustOK(t, err)
		tat := RecordsAt{ID: tr.ID, Generation: tres.Root.Gen}
		df247Index(t, s, tr.ID, false, IndexField{Path: "qty"})
		df247Index(t, s, tr.ID, false, IndexField{Path: "city"}, IndexField{Path: "price", Desc: true})
		// What comes after is not in the answers: rows that would be nearest, and rows that are gone.
		_, err = s.RecordsCommit(root.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "k000", Value: []byte("no JSON")}, {Op: "delete", Key: ref.keys[3]}}})
		mustOK(t, err)
		_, err = s.TypedCommit(tr.ID, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"delete","key":[` + string(df247JSON("id", ref.keys[3])) + `]}`)}})
		mustOK(t, err)
		// The graph has the rows with a vector.
		var gk []string
		var gv [][]float32
		for _, k := range ref.keys {
			if v := vecs[k]; v != nil {
				sk := k
				if x := TypedBytes(k); true {
					sk = typedPartRow + string(TypedAppendOrder(nil, TypedType{Kind: TypedText}, &x))
				}
				gk, gv = append(gk, sk), append(gv, v)
			}
		}
		g := df250GraphOf(r, gk, gv, 6, 2)
		plain := &df250Graph{key: nil, vec: gv, to: g.to, at: map[string]uint32{}}
		for i, k := range gk {
			v, _, _ := typedReadOrder([]byte(k[1:]), TypedType{Kind: TypedText})
			plain.key = append(plain.key, string(v.B))
			plain.at[string(v.B)] = uint32(i)
		}
		for n := range 120 {
			nearSplit = []int64{1, 1 << 40}[r.IntN(2)] // a pass in parts, and whole
			q := RecordsNearest{Version: 1, From: at, Fields: fields, Near: "vec", Metric: []string{"l2sq", "cosine", "ip"}[r.IntN(3)], K: []int{1, 3, 10, 400}[r.IntN(4)]}
			qv := vec()
			use := plain
			if n%3 > 0 {
				q.From, q.Fields, use = tat, nil, g
			}
			if q.Metric == "cosine" {
				qv[0] = 1
			}
			q.Vector = df250JSON(qv)
			e, truth := df247Expr(r, 3)
			if r.IntN(10) > 0 {
				q.Where = &e
			} else {
				truth = func(df247Row) int { return 1 }
			}
			if n%5 == 0 {
				q.Index = "none"
			}
			q.Select = []string{"id", "qty"}
			if q.Approximate = n%2 == 0; q.Approximate {
				q.Effort = []int{0, 1, 300}[r.IntN(3)]
				use.noise, use.start = []float64{0, 0.1}[r.IntN(2)], uint32(r.IntN(len(gk)))
				df250Use(t, use, r.Int64N(2), []int64{0, 1 << 20}[r.IntN(2)], []int64{20, 2000}[r.IntN(2)]) // walks that are given up, and others
			}
			type hit struct {
				d float64
				k string
			}
			var want []hit
			without := int64(0)
			all := map[string]float64{}
			for _, k := range ref.keys {
				if truth(ref.rows[k]) != 1 {
					continue
				}
				if v := vecs[k]; v != nil {
					if d, ok := df250Distance(q.Metric, qv, v); ok {
						want, all[k] = append(want, hit{d, k}), d
						continue
					}
				}
				without++
			}
			slices.SortFunc(want, func(a, b hit) int { return cmp.Or(cmp.Compare(a.d, b.d), strings.Compare(a.k, b.k)) })
			text, _ := json.Marshal(q)
			res, err := s.RecordsNearest(t.Context(), &q)
			if err != nil {
				t.Fatalf("seed %d: %s: %v", seed, text, err)
			}
			paths[res.Stats.Path+" by "+res.Stats.Rows.Path]++
			if res.Stats.Judged > 0 {
				paths["judged"]++
			}
			got := df250Lines(t, res)
			if len(got) != min(q.K, len(want)) || !q.Approximate && !res.Complete {
				t.Fatalf("seed %d: %s: %d rows of %d, %+v", seed, text, len(got), len(want), res.Stats)
			}
			if res.Complete && (res.Stats.Without != without || res.Stats.Measured != int64(len(want)) || res.Stats.Matches != without+int64(len(want))) {
				t.Fatalf("seed %d: %s: %d with and %d without a vector: %+v", seed, text, len(want), without, res.Stats)
			}
			was := hit{math.Inf(-1), ""}
			for i, x := range got {
				var k string
				mustOK(t, json.Unmarshal(x.Row["id"], &k))
				d, ok := all[k]
				if !ok || d != x.D {
					t.Fatalf("seed %d: %s: row %q at %v, selected %t at %v (%s)", seed, text, k, x.D, ok, d, res.Stats.Path)
				}
				if cmp.Or(cmp.Compare(was.d, d), strings.Compare(was.k, k)) >= 0 {
					t.Fatalf("seed %d: %s: %q after %q", seed, text, k, was.k)
				}
				was = hit{d, k}
				if res.Complete && k != want[i].k {
					t.Fatalf("seed %d: %s: row %d is %q, want %q", seed, text, i, k, want[i].k)
				}
				q, ok := ref.rows[k]["qty"]
				if raw := x.Row["qty"]; ok != (raw != nil) || ok && string(raw) != string(df247JSON("qty", q)) {
					t.Fatalf("seed %d: %s: row %q has qty %s, want %v", seed, text, k, raw, q)
				}
			}
		}
	}
	t.Log(paths)
	for _, p := range []string{"exact by all", "exact by index", "exact by keys", "walk by all", "judged", "walk, exact by all"} {
		if paths[p] == 0 {
			t.Errorf("no query went %q: %v", p, paths)
		}
	}
}

// df250Clusters is a typed collection of rows around centres, group g at 10g on every axis, and tenth, which has nothing to do with where
// they are; and a graph of near links alone, which does not lead from one group to another.
func df250Clusters(t *testing.T, s *Store, n, groups, dim int) (RecordsAt, [][]float32, *df250Graph) {
	t.Helper()
	r := rand.New(rand.NewPCG(1, 250))
	x := &TypedSchema{}
	mustOK(t, x.UnmarshalJSON([]byte(`{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"grp","type":"int32"},{"name":"tenth","type":"int32"},{"name":"vec","type":"binary","nullable":true}]}`)))
	root, err := s.TypedCreate(x, "")
	mustOK(t, err)
	b := &TypedBatch{}
	var keys []string
	var vecs [][]float32
	for i := range n {
		v := make([]float32, dim)
		for j := range v {
			v[j] = float32(10*(i%groups)) + float32(r.IntN(64))/16
		}
		id := TypedInt(int64(i))
		keys, vecs = append(keys, typedPartRow+string(TypedAppendOrder(nil, TypedType{Kind: TypedInt64}, &id))), append(vecs, v)
		b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"insert","row":{"id":%d,"grp":%d,"tenth":%d,"vec":%q}}`, i, i%groups, i/groups%10, base64.StdEncoding.EncodeToString(df250Raw(v)))))
	}
	res, err := s.TypedCommit(root.ID, b)
	mustOK(t, err)
	return RecordsAt{ID: root.ID, Generation: res.Root.Gen}, vecs, df250GraphOf(r, keys, vecs, 10, 0)
}

// The filter takes away the part of the graph that the vector and the graph's own start are in. Whatever way the walk goes, it
// gets to the others, measures fewer rows than the exact way would, and finds nearly all.
func TestDF250Correlation(t *testing.T) {
	s := newTestStore(t)
	const n, groups = 3000, 6
	at, vecs, g := df250Clusters(t, s, n, groups, 6)
	df247Index(t, s, at.ID, false, IndexField{Path: "grp"})
	g.start = 0 // of group 0
	r := rand.New(rand.NewPCG(2, 250))
	for _, c := range []struct {
		where string
		in    func(grp, tenth int) bool
	}{{`{"field":"grp","op":"ge","value":1}`, func(g, _ int) bool { return g >= 1 }}, {`{"field":"grp","op":"eq","value":5}`, func(g, _ int) bool { return g == 5 }},
		{`{"field":"grp","op":"in","values":[2,4]}`, func(g, _ int) bool { return g == 2 || g == 4 }},
		{`{"field":"tenth","op":"eq","value":3}`, func(_, x int) bool { return x == 3 }}} {
		for _, set := range []int64{0, 1 << 20} { // rows judged as they are met; a set
			hit, total, exact, walked := 0, 0, 0, int64(0)
			for range 12 {
				q := RecordsNearest{Version: 1, From: at, Near: "vec", Metric: "l2sq", K: 10, Approximate: true, Where: &QueryExpr{}}
				qv := slices.Clone(vecs[r.IntN(n/groups)*groups])
				mustOK(t, json.Unmarshal([]byte(c.where), q.Where))
				qv[0] += 0.01
				q.Vector = df250JSON(qv)
				df250Use(t, g, 1, set, 200)
				res, err := s.RecordsNearest(t.Context(), &q)
				mustOK(t, err)
				q.Approximate = false
				truth, err := s.RecordsNearest(t.Context(), &q)
				mustOK(t, err)
				if !truth.Complete || len(truth.Rows) != 10 || len(res.Rows) != 10 {
					t.Fatalf("%s: %d and %d rows", c.where, len(truth.Rows), len(res.Rows))
				}
				for _, x := range df250Lines(t, res) {
					g, _ := strconv.Atoi(string(x.Row["grp"]))
					if y, _ := strconv.Atoi(string(x.Row["tenth"])); !c.in(g, y) {
						t.Fatalf("%s gave a row of group %d, %d", c.where, g, y)
					}
				}
				for _, x := range res.Rows {
					total++
					if slices.ContainsFunc(truth.Rows, func(y json.RawMessage) bool { return string(x) == string(y) }) {
						hit++
					}
				}
				if res.Complete {
					exact++
					if fmt.Sprintf("%s", res.Rows) != fmt.Sprintf("%s", truth.Rows) {
						t.Fatalf("%s: complete, and another answer", c.where)
					}
				}
				if !res.Complete && res.Stats.Rounds < 2 { // one list says nothing of what a longer one finds
					t.Fatalf("%s: %+v", c.where, res.Stats)
				}
				if (set == 0) != (res.Stats.Judged > 0) || res.Stats.Walked > res.Stats.Matches {
					t.Fatalf("%s: %+v", c.where, res.Stats)
				}
				walked += res.Stats.Walked
			}
			if set > 0 { // few rows, or cheap ones: no walk
				sparse, price := nearSparse, nearExact
				q := RecordsNearest{Version: 1, From: at, Near: "vec", Metric: "l2sq", K: 10, Approximate: true, Where: &QueryExpr{}, Vector: df250JSON(vecs[0])}
				mustOK(t, json.Unmarshal([]byte(c.where), q.Where))
				for _, x := range [][2]int64{{1, price}, {sparse, 1 << 40}} {
					nearSparse, nearExact = x[0], x[1]
					if res, err := s.RecordsNearest(t.Context(), &q); err != nil || res.Stats.Path != "exact" || !res.Complete {
						t.Fatalf("%s: %+v %v", c.where, res, err)
					}
				}
				nearSparse, nearExact = sparse, price
			}
			t.Logf("%s set %t: recall %d of %d, %d exact, %d walked", c.where, set > 0, hit, total, exact, walked/12)
			if hit < total*85/100 || exact == 12 {
				t.Errorf("%s: recall %d of %d, %d of 12 exact", c.where, hit, total, exact)
			}
		}
	}
}

// A graph whose distances are estimates leads to more rows than are asked for, and the rows say which are nearest.
func TestDF250Estimates(t *testing.T) {
	s := newTestStore(t)
	at, vecs, g := df250Clusters(t, s, 1800, 3, 6)
	g.noise = 0.05 // up to 15% either way
	hit, total := 0, 0
	for i := range 30 {
		q := RecordsNearest{Version: 1, From: at, Near: "vec", Metric: "l2sq", K: 10, Vector: df250JSON(vecs[i*7]), Where: &QueryExpr{Field: "tenth", Op: "lt", Value: json.RawMessage("8")}}
		truth, err := s.RecordsNearest(t.Context(), &q)
		mustOK(t, err)
		q.Approximate = true
		df250Use(t, g, 1, 1<<20, 1000)
		res, err := s.RecordsNearest(t.Context(), &q)
		mustOK(t, err)
		for _, x := range res.Rows {
			if total++; slices.ContainsFunc(truth.Rows, func(y json.RawMessage) bool { return string(x) == string(y) }) {
				hit++
			}
		}
	}
	if t.Logf("%d of %d", hit, total); total != 300 || hit < 290 {
		t.Fatalf("%d of %d rows found", hit, total)
	}
}

// What a graph says is not believed: names of rows that are not selected or not there, links to nowhere, distances that are wrong.
func TestDF250GraphDoubted(t *testing.T) {
	s := newTestStore(t)
	at, vecs, g := df250Clusters(t, s, 1200, 3, 4)
	q := func() *RecordsNearest {
		return &RecordsNearest{Version: 1, From: at, Near: "vec", Metric: "l2sq", K: 5, Approximate: true, Vector: df250JSON(vecs[0]), Where: &QueryExpr{Field: "grp", Op: "eq", Value: json.RawMessage("1")}}
	}
	for _, set := range []int64{0, 1 << 20} {
		df250Use(t, g, 1, set, 200)
		swapped := *g // nodes with each other's keys, and some without one
		swapped.key = slices.Clone(g.key)
		rand.New(rand.NewPCG(3, 3)).Shuffle(len(g.key), func(i, j int) { swapped.key[i], swapped.key[j] = swapped.key[j], swapped.key[i] })
		for i := range swapped.key {
			if i%5 == 0 {
				swapped.key[i] = ""
			}
		}
		df250Use(t, &swapped, 1, set, 200)
		res, err := s.RecordsNearest(t.Context(), q())
		mustOK(t, err)
		for _, x := range df250Lines(t, res) {
			id, _ := strconv.Atoi(string(x.Row["id"]))
			if d, _ := df250Distance("l2sq", vecs[0], vecs[id]); string(x.Row["grp"]) != "1" || d != x.D {
				t.Fatalf("row %s at %v, want %v", x.Row, x.D, d)
			}
		}
		out := *g
		out.hurt = func(to []uint32) []uint32 { return append(slices.Clone(to), 1200) }
		df250Use(t, &out, 1, set, 200)
		if _, err := s.RecordsNearest(t.Context(), q()); !errors.Is(err, errIndexCorrupt) {
			t.Fatalf("a link to nowhere: %v", err)
		}
		fickle := *g // the row that it names at last is not the one that was judged
		fickle.told = map[uint32]bool{}
		df250Use(t, &fickle, 1, set, 200)
		if _, err := s.RecordsNearest(t.Context(), q()); !errors.Is(err, errIndexCorrupt) {
			t.Fatalf("another row than the one judged: %v", err)
		}
		dear := *g // it had to read more than all rows cost
		dear.cost = 1 << 40
		df250Use(t, &dear, 1, set, 200)
		if res, err = s.RecordsNearest(t.Context(), q()); err != nil || !res.Complete || res.Stats.Path != "walk, exact" {
			t.Fatalf("a walk that costs too much: %+v %v", res, err)
		}
		cut := *g // no links at all
		cut.hurt = func([]uint32) []uint32 { return nil }
		df250Use(t, &cut, 1, set, 200)
		if res, err = s.RecordsNearest(t.Context(), q()); err != nil || !res.Complete || res.Stats.Path != "walk, exact" {
			t.Fatalf("a graph without links: %+v %v", res, err)
		}
	}
	gone := *g
	gone.key = slices.Clone(g.key)
	for i := range gone.key {
		gone.key[i] += "x"
	}
	none := q()
	none.Where = nil // every node is selected, and no row judged before the answer
	df250Use(t, &gone, 1, 0, 200)
	if _, err := s.RecordsNearest(t.Context(), none); !errors.Is(err, errIndexCorrupt) {
		t.Fatalf("rows that are not there: %v", err)
	}
	// Nobody looks at a graph without being allowed to; a walk ends with its request.
	df250Use(t, g, 1, 0, 200)
	nearGraphOf = func(*nearRun, *tqField) (nearGraph, string, error) {
		panic("asked for a graph")
	}
	x := q()
	x.Approximate = false
	_, err := s.RecordsNearest(t.Context(), x)
	mustOK(t, err)
	df250Use(t, g, 1, 0, 200)
	few := q()
	few.MaxRead = 300 // rows judged on the walk count
	if _, err := s.RecordsNearest(t.Context(), few); !errors.Is(err, errQueryBudget) || !strings.Contains(err.Error(), "judged") {
		t.Fatalf("more rows read than allowed: %v", err)
	}
	ctx, stop := context.WithCancel(t.Context())
	g.hurt = func(to []uint32) []uint32 { stop(); return to }
	if _, err := s.RecordsNearest(ctx, q()); !errors.Is(err, context.Canceled) {
		t.Fatalf("a request that is gone: %v", err)
	}
}

// Requests that are refused, over HTTP, and collections of another owner.
func TestDF250Refused(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	team, rival := df231At(c, "team"), df231At(c, "rival")
	make := func(at syncClientConfig) (id, index string) {
		t.Helper()
		var r df239Recs
		_, err := df239Call(at, "POST", zeros3RecordsPrefix+"typed/create", nil, []byte(`{"key":["id"],"fields":[{"name":"id","type":"int64"},{"name":"n","type":"int32"},{"name":"vec","type":"binary","nullable":true}]}`), &r)
		mustOK(t, err)
		var ops []string
		for i := range 20 {
			ops = append(ops, fmt.Sprintf(`{"op":"insert","row":{"id":%d,"n":%d,"vec":%q}}`, i, i%4, base64.StdEncoding.EncodeToString(df250Raw([]float32{float32(i), 1}))))
		}
		ops = append(ops, `{"op":"insert","row":{"id":100,"n":9,"vec":"AACAfwAAgD8="}}`, `{"op":"insert","row":{"id":101,"n":10,"vec":"AAAA"}}`) // infinite, and too short
		_, err = df239Call(at, "POST", zeros3RecordsPrefix+"typed/batch", map[string][]string{"id": {r.ID}}, []byte(`{"ops":[`+strings.Join(ops, ",")+`]}`), nil)
		mustOK(t, err)
		var x IndexResult
		_, err = df239Call(at, "POST", zeros3RecordsPrefix+"index-create", map[string][]string{"id": {r.ID}}, []byte(`{"source":"`+r.ID+`","fields":[{"path":"n"}]}`), &x)
		mustOK(t, err)
		return r.ID, x.ID
	}
	a, ai := make(team)
	b, bi := make(rival)
	ask := func(id, rest string) (string, error) {
		out, err := df239Call(team, "POST", zeros3RecordsPrefix+"nearest", nil, []byte(`{"version":1,"from":{"id":"`+id+`"},`+rest+`}`), nil)
		return string(out), err
	}
	const near = `"near":"vec","vector":[3.2,1],"metric":"l2sq"`
	where := `"where":{"field":"n","op":"eq","value":1}`
	out, err := ask(a, near+`,"k":2,"select":["id"],"index":"`+ai+`",`+where)
	if err != nil || !strings.Contains(out, `"rows":[{"distance":3.2399998283386253,"row":{"id":5}},{"distance":4.840000209808352,"row":{"id":1}}]`) || !strings.Contains(out, `"complete":true`) || !strings.Contains(out, `"path":"index"`) {
		t.Fatalf("%s %v", out, err)
	}
	out, err = ask(a, near+`,"k":2,"approximate":true,`+where)
	if err != nil || !strings.Contains(out, `"complete":true`) || !strings.Contains(out, "there is no index of vectors") || !strings.Contains(out, `"row":{"id":5,"n":1}`) {
		t.Fatalf("%s %v", out, err)
	}
	if out, err = ask(a, near+`,"k":2,"explain":true,`+where); err != nil || !strings.Contains(out, `"rows":[],`) {
		t.Fatalf("%s %v", out, err)
	}
	if out, err = ask(a, near+`,"k":2,"where":{"field":"n","op":"gt","value":50}`); err != nil || !strings.Contains(out, `"complete":true,"rows":[],`) {
		t.Fatalf("nothing selected: %s %v", out, err)
	}
	for rest, want := range map[string]string{
		near + `,"k":0`: "InvalidArgument", near + `,"k":5000`: "InvalidArgument", near: "InvalidArgument", near + `,"k":1,"kk":1`: "InvalidArgument",
		`"near":"vec","vector":[],"metric":"l2sq","k":1`:               "InvalidArgument",
		`"near":"vec","vector":[1,null],"metric":"l2sq","k":1`:         "InvalidArgument",
		`"near":"vec","vector":[1,1e39],"metric":"l2sq","k":1`:         "InvalidArgument",
		`"near":"vec","vector":[1,2],"metric":"l1","k":1`:              "InvalidArgument",
		`"near":"vec","vector":[0,0],"metric":"cosine","k":1`:          "InvalidArgument",
		`"near":"n","vector":[1,2],"metric":"l2sq","k":1`:              "InvalidArgument",
		`"near":"none","vector":[1,2],"metric":"l2sq","k":1`:           "InvalidArgument",
		`"near":"vec","vector":[1],"metric":"l2sq","k":1,` + where:     "RowsAreNotAsDeclared",
		`"near":"vec","vector":[1,2,3],"metric":"l2sq","k":1,` + where: "RowsAreNotAsDeclared",
		near + `,"k":1`: "RowsAreNotAsDeclared", // rows 100 and 101 are selected too
		near + `,"k":1,"where":{"field":"n","op":"eq","value":9}`:        "RowsAreNotAsDeclared",
		near + `,"k":1,"effort":9,` + where:                              "InvalidArgument",
		near + `,"k":1,"approximate":true,"graph":"` + ai + `",` + where: "InvalidArgument",
		near + `,"k":1,"where":{"field":"n","op":"eq","value":"x"}`:      "InvalidArgument",
		near + `,"k":1,"select":["id","id"],` + where:                    "InvalidArgument",
		near + `,"k":1,"max_read":5,"index":"none",` + where:             "QueryTooBroad",
		near + `,"k":1,"index":"` + bi + `",` + where:                    "NoSuchRecords",
		near + `,"k":1,"approximate":true,"graph":"` + bi + `",` + where: "NoSuchRecords",
	} {
		if out, err := ask(a, rest); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %s %v, want %s", rest, out, err, want)
		}
	}
	if out, err := ask(b, near+`,"k":1,`+where); err == nil || !strings.Contains(err.Error(), "NoSuchRecords") {
		t.Fatalf("team read the rival's: %s %v", out, err)
	}
}

// The summation is a part of the contract: lanes by place modulo 8, one rounding each.
func TestDF250Distance(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 250))
	for n := range 70 {
		a, b := make([]float32, n+1), make([]float32, n+1)
		for i := range a {
			a[i], b[i] = float32(r.NormFloat64()), float32(r.NormFloat64()*1e3)
		}
		lanes := func(term func(x, y float64) float64) float64 {
			var l [8]float64
			for lane := range l {
				for i := lane; i < len(a); i += 8 {
					x := term(float64(a[i]), float64(b[i]))
					l[lane] += x
				}
			}
			even, odd := (l[0]+l[4])+(l[2]+l[6]), (l[1]+l[5])+(l[3]+l[7])
			return even + odd
		}
		xy := lanes(func(x, y float64) float64 { return x * y })
		xx, yy := lanes(func(x, _ float64) float64 { return x * x }), lanes(func(_, y float64) float64 { return y * y })
		for metric, want := range map[string]float64{"l2sq": lanes(func(x, y float64) float64 { return (x - y) * (x - y) }), "ip": -xy, "cosine": 1 - xy/(math.Sqrt(xx)*math.Sqrt(yy))} {
			q := nearVector{metric, a}
			if d, ok, err := q.distance(df250Raw(b)); d != want || !ok || err != nil {
				t.Fatalf("%d numbers, %s: %v %t %v, want %v", n+1, metric, d, ok, err, want)
			}
		}
	}
	q := nearVector{"cosine", []float32{1, 2}}
	if _, ok, err := q.distance(make([]byte, 8)); ok || err != nil {
		t.Fatalf("no direction: %t %v", ok, err)
	}
}

func TestDF250CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	at, _, _ := df250Clusters(t, s, 60, 3, 2)
	mustOK(t, s.Close())
	f := filepath.Join(t.TempDir(), "q")
	mustOK(t, os.WriteFile(f, []byte(`{"near":"vec","vector":[0,0],"metric":"l2sq","k":3,"where":{"field":"grp","op":"eq","value":2},"select":["grp"]}`), 0o600))
	out, errOut, code := runZeros3CLI(t, bin, "records", "nearest", at.ID, f, "-store", dir)
	l := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(l) != 3 || !strings.Contains(errOut, `"complete":true`) || strings.Count(out, `"row":{"grp":2}}`) != 3 {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
}
