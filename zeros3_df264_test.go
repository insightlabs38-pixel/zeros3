package main

// Tests of section 16zz26 (DF264): graph analytics. The oracle computes from a list of edges as its definition says, by the plainest way there is (closures, Dijkstra over an array, floats to
// convergence, big integers), and shares nothing with the engine.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const df264Schema = `{"vertex_properties":[{"name":"n","type":"int64"}],"labels":[{"name":"A"},{"name":"B"},{"name":"S"}],
"edge_properties":[{"name":"w","type":"float64"},{"name":"d","type":"decimal(10,3)"},{"name":"k","type":"int64"},{"name":"body","type":"text"}],
"types":[{"name":"to"},{"name":"also"},{"name":"with","undirected":true}]}`

type df264Edge struct {
	id, from, to uint64
	typ          int // 0, 1, 2
	w            float64
	k            int64
}

type df264Graph struct {
	v map[uint64][]string // labels
	e []df264Edge
}

// df264Make is a graph of n vertices whose IDs are in some ranges, with hubs, loops, parallel edges, and vertices without edges.
func df264Make(r *rand.Rand, n, m int) *df264Graph {
	g := &df264Graph{v: map[uint64][]string{}}
	form := r.IntN(3)
	var ids []uint64
	for i := range n {
		id := uint64(i) // one after the other
		switch form {
		case 1: // ranges, with holes
			id = uint64(i%3)<<(20+r.IntN(2)) + uint64(i)*uint64(1+r.IntN(2))
		case 2: // anywhere
			id = r.Uint64N(1 << 61)
		}
		if _, dup := g.v[id]; dup {
			continue
		}
		var l []string
		for _, x := range []string{"A", "B"} {
			if r.IntN(3) > 0 {
				l = append(l, x)
			}
		}
		if r.IntN(20) == 0 {
			l = append(l, "S")
		}
		g.v[id] = l
		ids = append(ids, id)
	}
	if n == 0 {
		return g
	}
	slices.Sort(ids)
	near := r.IntN(2) == 0 // long ways
	for i := range m {
		a := r.IntN(len(ids))
		b := r.IntN(len(ids))
		if near {
			b = min(len(ids)-1, a+r.IntN(4))
			if r.IntN(12) == 0 {
				a, b = b, a
			}
		} else if r.IntN(4) == 0 {
			b = 0
		}
		e := df264Edge{id: uint64(i), from: ids[a], to: ids[b], typ: r.IntN(3), w: float64(r.IntN(30)) / 10, k: int64(r.IntN(5))}
		if len(g.e) > 0 && r.IntN(10) == 0 {
			e.from, e.to = g.e[len(g.e)-1].from, g.e[len(g.e)-1].to
		}
		g.e = append(g.e, e)
	}
	return g
}

func (g *df264Graph) batch(t testing.TB) *GraphBatch {
	b := &GraphBatch{}
	for id, l := range g.v {
		b.Ops = append(b.Ops, df264Op(t, fmt.Sprintf(`{"op":"insert","vertex":{"id":%d,"labels":%s}}`, id, df264List(l))))
	}
	slices.SortFunc(b.Ops, func(x, y GraphOp) int { return cmp.Compare(*x.Vertex.ID, *y.Vertex.ID) })
	for _, e := range g.e {
		b.Ops = append(b.Ops, df264Op(t, e.line("insert")))
	}
	return b
}

func (e df264Edge) line(op string) string {
	return fmt.Sprintf(`{"op":%q,"edge":{"id":%d,"type":%q,"from":%d,"to":%d,"properties":{"w":%v,"d":"%d.125","k":%d}}}`, op, e.id, []string{"to", "also", "with"}[e.typ], e.from, e.to, e.w, e.k, e.k)
}

func df264List(l []string) string {
	s := "["
	for i, x := range l {
		if i > 0 {
			s += ","
		}
		s += strconv.Quote(x)
	}
	return s + "]"
}

func df264Op(t testing.TB, s string) (o GraphOp) {
	t.Helper()
	if err := exactJSON([]byte(s), &o); err != nil {
		t.Fatal(err, s)
	}
	return o
}

// df264Arc is an edge in the way that it leads.
type df264Arc struct {
	from, to int
	w        float64
}

// arcs are what a request makes of the graph: its vertices by ID, and every way that an edge leads.
func (g *df264Graph) arcs(q *AnalyticsRequest) (ids []uint64, arcs []df264Arc) {
	for id, l := range g.v {
		if q.Labels == nil || slices.ContainsFunc(l, func(x string) bool { return slices.Contains(q.Labels, x) }) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, e := range g.e {
		name := []string{"to", "also", "with"}[e.typ]
		a, ok := slices.BinarySearch(ids, e.from)
		b, ok2 := slices.BinarySearch(ids, e.to)
		if !ok || !ok2 || q.Types != nil && !slices.Contains(q.Types, name) {
			continue
		}
		w := e.w
		switch q.Weight {
		case "d":
			w = float64(e.k) + .125
		case "k":
			w = float64(e.k)
		}
		x, y := df264Arc{a, b, w}, df264Arc{b, a, w}
		if q.Direction == "in" {
			x.from, x.to, y.from, y.to = b, a, a, b
		}
		if arcs = append(arcs, x); a != b && (q.Direction == "both" || e.typ == 2) {
			arcs = append(arcs, y)
		}
	}
	return ids, arcs
}

// df264Want gives values by vertex: of components an ID, else the number as JSON. errRange: a count is too large.
func df264Want(g *df264Graph, q *AnalyticsRequest) (map[uint64]string, []float64, error) {
	ids, arcs := g.arcs(q)
	n := len(ids)
	out := map[uint64]string{}
	var src []int
	for i, id := range ids {
		if slices.ContainsFunc(q.Sources, func(r GraphRef) bool { return r.id == id }) || q.SourceLabel != "" && slices.Contains(g.v[id], q.SourceLabel) {
			src = append(src, i)
		}
	}
	next := make([][]df264Arc, n)
	for _, a := range arcs {
		next[a.from] = append(next[a.from], a)
	}
	reach := func(s int, any bool) []bool {
		in := make([]bool, n)
		in[s] = true
		for l := []int{s}; len(l) > 0; {
			v := l[0]
			l = l[1:]
			for _, a := range arcs {
				if a.from == v && !in[a.to] {
					in[a.to], l = true, append(l, a.to)
				}
				if any && a.to == v && !in[a.from] {
					in[a.from], l = true, append(l, a.from)
				}
			}
		}
		return in
	}
	switch q.Algorithm {
	case "weak":
		for i := range ids {
			out[ids[i]] = fmt.Sprint(ids[slices.Index(reach(i, true), true)])
		}
	case "strong":
		to := make([][]bool, n)
		for i := range ids {
			to[i] = reach(i, false)
		}
		for i := range ids {
			for j := range ids {
				if to[i][j] && to[j][i] {
					out[ids[i]] = fmt.Sprint(ids[j])
					break
				}
			}
		}
	case "levels", "distances":
		d := make([]float64, n)
		for i := range d {
			d[i] = math.Inf(1)
		}
		for _, s := range src {
			d[s] = 0
		}
		done := make([]bool, n)
		for {
			v := -1
			for i := range d {
				if !done[i] && !math.IsInf(d[i], 1) && (v < 0 || d[i] < d[v]) {
					v = i
				}
			}
			if v < 0 {
				break
			}
			done[v] = true
			for _, a := range next[v] {
				w := a.w
				if q.Algorithm == "levels" {
					w = 1
				}
				d[a.to] = min(d[a.to], d[v]+w)
			}
		}
		for i, x := range d {
			if !math.IsInf(x, 1) && (q.Depth == 0 || x <= float64(q.Depth)) {
				out[ids[i]] = fmt.Sprint(x)
			}
		}
	case "multiply":
		slices.SortStableFunc(arcs, func(x, y df264Arc) int {
			return cmp.Or(cmp.Compare(x.to, y.to), cmp.Compare(x.from, y.from), cmp.Compare(x.w, y.w))
		})
		x := make([]*big.Int, n)
		f := make([]float64, n)
		for _, s := range src {
			x[s], f[s] = big.NewInt(1), 1
			if q.Semiring == "least" {
				x[s], f[s] = big.NewInt(0), 0
			}
		}
		for range max(q.Steps, 1) {
			y := make([]*big.Int, n)
			h := make([]float64, n)
			for _, a := range arcs {
				if x[a.from] == nil {
					continue
				}
				switch {
				case q.Semiring == "least":
					v := f[a.from] + 1
					if q.Weight != "" {
						v = f[a.from] + a.w
					}
					if y[a.to] == nil || v < h[a.to] {
						h[a.to] = v
					}
					y[a.to] = big.NewInt(0)
				default:
					if y[a.to] == nil {
						y[a.to] = new(big.Int)
						h[a.to] = f[a.from] * a.w
					} else {
						h[a.to] += float64(f[a.from] * a.w)
					}
					y[a.to].Add(y[a.to], x[a.from])
				}
			}
			x, f = y, h
			for _, v := range x {
				if v != nil && q.Semiring == "count" && q.Weight == "" && !v.IsUint64() {
					return nil, nil, errAnaRange
				}
			}
		}
		for i := range x {
			switch {
			case x[i] == nil:
			case q.Semiring == "" || q.Semiring == "reach":
				out[ids[i]] = "true"
			case q.Semiring == "count" && q.Weight == "":
				out[ids[i]] = x[i].String()
			default:
				out[ids[i]] = fmt.Sprint(f[i])
			}
		}
	case "pagerank":
		jump := make([]float64, n)
		for i := range jump {
			if jump[i] = 1 / float64(n); src != nil {
				jump[i] = 0
			}
		}
		for _, s := range src {
			jump[s] = 1 / float64(len(src))
		}
		total := make([]float64, n)
		for _, a := range arcs {
			if q.Weight == "" {
				a.w = 1
			}
			total[a.from] += a.w
		}
		x := slices.Clone(jump)
		for range 20000 {
			y := make([]float64, n)
			rest := 1.0
			for _, a := range arcs {
				if w := a.w; total[a.from] > 0 {
					if q.Weight == "" {
						w = 1
					}
					z := x[a.from] * *q.Damping * w / total[a.from]
					y[a.to] += z
					rest -= z
				}
			}
			change := 0.0
			for i := range y {
				y[i] += rest * jump[i]
				change += math.Abs(y[i] - x[i])
			}
			if x = y; change < 1e-15 {
				break
			}
		}
		return nil, x, nil
	}
	return out, nil, nil
}

func df264Ask(r *rand.Rand, g *df264Graph) *AnalyticsRequest {
	pick := func(l ...string) string { return l[r.IntN(len(l))] }
	q := &AnalyticsRequest{Algorithm: pick("weak", "strong", "levels", "distances", "pagerank", "multiply")}
	if r.IntN(3) == 0 {
		q.Types = []string{pick("to", "also", "with")}
		if r.IntN(2) == 0 {
			q.Types = []string{"with", "also"}
		}
	}
	if r.IntN(3) == 0 {
		q.Labels = [][]string{{"A"}, {"B"}, {"A", "B"}}[r.IntN(3)]
	}
	if q.Algorithm != "weak" {
		q.Direction = pick("", "out", "in", "both")
	}
	from := q.Algorithm != "weak" && q.Algorithm != "strong"
	if from && (q.Algorithm != "pagerank" || r.IntN(3) == 0) {
		if r.IntN(3) == 0 {
			q.SourceLabel = "S"
		} else if ids, _ := g.arcs(q); len(ids) > 0 {
			for range 1 + r.IntN(3) {
				q.Sources = append(q.Sources, GraphID(ids[r.IntN(len(ids))]))
			}
		} else {
			q.SourceLabel = "S"
		}
	}
	switch q.Algorithm {
	case "levels":
		q.Depth = uint32(r.IntN(2) * r.IntN(6))
	case "distances":
		q.Weight = pick("w", "d", "k")
	case "pagerank":
		d := []float64{.85, .5, .99}[r.IntN(3)]
		q.Damping, q.Tolerance, q.Iterations = &d, []float64{0, 1e-3, 1e-10}[r.IntN(3)], 5000
		q.Weight = pick("", "", "w", "k")
	case "multiply":
		q.Semiring, q.Steps = pick("", "reach", "count", "least"), uint32(r.IntN(5))
		if r.IntN(12) == 0 {
			q.Steps = 60
		}
		if q.Semiring == "count" || q.Semiring == "least" {
			q.Weight = pick("", "w", "d")
		}
	}
	return q
}

func df264Values(t testing.TB, a *AnalyticsRun) (map[uint64]string, []float64) {
	out := map[uint64]string{}
	var ranks []float64
	last := uint64(0)
	n := 0
	err := a.Each(func(id uint64, v TypedValue) error {
		if n++; n > 1 && id <= last {
			return fmt.Errorf("%d after %d", id, last)
		}
		last = id
		switch _, typ := a.Def.column(); {
		case a.Def.Algorithm == "pagerank":
			ranks = append(ranks, v.F)
		case typ.Kind == TypedFloat64:
			out[id] = fmt.Sprint(v.F)
		default:
			out[id] = string(typ.appendJSON(nil, &v))
		}
		return nil
	})
	if err != nil || uint64(n) != a.Outcome.Rows {
		t.Fatal(err, n, a.Outcome.Rows)
	}
	return out, ranks
}

func df264Seeds(n int) uint64 {
	if x, err := strconv.Atoi(os.Getenv("ZEROS3_DF264_SEEDS")); err == nil {
		return uint64(x)
	}
	return uint64(n)
}

func TestDF264Model(t *testing.T) {
	t.Cleanup(func(a, b int, c float64) func() { return func() { anaPartEdges, anaForce, anaStep = a, b, c } }(anaPartEdges, anaForce, anaStep))
	anaPartEdges = 64
	runs := 0
	for seed := range df264Seeds(40) {
		r := rand.New(rand.NewPCG(seed, 264))
		s := newTestStore(t)
		n := []int{0, 1, 5, 40, 200, 300}[r.IntN(6)]
		g := df264Make(r, n, []int{0, n / 2, n, 3 * n, 8 * n}[r.IntN(5)])
		if n == 0 {
			g = &df264Graph{}
		}
		id := must2(s.GraphCreate(df260Schema(t, df264Schema), "")).ID
		if n > 0 {
			must2(s.GraphCommit(id, g.batch(t)))
			must2(s.AdjCreate(AdjacencyDef{Source: id}, AdjRefreshOptions{}))
		}
		if len(g.e) > 20 && r.IntN(2) == 0 { // an index with runs
			b := &GraphBatch{}
			for i := 0; i < len(g.e); i += 1 + r.IntN(20) {
				b.Ops = append(b.Ops, df264Op(t, fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, g.e[i].id)))
				if r.IntN(2) == 0 {
					g.e[i].id += 1 << 30
					g.e[i].to = g.e[r.IntN(len(g.e))].from
					b.Ops = append(b.Ops, df264Op(t, g.e[i].line("insert")))
				} else {
					g.e[i].typ = -1
				}
			}
			g.e = slices.DeleteFunc(g.e, func(e df264Edge) bool { return e.typ < 0 })
			must2(s.GraphCommit(id, b))
			step := adjStepEdges
			adjStepEdges = 30 // as runs beside the base
			for _, x := range must2(s.AdjList(id)) {
				runs += len(must2(s.AdjRefresh(x.ID, AdjRefreshOptions{})).State.Runs)
			}
			adjStepEdges = step
		}
		for range 12 {
			q := df264Ask(r, g)
			q.Graph = id
			want, ranks, fail := df264Want(g, q)
			var first map[uint64]string
			var firstRanks []float64
			var outcome AnalyticsOutcome
			for try := range 6 {
				anaForce, q.Workers, q.Memory, anaStep = 0, 1+r.IntN(4), 0, []float64{.2, 2}[try%2]
				if try > 0 {
					anaForce = r.IntN(64) &^ 6
					anaForce |= []int{0, 2, 4}[r.IntN(3)]
				}
				if q.Weight != "" {
					anaForce &^= 8
				}
				err := s.Analytics(t.Context(), q, func(a *AnalyticsRun) error {
					got, by := df264Values(t, a)
					if try == 0 {
						first, firstRanks, outcome = got, by, a.Outcome
					} else if fmt.Sprint(first) != fmt.Sprint(got) || !slices.Equal(firstRanks, by) || outcome != a.Outcome {
						t.Fatalf("seed %d: %+v, force %d: another answer\n%v\n%v\n%+v\n%+v", seed, q, anaForce, first, got, outcome, a.Outcome)
					}
					return nil
				})
				if q.SourceLabel != "" && q.Algorithm == "pagerank" && errors.Is(err, errAnaNoVertex) {
					fail = err
				}
				if fail != nil && !errors.Is(err, fail) || fail == nil && err != nil {
					t.Fatalf("seed %d: %+v: %v, want %v", seed, q, err, fail)
				}
			}
			if fail != nil {
				continue
			}
			anaForce, q.Memory = 0, 0
			df264Prove(t, s, q, r)
			if q.Algorithm == "pagerank" {
				off, sum := 0.0, 0.0
				for i := range ranks {
					off += math.Abs(ranks[i] - firstRanks[i])
					sum += firstRanks[i]
				}
				if len(ranks) != len(firstRanks) || off > outcome.Error+1e-12 || len(ranks) > 0 && math.Abs(sum-1) > 1e-12 || outcome.Error > max(q.Tolerance, 1e-6) && q.Tolerance != 1e-3 {
					t.Fatalf("seed %d: %+v: %v off, %+v", seed, q, off, outcome)
				}
				continue
			}
			if fmt.Sprint(want) != fmt.Sprint(first) {
				t.Fatalf("seed %d: %+v\n%v\nwant\n%v", seed, q, first, want)
			}
		}
	}
	if runs == 0 {
		t.Error("no index had runs")
	}
}

// df264Prove keeps an answer and has it proven, and then others that have one value changed, which are refused.
func df264Prove(t *testing.T, s *Store, q *AnalyticsRequest, r *rand.Rand) {
	t.Helper()
	store := func(change func(a *AnalyticsRun) bool) (id string, changed bool) {
		id = newUUIDv7()
		mustOK(t, s.Analytics(t.Context(), q, func(a *AnalyticsRun) error {
			if change != nil && !change(a) {
				return nil
			}
			changed = true
			if o := &a.Outcome; change != nil { // the outcome is that of the rows, so that it alone does not tell
				o.Rows, o.Groups, o.Largest, o.Most = 0, 0, 0, 0
				a.finish()
			}
			_, err := s.anaStore(t.Context(), a, &RecordsRoot{ID: id})
			return err
		}))
		return id, changed
	}
	id, _ := store(nil)
	p, err := s.AnalyticsVerify(t.Context(), id, 0, AnalyticsOptions{})
	if err != nil {
		t.Fatalf("%+v: %v", q, err)
	}
	if p.Error > p.Outcome.Error+1e-9 {
		t.Fatalf("%+v: proven %v, said %v", q, p.Error, p.Outcome.Error)
	}
	for range 3 {
		what := ""
		id, changed := store(func(a *AnalyticsRun) bool {
			if a.r.n == 0 {
				return false
			}
			v := uint32(r.IntN(a.r.n))
			put := func(x uint64) bool {
				what = fmt.Sprintf("vertex %d: %d, was %d", v, x, a.val[v])
				was := a.val[v]
				a.val[v] = x
				return was != x
			}
			switch q.Algorithm {
			case "weak", "strong":
				x := uint32(r.IntN(a.r.n))
				if a.num[v] == x {
					return false
				}
				what = fmt.Sprintf("vertex %d: %d, was %d", v, x, a.num[v])
				a.num[v] = x
			case "levels":
				x := []uint32{anaNone, 0, a.num[v] + 1, a.num[v] - 1}[r.IntN(4)]
				if a.num[v] == x {
					return false
				}
				what = fmt.Sprintf("vertex %d: %d, was %d", v, x, a.num[v])
				a.num[v] = x
			case "distances":
				x := math.Float64frombits(a.val[v])
				if a.val[v] == math.MaxUint64 {
					return put(math.Float64bits(3))
				}
				return put([]uint64{math.MaxUint64, math.Float64bits(x + .1), math.Float64bits(max(0, x-.1))}[r.IntN(3)])
			case "pagerank":
				u := uint32(r.IntN(a.r.n))
				if d := a.val[v]; u != v && float64(d)/anaOne > 20*a.Outcome.Error {
					a.val[u] += d
					return put(0)
				}
				return false
			case "multiply":
				if !a.has.has(v) {
					a.val[v] = 0
					a.has.add(v)
					what = fmt.Sprint("vertex ", v, " has one")
				} else if r.IntN(2) == 0 || q.Semiring == "" || q.Semiring == "reach" {
					a.has.w[v>>6] &^= 1 << (v & 63)
					what = fmt.Sprint("vertex ", v, " has none")
				} else if q.Weight != "" {
					return put(math.Float64bits(math.Float64frombits(a.val[v])*1.001 + .001))
				} else {
					return put(a.val[v] + 1)
				}
			}
			return true
		})
		if !changed {
			continue
		}

		if _, err := s.AnalyticsVerify(t.Context(), id, 0, AnalyticsOptions{}); !errors.Is(err, errAnaProof) {
			t.Fatalf("%+v: proven with a wrong value (%v), %s", q, err, what)
		}
	}
}

// df264Chain is a graph with 0 -> 1 -> .. -> n-1, and a label S at 0.
func df264Chain(t *testing.T, s *Store, n int) string {
	t.Helper()
	id := must2(s.GraphCreate(df260Schema(t, df264Schema), "")).ID
	g := &df264Graph{v: map[uint64][]string{}}
	for i := range uint64(n) {
		g.v[i] = []string{"A"}
		if i > 0 {
			g.e = append(g.e, df264Edge{id: i, from: i - 1, to: i, w: 1, k: 2})
		}
	}
	g.v[0] = []string{"S"}
	must2(s.GraphCommit(id, g.batch(t)))
	return id
}

func df264Commit(t testing.TB, s *Store, id string, lines ...string) uint64 {
	t.Helper()
	b := &GraphBatch{}
	for _, l := range lines {
		b.Ops = append(b.Ops, df264Op(t, l))
	}
	return must2(s.GraphCommit(id, b)).Root.Gen
}

// A result is bound to what it was made from: it holds for other generations just as long as nothing differs that it read, says which those are, and nothing but a refresh changes it.
func TestDF264Life(t *testing.T) {
	s := newTestStore(t)
	g := df264Chain(t, s, 50)
	ctx := t.Context()
	make := func(q AnalyticsRequest) *AnalyticsResult {
		t.Helper()
		q.Graph = g
		return must2(s.AnalyticsCreate(ctx, &q))
	}
	all := map[string]*AnalyticsResult{
		"weak":   make(AnalyticsRequest{Algorithm: "weak"}),
		"also":   make(AnalyticsRequest{Algorithm: "weak", Types: []string{"also"}}),
		"levels": make(AnalyticsRequest{Algorithm: "levels", SourceLabel: "S"}),
		"a":      make(AnalyticsRequest{Algorithm: "strong", Labels: []string{"A"}}),
		"w":      make(AnalyticsRequest{Algorithm: "distances", Sources: []GraphRef{GraphID(0)}, Weight: "w"}),
		"rank":   make(AnalyticsRequest{Algorithm: "pagerank"}),
	}
	for n, x := range all {
		if x.Root.Gen != 1 || x.Source.Gen != 2 || x.Behind || !x.Committed {
			t.Fatal(n, x)
		}
	}
	if x := all["levels"]; x.Outcome != (AnalyticsOutcome{End: "exact", Vertices: 50, Rows: 50, Most: 49}) {
		t.Fatal(x.Outcome)
	}
	hold := func(what string, gen uint64, want map[string]string) {
		t.Helper()
		src := must2(s.RecordsRootAt(g, gen))
		for n, x := range all {
			rd, how, err := s.AnalyticsFor(ctx, x.Root.ID, src)
			if how != want[n] || (how == "") != errors.Is(err, errAnaStale) {
				t.Errorf("%s: %s holds by %q, want %q (%v)", what, n, how, want[n], err)
			}
			if err == nil {
				rd.Close()
			}
		}
	}
	yes := func(but ...string) map[string]string {
		m := map[string]string{}
		for n := range all {
			if !slices.Contains(but, n) {
				m[n] = "unchanged"
			}
		}
		return m
	}
	// A property of a vertex, a property of an edge that is no weight, a text beside it: nothing that was read.
	gen := df264Commit(t, s, g, `{"op":"update","vertex":{"id":7,"properties":{"n":1}}}`, `{"op":"update","edge":{"id":7,"properties":{"k":9,"body":"b"}}}`)
	hold("properties", gen, yes())
	hold("the same one", 2, map[string]string{"weak": "generation", "also": "generation", "levels": "generation", "a": "generation", "w": "generation", "rank": "generation"})
	hold("a weight", df264Commit(t, s, g, `{"op":"update","edge":{"id":7,"properties":{"w":1.5}}}`), yes("w"))
	hold("a label that few ask for", df264Commit(t, s, g, `{"op":"update","vertex":{"id":9,"labels":["S","A"]}}`), yes("w", "levels"))
	hold("an edge of a type", df264Commit(t, s, g, `{"op":"insert","edge":{"id":900,"type":"to","from":3,"to":1,"properties":{"w":1}}}`), map[string]string{"also": "unchanged"})
	hold("a vertex", df264Commit(t, s, g, `{"op":"insert","vertex":{"id":900}}`), map[string]string{})
	back := df264Commit(t, s, g, `{"op":"delete","vertex":{"id":900}}`, `{"op":"delete","edge":{"id":900}}`, `{"op":"update","vertex":{"id":9,"labels":["A"]}}`, `{"op":"update","edge":{"id":7,"properties":{"w":1}}}`)
	hold("as it was", back, yes())

	// Refresh: bound anew where it holds, computed where not, and nothing at all if it is of that generation.
	x := must2(s.AnalyticsRefresh(ctx, all["weak"].Root.ID, 0, AnalyticsOptions{}))
	if x.Root.Gen != 2 || !x.Work.Bound || x.Root.Contents() != all["weak"].Root.Contents() || x.Source.Gen != back {
		t.Fatalf("%+v", x)
	}
	if x = must2(s.AnalyticsRefresh(ctx, all["weak"].Root.ID, 0, AnalyticsOptions{})); x.Committed || x.Answers != "generation" || x.Root.Gen != 2 {
		t.Fatalf("%+v", x)
	}
	must2(s.AnalyticsVerify(ctx, all["weak"].Root.ID, 2, AnalyticsOptions{}))
	cut := df264Commit(t, s, g, `{"op":"delete","edge":{"id":20}}`)
	if l := must2(s.AnalyticsList(g)); len(l) != len(all) || !l[0].Behind {
		t.Fatal(l)
	}
	x = must2(s.AnalyticsRefresh(ctx, all["weak"].Root.ID, 0, AnalyticsOptions{}))
	if x.Root.Gen != 3 || x.Work.Bound || x.Outcome.Groups != 2 || x.Outcome.Largest != 30 || x.Source.Gen != cut || x.Behind {
		t.Fatalf("%+v", x)
	}
	must2(s.AnalyticsVerify(ctx, x.Root.ID, 0, AnalyticsOptions{}))
	for gen, want := range map[uint64]uint64{2: 2, cut: 3} { // the past has its own generation
		rd, _, err := s.AnalyticsFor(ctx, x.Root.ID, must2(s.RecordsRootAt(g, gen)))
		mustOK(t, err)
		if rd.Root().Gen != want {
			t.Error(gen, rd.Root().Gen)
		}
		rd.Close()
	}
	fork := must2(s.RecordsFork(g, 0, ""))
	if rd, how, err := s.AnalyticsFor(ctx, x.Root.ID, fork); err != nil || how != "contents" {
		t.Error("a fork", how, err)
	} else {
		rd.Close()
	}

	// It is a typed collection that others read, and none writes.
	id := x.Root.ID
	refused := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Error("taken:", what)
		}
	}
	v := TypedUint(1)
	_, err := s.TypedCommit(id, &TypedBatch{Ops: []TypedOp{{Op: "delete", Key: []TypedValue{v}}}})
	if !errors.Is(err, errAnaRecords) {
		t.Error(err)
	}
	_, err = s.RecordsCommit(id, &RecordBatch{Ops: []RecordOp{{Op: "delete", Key: "a"}}})
	refused("records", err)
	_, err = s.RecordsCreate(x.Root.Note)
	refused("a note", err)
	sch := must2(x.Def.schema())
	_, err = s.TypedCreate(sch, x.Root.Note)
	refused("a typed note", err)
	plain := must2(s.TypedCreate(sch, "mine")).ID
	_, err = s.TypedCommit(plain, &TypedBatch{Note: x.Root.Note, Evolve: []TypedChange{{Op: "rename", Name: "vertex", To: "v"}}})
	refused("a batch with the note", err)
	_, err = s.RecordsMerge(id, &RecordsMergeRequest{From: RecordsAt{ID: plain}, Prefer: "theirs"})
	refused("a merge", err)
	_, err = s.Transact(ctx, TransactionRequest{Roots: []TransactionRoot{{Records: id, Expect: 3, Typed: &TypedBatch{Ops: []TypedOp{{Op: "delete", Key: []TypedValue{v}}}}}}})
	if !errors.Is(err, errAnaRecords) {
		t.Error("a transaction:", err)
	}
	if r := must2(s.RecordsRootAt(id, 0)); r.Commitment() != x.Root.Commitment() {
		t.Error("something was written")
	}
	ix := must2(s.IndexCreate(IndexDef{Source: id, Fields: []IndexField{{Path: "component"}}}, IndexRefreshOptions{}))
	n := 0
	must2(s.IndexSelect(ctx, ix.ID, 0, IndexQuery{Eq: []IndexValue{IndexInt64(20)}, Limit: 100}, func(IndexEntry) error { n++; return nil }))
	if n != 30 {
		t.Error("an index of it has", n)
	}
	copied := must2(s.RecordsFork(id, 0, ""))
	if _, _, err := s.anaRoot(copied.ID, 0); err != nil {
		t.Error("a fork is a result:", err)
	}
	free := must2(s.RecordsFork(id, 0, "my own"))
	must2(s.TypedCommit(free.ID, &TypedBatch{Ops: []TypedOp{{Op: "delete", Key: []TypedValue{v}}}}))

	// In another store, by its export; one that says what its rows do not is refused.
	d := newTestStore(t)
	var b bytes.Buffer
	must2(s.RecordsExport(&b, id, 0, 0))
	must2(d.RecordsImport(bytes.NewReader(b.Bytes()), false))
	if r := must2(d.RecordsRootAt(id, 0)); r.Commitment() != x.Root.Commitment() {
		t.Error("another one")
	}
	if _, err := d.AnalyticsVerify(ctx, id, 0, AnalyticsOptions{}); !errors.Is(err, errNoSuchRecords) {
		t.Error("proven without its graph:", err)
	}
	for what, note := range map[string]string{"rows": strings.Replace(x.Root.Note, `"rows":50`, `"rows":49`, 1), "form": strings.Replace(x.Root.Note, `"rows":50`, `"rows": 50`, 1),
		"more": x.Root.Note + " ", "algorithm": strings.Replace(x.Root.Note, `"weak"`, `"levels"`, 1), "graph": strings.Replace(x.Root.Note, g, id, 1)} {
		r := *x.Root
		r.ID, r.Note = newUUIDv7(), note
		mustOK(t, s.recPublish(&r))
		if err := s.recAdmit(must2(s.RecordsRootAt(r.ID, 0))); note == x.Root.Note || !errors.Is(err, errRecordsRoot) {
			t.Error("admitted:", what, err)
		}
		mustOK(t, s.RecordsDelete(r.ID))
	}

	// The graph's archive has the results that hold for it.
	a := must2(s.GraphArchive(ctx, g, back, false))
	kinds := 0
	for _, x := range a.Indexes {
		kinds += b2i(x.Kind == "analytics")
	}
	if kinds != len(all) || len(a.LeftOut) != 1 { // the fork has the last one alone
		t.Errorf("%+v", a)
	}
	// Without the generation it was made from a result still holds for equal contents, and for no other.
	must2(s.RecordsRetain(g, 1))
	if _, _, err := s.AnalyticsFor(ctx, all["rank"].Root.ID, must2(s.RecordsRootAt(g, 0))); !errors.Is(err, errAnaStale) {
		t.Error(err)
	}
	if _, err := s.AnalyticsVerify(ctx, all["rank"].Root.ID, 0, AnalyticsOptions{}); err == nil {
		t.Error("proven against nothing")
	}
}

// Budgets: what does not fit is read again, an answer is the same, and too little is an error.
func TestDF264Budget(t *testing.T) {
	t.Cleanup(func(a int) func() { return func() { anaPartEdges = a } }(anaPartEdges))
	anaPartEdges = 256
	s := newTestStore(t)
	r := rand.New(rand.NewPCG(7, 264))
	g := df264Make(r, 3000, 60000)
	id := must2(s.GraphCreate(df260Schema(t, df264Schema), "")).ID
	must2(s.GraphCommit(id, g.batch(t)))
	must2(s.AdjCreate(AdjacencyDef{Source: id}, AdjRefreshOptions{}))
	held := func() int64 { bagGrants.Lock(); defer bagGrants.Unlock(); return bagGrants.held }
	before := held()
	for _, q := range []AnalyticsRequest{{Algorithm: "pagerank"}, {Algorithm: "strong"}, {Algorithm: "levels", SourceLabel: "S"}, {Algorithm: "multiply", SourceLabel: "S", Steps: 2, Semiring: "count"}} {
		q.Graph = id
		var want string
		forms, kept := map[string]bool{}, map[string]bool{}
		for m := int64(16 << 20); ; m = m * 4 / 5 {
			q.Memory = m
			var got string
			err := s.Analytics(t.Context(), &q, func(a *AnalyticsRun) error {
				x, y := df264Values(t, a)
				got = fmt.Sprint(x, y, a.Outcome)
				forms[fmt.Sprint(a.r.compact)] = true
				kept[map[bool]string{true: "all", false: "some"}[a.Work.KeptParts >= a.Work.Parts]] = true
				if a.Work.Peak > m {
					t.Fatalf("%+v: %d bytes of %d", q, a.Work.Peak, m)
				}
				return nil
			})
			if errors.Is(err, errAnaMemory) {
				break
			}
			mustOK(t, err)
			if want = cmp.Or(want, got); got != want {
				t.Fatalf("%+v: another answer in %d bytes", q, m)
			}
		}
		if len(forms) != 2 || !kept["some"] && q.Algorithm != "multiply" { // which reads few of them
			t.Errorf("%s: %v %v", q.Algorithm, forms, kept)
		}
	}
	// Cancelled: nothing is left, neither memory nor a name.
	n := len(must2(s.Records()))
	for _, alg := range []string{"weak", "strong", "pagerank", "levels"} {
		ctx, stop := context.WithCancel(t.Context())
		q := AnalyticsRequest{Graph: id, Algorithm: alg}
		if alg == "levels" {
			q.SourceLabel = "S"
		}
		stop()
		if _, err := s.AnalyticsCreate(ctx, &q); !errors.Is(err, context.Canceled) {
			t.Error(alg, err)
		}
	}
	q := AnalyticsRequest{Graph: id, Algorithm: "pagerank", Iterations: 2}
	if _, err := s.AnalyticsCreate(t.Context(), &q); !errors.Is(err, errAnaPartial) {
		t.Error(err)
	}
	if len(must2(s.Records())) != n || held() != before {
		t.Error("something is left", held()-before)
	}
	q.Partial = true
	x := must2(s.AnalyticsCreate(t.Context(), &q))
	if x.Outcome.End != "iterations" || x.Outcome.Rounds != 2 || x.Outcome.Error <= 1e-6 {
		t.Errorf("%+v", x.Outcome)
	}
	must2(s.AnalyticsVerify(t.Context(), x.Root.ID, 0, AnalyticsOptions{}))
}

// A graph that changes while runs read it: each is of one generation, and says which.
func TestDF264Beside(t *testing.T) {
	s := newTestStore(t)
	g := df264Chain(t, s, 300)
	must2(s.AdjCreate(AdjacencyDef{Source: g}, AdjRefreshOptions{}))
	res := must2(s.AnalyticsCreate(t.Context(), &AnalyticsRequest{Graph: g, Algorithm: "weak"})).Root.ID
	ctx, stop := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() {
			for n := 0; ctx.Err() == nil || n < 3; n++ {
				if i == 0 {
					x, err := s.AnalyticsRefresh(context.Background(), res, 0, AnalyticsOptions{})
					if err != nil || x.Outcome.Groups != x.Source.Gen-1 {
						t.Error(err, x)
						return
					}
					continue
				}
				if err := s.Analytics(context.Background(), &AnalyticsRequest{Graph: g, Algorithm: []string{"", "strong", "weak"}[i]}, func(a *AnalyticsRun) error {
					if want := a.Source.Gen - 1; i == 2 && a.Outcome.Groups != want || a.Outcome.Vertices != 300 {
						t.Errorf("generation %d: %+v", a.Source.Gen, a.Outcome)
					}
					return nil
				}); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	for i := range 30 { // one component more in each generation
		df264Commit(t, s, g, fmt.Sprintf(`{"op":"delete","edge":{"id":%d}}`, 1+9*i))
	}
	stop()
	wg.Wait()
	must2(s.RecordsRetain(g, 1))
	if x := must2(s.AnalyticsRefresh(t.Context(), res, 0, AnalyticsOptions{})); x.Outcome.Groups != 31 {
		t.Errorf("%+v", x)
	}
}

// Where numbers end, and in which order floats add up: from either side, whatever the order that edges came in.
func TestDF264Numbers(t *testing.T) {
	t.Cleanup(func(a int) func() { return func() { anaForce = a } }(anaForce))
	s := newTestStore(t)
	id := must2(s.GraphCreate(df260Schema(t, df264Schema), "")).ID
	df264Commit(t, s, id, `{"op":"insert","vertex":{"id":0,"labels":["S"]}}`, `{"op":"insert","vertex":{"id":1}}`, `{"op":"insert","vertex":{"id":2}}`,
		`{"op":"insert","edge":{"id":1,"type":"to","from":0,"to":0}}`, `{"op":"insert","edge":{"id":2,"type":"to","from":0,"to":0}}`,
		`{"op":"insert","edge":{"id":3,"type":"also","from":1,"to":2,"properties":{"w":0.3}}}`, `{"op":"insert","edge":{"id":4,"type":"also","from":1,"to":2,"properties":{"w":0.1}}}`,
		`{"op":"insert","edge":{"id":5,"type":"with","from":2,"to":1,"properties":{"w":0.2}}}`)
	ask := func(q AnalyticsRequest) (out map[uint64]string, err error) {
		q.Graph, q.Algorithm, q.Semiring = id, "multiply", "count"
		err = s.Analytics(t.Context(), &q, func(a *AnalyticsRun) error { out, _ = df264Values(t, a); return nil })
		return out, err
	}
	for _, anaForce = range []int{0, 2, 4} {
		if got, err := ask(AnalyticsRequest{SourceLabel: "S", Steps: 63}); err != nil || got[0] != "9223372036854775808" { // two ways at each step
			t.Error(anaForce, got, err)
		}
		if got, err := ask(AnalyticsRequest{SourceLabel: "S", Steps: 64}); !errors.Is(err, errAnaRange) {
			t.Error(anaForce, got, err)
		}
		if got, err := ask(AnalyticsRequest{Sources: []GraphRef{GraphID(1)}, Types: []string{"also", "with"}, Weight: "w"}); err != nil || got[2] != "0.6000000000000001" {
			t.Error(anaForce, got, err)
		}
	}
}

// An index of edges whose runs have more pages than a batch of a client may have operations (found by 69 million edges): the base takes them in, and they are gone.
func TestDF264Large(t *testing.T) {
	t.Cleanup(func(a, b int) func() { return func() { adjPageBytes, adjStepEdges = a, b } }(adjPageBytes, adjStepEdges))
	adjPageBytes, adjStepEdges = 1, 40_000
	s := newTestStore(t)
	x := df260Schema(t, df264Schema)
	id := must2(s.GraphCreate(x, "")).ID
	var b strings.Builder
	const n = 70_000
	for i := range n {
		fmt.Fprintln(&b, i, i+1)
	}
	must2(s.GraphLoad(t.Context(), id, must2(GraphPairs(strings.NewReader(b.String()), "to", x, nil)), GraphLoadOptions{}))
	ix := must2(s.AdjCreate(AdjacencyDef{Source: id}, AdjRefreshOptions{}))
	if len(ix.State.Runs) != 0 || ix.State.Base != n {
		t.Fatalf("%+v", ix.State)
	}
	if q := (AnalyticsRequest{Graph: id, Algorithm: "weak"}); s.Analytics(t.Context(), &q, func(a *AnalyticsRun) error {
		if a.Outcome.Groups != 1 || a.Work.Way != "adjacency" {
			t.Errorf("%+v %+v", a.Outcome, a.Work)
		}
		return nil
	}) != nil {
		t.Error("no run")
	}
}

func TestDF264Refused(t *testing.T) {
	s := newTestStore(t)
	g := df264Chain(t, s, 5)
	df264Commit(t, s, g, `{"op":"insert","edge":{"id":50,"type":"also","from":1,"to":2}}`, `{"op":"insert","edge":{"id":51,"type":"with","from":1,"to":2,"properties":{"w":-1}}}`)
	half, one := .5, 1.0
	from := []GraphRef{GraphID(0)}
	for i, x := range []struct {
		q    AnalyticsRequest
		want error
	}{
		{AnalyticsRequest{Algorithm: "k-core"}, errAna},
		{AnalyticsRequest{Algorithm: "weak", Direction: "in"}, errAna},
		{AnalyticsRequest{Algorithm: "weak", Sources: from}, errAna},
		{AnalyticsRequest{Algorithm: "strong", Direction: "up"}, errAna},
		{AnalyticsRequest{Algorithm: "strong", Types: []string{"none"}}, errAna},
		{AnalyticsRequest{Algorithm: "strong", Damping: &half}, nil}, // is not of it, and not kept
		{AnalyticsRequest{Algorithm: "strong", Tolerance: 1}, errAna},
		{AnalyticsRequest{Algorithm: "levels"}, errAna},
		{AnalyticsRequest{Algorithm: "levels", Sources: []GraphRef{GraphID(77)}}, errAnaNoVertex},
		{AnalyticsRequest{Algorithm: "levels", Sources: []GraphRef{GraphKey("x")}}, errAnaNoVertex},
		{AnalyticsRequest{Algorithm: "levels", Sources: from, Labels: []string{"A"}}, errAnaNoVertex},
		{AnalyticsRequest{Algorithm: "levels", Sources: from, Weight: "w"}, errAna},
		{AnalyticsRequest{Algorithm: "distances", Sources: from}, errAna},
		{AnalyticsRequest{Algorithm: "distances", Sources: from, Weight: "body"}, errAna},
		{AnalyticsRequest{Algorithm: "distances", Sources: from, Weight: "w"}, errAnaWeight},
		{AnalyticsRequest{Algorithm: "distances", Sources: from, Weight: "w", Types: []string{"also"}}, errAnaWeight},
		{AnalyticsRequest{Algorithm: "distances", Sources: from, Weight: "w", Types: []string{"to"}}, nil},
		{AnalyticsRequest{Algorithm: "pagerank", Damping: &one}, errAna},
		{AnalyticsRequest{Algorithm: "pagerank", Tolerance: 1e-19}, errAna},
		{AnalyticsRequest{Algorithm: "pagerank", Steps: 2}, errAna},
		{AnalyticsRequest{Algorithm: "multiply", Sources: from, Semiring: "max"}, errAna},
		{AnalyticsRequest{Algorithm: "multiply", Sources: from, Weight: "k"}, errAna},
		{AnalyticsRequest{Algorithm: "weak", AnalyticsOptions: AnalyticsOptions{Workers: -1}}, errAna},
		{AnalyticsRequest{Algorithm: "weak", AnalyticsOptions: AnalyticsOptions{Memory: 1}}, errAnaMemory},
		{AnalyticsRequest{Algorithm: "weak", Generation: 99}, errNoSuchRecords},
	} {
		x.q.Graph = g
		if _, err := s.AnalyticsCreate(t.Context(), &x.q); !errors.Is(err, x.want) || x.want == nil && err != nil {
			t.Errorf("%d: %v, want %v", i, err, x.want)
		}
	}
	plain := must2(s.RecordsCreate("")).ID
	if _, err := s.AnalyticsCreate(t.Context(), &AnalyticsRequest{Graph: plain, Algorithm: "weak"}); !errors.Is(err, errNoGraph) {
		t.Error(err)
	}
	if _, err := s.AnalyticsRefresh(t.Context(), plain, 0, AnalyticsOptions{}); !errors.Is(err, errNoAna) {
		t.Error(err)
	}
	// Floats that end: a distance, a product.
	df264Commit(t, s, g, `{"op":"update","edge":{"id":1,"properties":{"w":1e308}}}`, `{"op":"update","edge":{"id":2,"properties":{"w":1e308}}}`)
	for _, q := range []AnalyticsRequest{{Algorithm: "distances"}, {Algorithm: "multiply", Semiring: "count", Steps: 2}} {
		q.Graph, q.Sources, q.Weight, q.Types = g, from, "w", []string{"to"}
		if _, err := s.AnalyticsCreate(t.Context(), &q); !errors.Is(err, errAnaRange) {
			t.Error(err)
		}
	}
}

// Routes of OpenFlights and what NetworkX says of them (code/golden.py).
func TestDF264Golden(t *testing.T) {
	var golden struct {
		Edges, Vertices      uint64
		Weak, Strong, Levels string
		Distances            map[string]float64
		Rank                 []float64
		RankKm               []float64 `json:"rank_km"`
		Rank340              []float64 `json:"rank_340"`
	}
	mustOK(t, json.Unmarshal(must2(os.ReadFile("testdata/df264/golden.json")), &golden))
	s := newTestStore(t)
	dir := t.TempDir()
	mustOK(t, os.WriteFile(filepath.Join(dir, "routes.parquet"), must2(os.ReadFile("testdata/df262/routes.parquet")), 0o644))
	tree := must2(s.FileTreeCreate())
	tr := must2(s.FileTreeOpen(tree.Tree, 0))
	must2(tr.SyncDir(dir, "", FileTreeSyncOptions{}))
	must2(tr.Commit())
	mustOK(t, tr.Close())
	rel := must2(s.RelationOpen(RelFrom{Kind: "tree", ID: tree.Tree, Path: "routes.parquet"}))
	defer rel.Close()
	op := must2(rel.Scan(RelScanOptions{Columns: []string{"src", "dst", "km"}}))
	defer op.Close()
	ops := []string{`{"op":"insert","vertex":{"id":9999}}`, `{"op":"insert","vertex":{"id":0}}`}
	seen := map[int64]bool{}
	for {
		b := must2(op.Next(t.Context()))
		if b == nil {
			break
		}
		for _, r := range b.Places() {
			x, y, km := b.Cols[0].I[r], b.Cols[1].I[r], b.Cols[2].F[r]
			for _, v := range []int64{x, y} {
				if !seen[v] {
					seen[v] = true
					ops = append(ops, fmt.Sprintf(`{"op":"insert","vertex":{"id":%d}}`, v))
				}
			}
			ops = append(ops, fmt.Sprintf(`{"op":"insert","edge":{"type":"to","from":%d,"to":%d,"properties":{"w":%v}}}`, x, y, km))
		}
	}
	id := must2(s.GraphCreate(df260Schema(t, df264Schema), "")).ID
	df264Commit(t, s, id, ops...)
	from := []GraphRef{GraphID(340)}
	for _, x := range []struct {
		q    AnalyticsRequest
		sum  string
		rank []float64
	}{{AnalyticsRequest{Algorithm: "weak"}, golden.Weak, nil}, {AnalyticsRequest{Algorithm: "strong"}, golden.Strong, nil}, {AnalyticsRequest{Algorithm: "levels", Sources: from}, golden.Levels, nil},
		{AnalyticsRequest{Algorithm: "distances", Sources: from, Weight: "w"}, "", nil}, {AnalyticsRequest{Algorithm: "pagerank", Tolerance: 1e-11, Iterations: 1000}, "", golden.Rank},
		{AnalyticsRequest{Algorithm: "pagerank", Tolerance: 1e-11, Iterations: 1000, Weight: "w"}, "", golden.RankKm}, {AnalyticsRequest{Algorithm: "pagerank", Tolerance: 1e-11, Iterations: 1000, Sources: from}, "", golden.Rank340}} {
		x.q.Graph = id
		mustOK(t, s.Analytics(t.Context(), &x.q, func(a *AnalyticsRun) error {
			if a.Outcome.Vertices != golden.Vertices || a.Outcome.Edges != golden.Edges && a.Outcome.Edges != 0 {
				t.Errorf("%+v", a.Outcome)
			}
			h := sha256.New()
			rows, ranks := df264Values(t, a)
			for _, id := range slices.Sorted(maps.Keys(rows)) {
				fmt.Fprintf(h, "%d %s\n", id, rows[id])
			}
			if x.sum != "" && hex.EncodeToString(h.Sum(nil)) != x.sum {
				t.Errorf("%s is another one", x.q.Algorithm)
			}
			off := 0.0
			for i, want := range x.rank {
				off += math.Abs(ranks[5*i] - want)
			}
			if off > a.Outcome.Error+1e-10 {
				t.Errorf("%+v: %v off", a.Def, off)
			}
			if x.q.Algorithm == "distances" {
				for v, want := range golden.Distances {
					if got := rows[must2(strconv.ParseUint(v, 10, 64))]; got != fmt.Sprint(want) {
						t.Errorf("%s: %s, want %v", v, got, want)
					}
				}
			}
			return nil
		}))
	}
}

func TestDF264Serve(t *testing.T) {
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
	mustOK(t, json.Unmarshal(call(a, "POST", "graph/create", nil, df264Schema, 200), &root))
	var ops []string
	for i := range 6 {
		ops = append(ops, fmt.Sprintf(`{"op":"insert","vertex":{"id":%d,"key":"v%d","labels":["A"]}}`, i, i))
	}
	for i := range 5 {
		ops = append(ops, fmt.Sprintf(`{"op":"insert","edge":{"type":"to","from":%d,"to":0,"properties":{"w":1}}}`, i+1))
	}
	only := url.Values{"id": {root.ID}}
	call(a, "POST", "graph/batch", only, `{"ops":[`+strings.Join(ops, ",")+`]}`, 200)
	ask := func(more string) string { return `{"graph":"` + root.ID + `"` + more + `}` }
	var run AnalyticsReply
	mustOK(t, json.Unmarshal(call(a, "POST", "analytics/run", url.Values{"top": {"2"}}, ask(`,"algorithm":"pagerank"`), 200), &run))
	if len(run.Top) != 2 || run.Top[0].Vertex != 0 || run.Top[1].Vertex != 1 || run.Outcome.End != "converged" {
		t.Fatalf("%+v", run)
	}
	mustOK(t, json.Unmarshal(call(a, "POST", "analytics/run", nil, ask(`,"algorithm":"levels","sources":["v3"]`), 200), &run))
	if fmt.Sprint(run.Top) != fmt.Sprint([]AnalyticsRow{{3, json.RawMessage("0")}, {0, json.RawMessage("1")}}) {
		t.Fatalf("%v", run.Top)
	}
	var made AnalyticsResult
	mustOK(t, json.Unmarshal(call(a, "POST", "analytics/create", nil, ask(`,"algorithm":"pagerank","workers":2`), 200), &made))
	res := url.Values{"id": {made.Root.ID}}
	if s.ownerOf("records", made.Root.ID).rec.Name != "one" {
		t.Fatal("whose is it?")
	}
	call(a, "GET", "analytics/show", res, "", 200)
	call(a, "GET", "analytics/for", res, "", 200)
	call(a, "GET", "analytics/verify", res, "", 200)
	if got := call(a, "GET", "analytics/list", nil, "", 200); !bytes.Contains(got, []byte(made.Root.ID)) {
		t.Fatalf("%s", got)
	}
	if got := call(b, "GET", "analytics/list", nil, "", 200); string(bytes.TrimSpace(got)) != "[]" {
		t.Fatalf("%s", got)
	}
	// Results beside their graph, in one query.
	row := call(a, "POST", "sql", nil, `{"version":1,"sql":"SELECT g.k, r.rank FROM GRAPH_TABLE (g MATCH (v IS \"A\") COLUMNS (v._key AS k, v._id AS id)) AS g JOIN r ON r.vertex = g.id WHERE r.rank > 0.2","from":{"g":{"records":"`+root.ID+`"},"r":{"records":"`+made.Root.ID+`"}}}`, 200)
	if !bytes.Contains(row, []byte(`"v0"`)) || bytes.Contains(row, []byte(`"v1"`)) {
		t.Fatalf("%s", row)
	}
	call(a, "POST", "typed/batch", res, `{"ops":[{"op":"delete","key":[1]}]}`, 409)
	call(a, "POST", "graph/batch", only, `{"ops":[{"op":"delete","edge":{"id":0}}]}`, 200)
	call(a, "GET", "analytics/for", res, "", 409)
	mustOK(t, json.Unmarshal(call(a, "POST", "analytics/refresh", res, "", 200), &made))
	if made.Root.Gen != 2 || made.Behind {
		t.Fatalf("%+v", made)
	}
	call(a, "GET", "analytics/for", res, "", 200)
	call(a, "POST", "analytics/run", nil, ask(`,"algorithm":"none"`), 400)
	call(a, "POST", "analytics/run", nil, ask(`,"algorithm":"weak","colour":1`), 400)
	call(a, "POST", "analytics/run", url.Values{"top": {"10001"}}, ask(`,"algorithm":"weak"`), 400)
	call(a, "POST", "analytics/run", nil, ask(`,"algorithm":"levels","sources":[99]`), 404)
	call(a, "POST", "analytics/run", nil, ask(`,"algorithm":"pagerank","iterations":1`), 422)
	call(a, "GET", "analytics/show", only, "", 400)
	for _, op := range []string{"GET analytics/show", "GET analytics/for", "GET analytics/verify", "POST analytics/refresh"} {
		m, p, _ := strings.Cut(op, " ")
		call(b, m, p, res, "", 404)
	}
	call(b, "POST", "analytics/run", nil, ask(`,"algorithm":"weak"`), 404)
	call(b, "POST", "analytics/create", nil, ask(`,"algorithm":"weak"`), 404)
}

func TestDF264CLI(t *testing.T) {
	bin := buildZeros3Binary(t)
	dir := filepath.Join(t.TempDir(), "s")
	s := must2(OpenStore(dir))
	g := df264Chain(t, s, 30)
	mustOK(t, s.Close())
	run := func(ok bool, args ...string) (out AnalyticsResult, text string) {
		t.Helper()
		c := exec.Command(bin, append([]string{"graph", "analytics"}, append(args, "-store", dir)...)...)
		var b, errs bytes.Buffer
		c.Stdout, c.Stderr = &b, &errs
		if err := c.Run(); (err == nil) != ok {
			t.Fatalf("%v: %v %s", args, err, errs.String())
		}
		json.Unmarshal(b.Bytes(), &out)
		return out, b.String()
	}
	if _, text := run(true, "run", g, "weak", "-top", "1"); !strings.Contains(text, `"components": 1`) || !strings.Contains(text, `"value": 30`) {
		t.Fatal(text)
	}
	x, _ := run(true, "create", g, "levels", "-source", "0", "-depth", "5", "-types", "to,with", "-direction", "both", "-workers", "2")
	if x.Outcome.Rows != 6 || x.Def.Depth != 5 || len(x.Def.Types) != 2 {
		t.Fatalf("%+v", x)
	}
	y, _ := run(true, "create", g, "pagerank", "-damping", "0.5", "-tolerance", "1e-3", "-labels", "A", "-weight", "w")
	if y.Def.Damping != .5 || y.Outcome.Vertices != 29 {
		t.Fatalf("%+v", y)
	}
	run(true, "create", g, "multiply", "-source-label", "S", "-semiring", "least", "-steps", "3")
	run(true, "verify", y.Root.ID, "-gen", "1")
	run(true, "for", x.Root.ID)
	if z, _ := run(true, "refresh", x.Root.ID, "-gen", "2"); z.Committed {
		t.Fatalf("%+v", z)
	}
	if _, text := run(true, "list", g); strings.Count(text, `"definition"`) != 3 {
		t.Fatal(text)
	}
	run(false, "create", g, "levels")
	run(false, "show", g)
}
