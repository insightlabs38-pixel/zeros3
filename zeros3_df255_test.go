package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df255Count counts the ranged reads that reach the remote, and can break them.
type df255Count struct {
	h           http.Handler
	gets, bytes atomic.Int64
	bad, gone   atomic.Bool
}

func (d *df255Count) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
		d.gets.Add(1)
		if d.gone.Load() {
			http.Error(w, "<Error><Code>NoSuchKey</Code></Error>", http.StatusNotFound)
			return
		}
		w = &df255Counted{w, d}
		if d.bad.Load() {
			w = &df164Flip{w}
		}
	}
	d.h.ServeHTTP(w, r)
}

type df255Counted struct {
	http.ResponseWriter
	d *df255Count
}

func (w *df255Counted) Write(p []byte) (int, error) {
	w.d.bytes.Add(int64(len(p))) // first: whoever reads it may be done, and compare, before Write returns
	n, err := w.ResponseWriter.Write(p)
	w.d.bytes.Add(int64(n - len(p)))
	return n, err
}

// df255Cold moves the content of old generations of a store into remote packs. all: everything there is.
func df255Cold(t *testing.T, dir string, all bool) *df255Count {
	t.Helper()
	tiers := map[string]string{"history": "cold"}
	if all {
		tiers["current"] = "cold"
	}
	return df255Tiers(t, dir, tiers, 64<<20, true)
}

// df255Tiers places the content of generations as tiers says, in packs of about size bytes, and the cold ones in remote objects, small ones together.
func df255Tiers(t *testing.T, dir string, tiers map[string]string, size int64, offload bool) *df255Count {
	t.Helper()
	r := newDF22Remote(t)
	net := &df255Count{h: NewServer(r.store, Credentials{AccessKeyID: "AKIADF22REMOTEACCESS1", SecretAccessKey: "DF22RemoteSecretKeyForZeroS3Tests012345"}, "us-east-1")}
	ts := httptest.NewServer(net)
	t.Cleanup(ts.Close)
	r.url = ts.URL
	must2(compactStore(dir, defaultCompactOptions()))
	df22Init(t, dir, r, "")
	var rules []string
	for scope, tier := range tiers {
		rules = append(rules, `{"scope":"`+scope+`","bucket":"`+volTierBucket+`","tier":"`+tier+`"}`)
	}
	mustOK(t, os.WriteFile(filepath.Join(dir, tierPolicyFileName), []byte(`{"format_version":1,"rules":[`+strings.Join(rules, ",")+`]}`), 0o644))
	res := must2(tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: size, Offload: offload}))
	if offload && (res.Offload == nil || res.Offload.Packs == 0) || size < 1<<20 && offload && res.Offload.Bundles == 0 {
		t.Fatalf("nothing was offloaded: %+v", res.Offload)
	}
	closeRemoteStore(dir)
	return net
}

// df255Fresh opens a store with empty caches and gives the remote's counters a start.
func df255Fresh(t *testing.T, dir string, net *df255Count) *Store {
	t.Helper()
	closeRemoteStore(dir)
	s := must2(OpenStore(dir))
	net.gets.Store(0)
	net.bytes.Store(0)
	return s
}

type df255Case struct {
	metric VectorMetric
	typ    string
}

// Every distance lies between the bounds that the codes give, and the rows that nearCells leaves out are farther than k others.
func TestDF255Cells(t *testing.T) {
	r := rand.New(rand.NewPCG(255, 1))
	df249Set(t, &annFlat, 100)
	df249Set(t, &annPageBytes, 512)
	s := newTestStore(t)
	for i, c := range []df255Case{{"l2sq", "float32"}, {"cosine", "float32"}, {"ip", "float32"}, {"l2sq", "float64"}, {"cosine", "float64"}} {
		for at, bits := range []int{8, 16, 8} {
			kind := []string{"graph", "graph", "cells"}[at]
			dim := []int{1, 3, 17, 40}[(i+at)%4]
			typ := TypedType{Kind: TypedVector, Elem: map[string]TypedKind{"float32": TypedFloat32, "float64": TypedFloat64}[c.typ], Dim: uint32(dim)}
			id := must2(s.TypedCreate(df244Schema(t, fmt.Sprintf(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(%s,%d)","nullable":true}],"key":["id"]}`, c.typ, dim)), "")).ID
			scale := []float64{1, 1e-6, 1e6}[i%3]
			vec := func() []float64 {
				v := make([]float64, dim)
				for j := range v {
					v[j] = scale * (r.NormFloat64() + float64(r.IntN(3)))
				}
				switch r.IntN(12) {
				case 0:
					for j := range v { // one value all over: a code without width
						v[j] = scale
					}
				case 1:
					v[r.IntN(dim)] = 1e4 * scale // one that makes the others' codes coarse
				}
				if c.typ == "float32" {
					for j := range v {
						v[j] = float64(float32(v[j]))
					}
				}
				return v
			}
			var ops []json.RawMessage
			vals := map[string][]byte{}
			for k := range 400 {
				v := vec()
				if k%40 == 0 {
					ops = append(ops, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"v":null}}`, k)))
					continue
				}
				if k%11 == 0 && c.metric != "cosine" { // nothing at all: at the bound itself for a question of nothing
					v = make([]float64, dim)
				}
				if k%7 == 0 && k > 8 { // equals: ties, which go by key
					v = make([]float64, dim)
					for j := range v {
						v[j] = scale * float64(1+j%2)
					}
				}
				x := must2(VectorValue(typ, v))
				vals[string(TypedAppendOrder(nil, TypedType{Kind: TypedInt64}, new(TypedInt(int64(k)))))] = x.B
				ops = append(ops, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"v":%s}}`, k, must2(json.Marshal(v)))))
			}
			must2(s.TypedCommit(id, &TypedBatch{Raw: ops}))
			build := &VectorIndexBuild{Field: "v", Metric: c.metric, Bits: bits, Kind: kind, Without: true}
			if kind == "cells" { // small ones, so that many rows are in several
				build.Cell, build.Copies = 16, 4
			}
			ix := must2(s.VectorIndexCreate(t.Context(), id, build))
			check := func(asks [][]float64) {
				t.Helper()
				src := must2(s.TypedOpen(id, 0))
				x := must2(s.AnnFor(ix.ID, src.rd.root))
				g := x.g
				for round := range max(25, len(asks)) {
					q := vec()
					if round < len(asks) {
						q = asks[round]
					} else if round == 7 && c.metric != "cosine" {
						clear(q)
					}
					ask := must2(VectorValue(typ, q)).B
					f := annQuestion(typ, ask)
					code := g.p.code(f)
					var all []VectorCandidate
					for key, v := range vals {
						d, ok := VectorDistance(typ, c.metric, ask, v)
						if !ok {
							t.Fatalf("%v: row %q has no distance", c, key)
						}
						all = append(all, VectorCandidate{key, d})
					}
					type cell struct {
						key    string
						lo, hi float64
					}
					var cells []cell
					bounds := func(key string, p *annPoint) {
						d, _ := VectorDistance(typ, c.metric, ask, vals[key])
						est := g.cell(&code, p)
						if lo, hi := g.least(&code, p, est, true), g.greatest(&code, p, est); !(lo <= d && d <= hi) {
							t.Fatalf("%v bits %d dim %d: a distance of %v is not between %v and %v", c, bits, dim, d, lo, hi)
						} else {
							cells = append(cells, cell{key, lo, hi})
						}
					}
					if g.cells == nil {
						for v := range uint32(g.st.Vertices) {
							if !g.isDead(v) {
								bounds(must2(g.key(v, &annIO{})), must2(g.point(v, &annIO{})))
							}
						}
					} else {
						for cell := range uint32(len(g.cells.refs)) {
							page := must2(g.cellPages(t.Context(), []uint32{cell}, &annIO{}))[0]
							for j, key := range page.keys {
								if g.cells.gone[key] == nil {
									bounds(key, &page.pts[j])
								}
							}
						}
					}
					slices.SortFunc(all, VectorCandidate.cmp)
					k := 1 + r.IntN(20)
					var only []string
					if r.IntN(2) == 0 {
						only = []string{}
						all = slices.DeleteFunc(all, func(h VectorCandidate) bool { return r.IntN(3) > 0 })
						for _, h := range all {
							only = append(only, h.Tuple)
						}
						slices.Sort(only)
					}
					keys, each, n, err := x.nearCells(t.Context(), [][]float32{f}, k, only)
					mustOK(t, err)
					if !slices.IsSorted(keys) || kind == "graph" && (each[0] != len(keys) || int(n) != len(all)) {
						t.Fatalf("%d keys, %v, compared %d of %d", len(keys), each, n, len(all))
					}
					if kind == "graph" { // and no more are kept than the bounds ask for
						cells = slices.DeleteFunc(cells, func(x cell) bool {
							_, in := slices.BinarySearch(only, x.key)
							return only != nil && !in
						})
						slices.SortFunc(cells, func(x, y cell) int { return cmp.Compare(x.hi, y.hi) })
						need := 0
						for _, x := range cells {
							need += b2i(len(cells) < k || x.lo <= cells[k-1].hi)
						}
						if need != len(keys) {
							t.Fatalf("%v bits %d: %d rows are left for k %d, the bounds leave %d", c, bits, len(keys), k, need)
						}
					}
					for _, h := range all[:min(k, len(all))] {
						if _, ok := slices.BinarySearch(keys, h.Tuple); !ok {
							t.Fatalf("%v bits %d: one of the %d nearest was left out, of %d kept", c, bits, k, len(keys))
						}
					}
				}
				x.Close()
				src.Close()
			}
			var twice [][]float64 // where rows are that lie in several cells: each is the nearest to itself, once
			if kind == "cells" {
				x := must2(s.AnnOpen(ix.ID, 0))
				times := map[string]int{}
				for cell := range uint32(len(x.g.cells.refs)) {
					for _, key := range must2(x.g.cellPages(t.Context(), []uint32{cell}, &annIO{}))[0].keys {
						if times[key]++; times[key] == 2 && len(twice) < 60 {
							v := make([]float64, dim)
							for j := range v {
								v[j] = typ.vecElem(vals[key], j)
							}
							twice = append(twice, v)
						}
					}
				}
				if x.Close(); dim > 1 && len(twice) < 20 {
					t.Fatalf("%v: %d rows are in several of %d cells", c, len(twice), len(x.g.cells.refs))
				}
			}
			check(twice)
			// Rows go elsewhere, or go: the index still has the codes of where they were, and questions are asked right there.
			ops = ops[:0]
			var left [][]float64
			for k := 1; k < 400; k += 5 {
				key := string(TypedAppendOrder(nil, TypedType{Kind: TypedInt64}, new(TypedInt(int64(k)))))
				old := vals[key]
				if old == nil {
					continue
				}
				v := make([]float64, dim)
				for j := range v {
					v[j] = typ.vecElem(old, j)
				}
				if left = append(left, v); k%2 == 0 {
					delete(vals, key)
					ops = append(ops, json.RawMessage(fmt.Sprintf(`{"op":"delete","key":[%d]}`, k)))
					continue
				}
				v = vec()
				vals[key] = must2(VectorValue(typ, v)).B
				ops = append(ops, json.RawMessage(fmt.Sprintf(`{"op":"put","row":{"id":%d,"v":%s}}`, k, must2(json.Marshal(v)))))
			}
			must2(s.TypedCommit(id, &TypedBatch{Raw: ops}))
			must2(s.VectorIndexRefresh(t.Context(), ix.ID, 0, false))
			check(left)
		}
	}
}

// df255Course makes a collection with an index and four generations; of the third none of the index answers. more are builds of other indexes that go the same way.
func df255Course(t *testing.T, s *Store, r *rand.Rand, more ...*VectorIndexBuild) (id, index string, models map[uint64]df251Rows, gens []uint64) {
	t.Helper()
	id = must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	rows := df251Islands(r, 1500)
	for i := range rows {
		rows[i].Body = strings.Repeat(fmt.Sprint(rows[i].Tag, i, ";"), i%3*300) // some rows are values of their own chunks
	}
	m := df251Map(rows)
	models = map[uint64]df251Rows{}
	note := func(l *VectorLoaded) {
		gens = append(gens, l.Root.Gen)
		c := df251Rows{}
		for k, v := range m {
			c[k] = v
		}
		models[l.Root.Gen] = c
	}
	note(df251Load(t, s, id, rows, VectorLoad{}))
	index = must2(s.VectorIndexCreate(t.Context(), id, &VectorIndexBuild{Field: "emb", Tune: VectorTune{Sample: 60}})).ID
	all := []string{index}
	for _, b := range more {
		b.Field, b.Tune = "emb", VectorTune{Sample: 60}
		all = append(all, must2(s.VectorIndexCreate(t.Context(), id, b)).ID)
	}
	for g := range 3 {
		part := slices.Clone(rows[g*200 : g*200+300])
		for i := range part {
			part[i].Emb = df251Vec(r, df251Dim)
			part[i].Body = strings.Repeat(fmt.Sprint(g, part[i].ID, ","), i%3*300) // so that the old text is of old generations alone
			m[part[i].key()] = part[i]
		}
		note(df251Load(t, s, id, part, VectorLoad{Op: "update"}))
		for _, x := range all {
			if g != 1 {
				must2(s.VectorIndexRefresh(t.Context(), x, 0, false))
			}
		}
	}
	return id, index, models, gens
}

// Whatever the way, the place of the content and the state of the caches: a complete answer is that of a model that shares nothing with the engine, and the
// account says what the remote was asked for.
func TestDF255Ways(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	df249Set(t, &remoteHedge, false) // a request made twice is not in the account
	r := rand.New(rand.NewPCG(255, 2))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, _, models, gens := df255Course(t, s, r, &VectorIndexBuild{Kind: "quant"}, &VectorIndexBuild{Kind: "cells", Cell: 24, Copies: 3})
	mustOK(t, s.Close())
	net := df255Tiers(t, dir, map[string]string{"history": "cold"}, 16<<10, true) // several packs in one object
	took, kinds := map[string]int{}, map[string]int{}
	remote := 0
	for round := range 200 {
		s := df255Fresh(t, dir, net)
		gen := gens[r.IntN(len(gens))]
		q := &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gen}, Field: "emb", K: 1 + r.IntN(10), Mode: []string{"", "exact", "complete", "complete", "approx"}[r.IntN(5)], Expect: r.IntN(3) * 50}
		var asks [][]float32
		for range 1 + r.IntN(3) {
			asks = append(asks, df251Vec(r, df251Dim))
		}
		var self []string
		if r.IntN(4) == 0 {
			asks = asks[:0]
			for _, row := range models[gen] {
				if row.Emb != nil {
					asks, self, q.Like = append(asks, row.Emb), append(self, row.keyJSON()), append(q.Like, json.RawMessage(row.keyJSON()))
				}
				if len(asks) == 2 {
					break
				}
			}
		} else {
			q.Vectors = df251Asks(asks...)
		}
		keep := func(df251Row) bool { return true }
		if r.IntN(3) == 0 {
			n := []int64{-5, 1, 5, 50}[r.IntN(4)]
			q.Where, keep = &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage(fmt.Sprint(n))}, func(x df251Row) bool { return x.N >= 0 && x.N < n }
		}
		vtOnly = []string{"", "rows", "codes", "walk", "cells"}[r.IntN(5)]
		if vtOnly == "codes" || r.IntN(3) == 0 { // of one of them
			q.Index = must2(s.vectorList(id, vectorNoteParse))[r.IntN(3)].ID
		}
		if q.Mode == "exact" {
			q.Index = ""
		}
		a, err := s.VectorsQuery(t.Context(), q)
		vtOnly = ""
		if q.Mode == "approx" && gen == gens[2] {
			if !errors.Is(err, errIndexStale) {
				t.Fatalf("an approximate answer without an index: %v", err)
			}
			mustOK(t, s.Close())
			continue
		}
		if err != nil {
			t.Fatalf("round %d %+v: %v", round, q, err)
		}
		st := a.Stats
		took[st.Way]++
		if st.Mode == "approx" && st.Way != "walk" && st.Way != "cells" || q.Mode == "complete" && !st.Complete || q.Mode == "exact" && st.Way != "rows" || gen == gens[2] && st.Way != "rows" {
			t.Fatalf("%+v: %+v", q, st)
		}
		if st.Way == "codes" && (st.IndexAt == nil || !st.Complete) {
			t.Fatalf("%+v", st)
		}
		if st.IndexAt != nil {
			x := must2(s.RecordsRootAt(st.IndexAt.ID, st.IndexAt.Generation))
			kind := st.Way
			if ann, err := s.AnnOpen(x.ID, x.Gen); err != nil {
				kind += " quant"
			} else {
				kind += " " + ann.Def().Layout
				ann.Close()
			}
			if kinds[kind]++; q.Index != "" && q.Index != x.ID {
				t.Fatalf("%+v answered, not %s", st.IndexAt, q.Index)
			}
			b, ready, _ := vectorNoteParse(x.Note)
			if b.Gen != gen || !ready || composeCommitment(st.IndexAt.Commitment, x.commit) != nil {
				t.Fatalf("generation %d was answered by the index of %+v", gen, b)
			}
		}
		for i, v := range asks {
			k := q.K + b2i(self != nil)
			want := df251Want(models[gen].nearest("l2sq", v, k, keep))
			if self != nil {
				want = slices.DeleteFunc(want, func(x string) bool { return strings.HasPrefix(x, self[i]) })
			}
			want = want[:min(len(want), q.K)]
			if got := df251Hits(a.Hits[i]); st.Complete && !slices.Equal(got, want) {
				t.Fatalf("%+v %+v: a complete answer\n%v, want\n%v", q, st, got, want)
			}
		}
		if st.Reads == nil {
			t.Fatalf("no account: %+v", st)
		}
		if got := net.gets.Load(); got != st.Reads.Requests || net.bytes.Load() != st.Reads.Remote || st.Reads.Wanted > st.Reads.Remote {
			t.Fatalf("round %d, %s, like %v, where %v: the remote was asked %d times for %d bytes, the account says %+v", round, st.Way, self != nil, q.Where != nil, got, net.bytes.Load(), *st.Reads)
		}
		if st.Reads.Rounds > int64(5*len(asks)+1) && gen != gens[2] {
			t.Fatalf("%+v: %d waits for the link", st.IndexAt, st.Reads.Rounds)
		}
		remote += b2i(st.Reads.Requests > 0)
		if gen == gens[3] && st.Reads.Requests > 0 {
			t.Fatalf("the head is local: %+v", *st.Reads)
		}
		mustOK(t, s.Close())
	}
	if took["rows"] < 10 || took["codes"] < 10 || took["walk"] < 5 || took["cells"] < 5 || remote < 50 || len(kinds) != 6 {
		t.Fatalf("%v %v, %d of them remote", took, kinds, remote)
	}
}

// A budget is refused before anything is read if no way can be within it, held while a way is under way, and never turned into an answer that looks like one.
func TestDF255Budget(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	df249Set(t, &remoteHedge, false)
	r := rand.New(rand.NewPCG(255, 3))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, _, _, gens := df255Course(t, s, r)
	mustOK(t, s.Close())
	net := df255Cold(t, dir, false)
	ask := func(s *Store, mode string, bytes, gets int64, gen uint64) (*VectorAnswers, error) {
		q := &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gen}, Field: "emb", K: 5, Vectors: df251Asks([]float32{1, 2, 3, 4, 5}), Mode: mode, Budget: &VectorBudget{}, Select: []string{"n"}}
		if bytes >= 0 {
			q.Budget.Bytes = &bytes
		}
		if gets >= 0 {
			q.Budget.Requests = &gets
		}
		return s.VectorsQuery(t.Context(), q)
	}
	for _, mode := range []string{"", "exact", "complete", "approx"} {
		s := df255Fresh(t, dir, net)
		if _, err := ask(s, mode, 0, -1, gens[0]); !errors.Is(err, errVectorBudget) || net.gets.Load() != 0 {
			t.Fatalf("mode %q with nothing to spend: %v, %d requests", mode, err, net.gets.Load())
		}
		if a, err := ask(s, mode, 0, 0, gens[3]); err != nil || a.Stats.Reads.Requests != 0 || len(a.Hits[0]) != 5 { // the head is here
			t.Fatalf("mode %q at the head: %v", mode, err)
		}
		mustOK(t, s.Close())
		s = df255Fresh(t, dir, net)
		free, err := ask(s, mode, -1, -1, gens[0])
		mustOK(t, err)
		cost := *free.Stats.Reads
		mustOK(t, s.Close())
		for _, less := range []int64{0, 1} {
			for _, by := range []bool{false, true} {
				s := df255Fresh(t, dir, net)
				vtOnly = free.Stats.Way
				b, g := cost.Remote-less, int64(-1)
				if by {
					b, g = -1, cost.Requests-less
				}
				a, err := ask(s, mode, b, g, gens[0])
				vtOnly = ""
				if net.gets.Load() > cost.Requests && by || net.bytes.Load() > cost.Remote && !by {
					t.Fatalf("mode %q: %d requests for %d bytes, of %d and %d", mode, net.gets.Load(), net.bytes.Load(), g, b)
				}
				if err == nil && (!slices.Equal(df251Hits(a.Hits[0]), df251Hits(free.Hits[0])) && a.Stats.Way == free.Stats.Way || a.Stats.Mode != free.Stats.Mode) {
					t.Fatalf("mode %q: another answer: %+v", mode, a.Stats)
				}
				if err != nil && !errors.Is(err, errVectorBudget) || err == nil && less == 1 && a.Stats.Way == free.Stats.Way {
					t.Fatalf("mode %q, %d less than the %+v it takes: %v", mode, less, cost, err)
				}
				// A store that refused goes on: what was fetched is kept, and the question is answered when the budget allows it.
				if again, err := ask(s, mode, -1, -1, gens[0]); err != nil || again.Stats.Complete != free.Stats.Complete {
					t.Fatalf("after a refusal: %v", err)
				}
				mustOK(t, s.Close())
			}
		}
	}
	// Once everything was fetched it costs nothing any more.
	s = df255Fresh(t, dir, net)
	defer s.Close()
	must2(ask(s, "exact", -1, -1, gens[0]))
	if a, err := ask(s, "exact", 0, 0, gens[0]); err != nil || a.Stats.Reads.Requests != 0 {
		t.Fatalf("what is cached is free: %v", err)
	}
	// Damaged answers of the remote are no vectors, nor are missing ones.
	for _, broken := range []*atomic.Bool{&net.bad, &net.gone} {
		broken.Store(true)
		for _, mode := range []string{"exact", "complete", "approx"} {
			if a, err := ask(s, mode, -1, -1, gens[1]); err == nil || errors.Is(err, errVectorBudget) {
				t.Fatalf("mode %q: damaged content gave %+v %v", mode, a, err)
			}
		}
		broken.Store(false)
	}
	for _, mode := range []string{"exact", "complete", "approx"} {
		must2(ask(s, mode, -1, -1, gens[1]))
	}
}

// Everything in remote packs, map nodes too, as in a store that was restored to read only: the account has the nodes.
func TestDF255AllRemote(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	df249Set(t, &remoteHedge, false)
	r := rand.New(rand.NewPCG(255, 4))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, _, models, gens := df255Course(t, s, r)
	mustOK(t, s.Close())
	net := df255Cold(t, dir, true)
	for _, mode := range []string{"exact", "complete", "approx"} {
		for _, n := range []int64{0, 1} { // with an expression or without
			s := df255Fresh(t, dir, net)
			q := &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gens[0]}, Field: "emb", K: 5, Vectors: df251Asks([]float32{1, 2, 3, 4, 5}), Mode: mode, Select: []string{"n"}}
			keep := func(df251Row) bool { return true }
			if n > 0 {
				q.Where, keep = &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage("5")}, func(x df251Row) bool { return x.N >= 0 && x.N < 5 }
			}
			a := must2(s.VectorsQuery(t.Context(), q))
			want := df251Want(models[gens[0]].nearest("l2sq", []float32{1, 2, 3, 4, 5}, 5, keep))
			if got := df251Hits(a.Hits[0]); a.Stats.Complete && !slices.Equal(got, want) {
				t.Fatalf("%v, want %v", got, want)
			}
			// Opening a generation reads a few nodes before there is an account, and an expression reads the rows.
			if rest := net.gets.Load() - a.Stats.Reads.Requests; n == 0 && (rest < 0 || rest > 12) || a.Stats.Reads.Requests == 0 {
				t.Fatalf("mode %s: %d requests, the account says %+v", mode, net.gets.Load(), *a.Stats.Reads)
			}
			mustOK(t, s.Close())
		}
	}
	// An index that it costs too much to open does not stand before rows that are here by now.
	s = df255Fresh(t, dir, net)
	defer s.Close()
	q := &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gens[0]}, Field: "emb", K: 5, Vectors: df251Asks([]float32{1, 2, 3, 4, 5}), Mode: "exact", Select: []string{"n"}}
	must2(s.VectorsQuery(t.Context(), q))
	q.Mode, q.Budget = "", &VectorBudget{Requests: new(int64(0))}
	if a := must2(s.VectorsQuery(t.Context(), q)); a.Stats.Way != "rows" || a.Stats.Reads.Requests != 0 || !strings.Contains(strings.Join(a.Stats.Why, ";"), "to open it") {
		t.Fatalf("%+v", a.Stats)
	}
	q.Mode = "approx"
	if _, err := s.VectorsQuery(t.Context(), q); !errors.Is(err, errVectorBudget) {
		t.Fatal(err)
	}
}

// Where content is changes: map nodes may be remote and what they name not, and packs move while the store is open.
func TestDF255Moved(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	df249Set(t, &remoteHedge, false)
	r := rand.New(rand.NewPCG(255, 8))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, _, _, gens := df255Course(t, s, r)
	mustOK(t, s.Close())
	ask := func(s *Store, budget *VectorBudget) (*VectorAnswers, error) {
		return s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gens[0]}, Field: "emb", K: 5, Vectors: df251Asks([]float32{1, 2, 3, 4, 5}), Mode: "complete", Budget: budget, Select: []string{"n"}})
	}
	forget := func(s *Store, dir string) { // what was decoded, and fetched
		s.vols.vecs.m, s.vols.vecs.bytes, s.vols.ann.l = nil, 0, nil
		s.vols.vecs.lru.Init()
		s.vols.cache.mu.Lock()
		s.vols.cache.cur, s.vols.cache.old, s.vols.cache.bytes = nil, nil, 0
		s.vols.cache.mu.Unlock()
		closeRemoteStore(dir)
	}
	net := df255Tiers(t, dir, map[string]string{"history": "hot", "current": "cold"}, 64<<20, true) // maps are where current content is
	s = df255Fresh(t, dir, net)
	rest := int64(-1) // what opening the generation reads before there is an account
	for range 2 {
		a := must2(ask(s, nil))
		is := net.gets.Load() - a.Stats.Reads.Requests
		if a.Stats.Reads.Requests == 0 || is < 0 || is > 12 || rest >= 0 && is > rest {
			t.Fatalf("%d requests, %d of them before, the account says %+v", net.gets.Load(), rest, *a.Stats.Reads)
		}
		rest = is
		forget(s, dir)
		net.gets.Store(0)
	}
	if _, err := ask(s, &VectorBudget{Bytes: new(int64(0))}); !errors.Is(err, errVectorBudget) {
		t.Fatalf("map nodes that were forgotten cost nothing: %v", err)
	}
	mustOK(t, s.Close())

	dir = t.TempDir()
	s = must2(OpenStore(dir))
	id, _, _, gens = df255Course(t, s, r)
	mustOK(t, s.Close())
	net = df255Tiers(t, dir, map[string]string{"history": "cold"}, 64<<10, false)
	s = df255Fresh(t, dir, net)
	defer s.Close()
	must2(ask(s, &VectorBudget{Bytes: new(int64(0))})) // all is here
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	if rep := must2(s.remoteOffload(opt)); rep.Packs == 0 {
		t.Fatal("nothing was offloaded")
	}
	s.reloadPacks()
	forget(s, dir)
	if _, err := ask(s, &VectorBudget{Bytes: new(int64(0))}); !errors.Is(err, errVectorBudget) {
		t.Fatalf("packs went away and a question did not see it: %v", err)
	}
	if a := must2(ask(s, nil)); a.Stats.Reads.Requests == 0 {
		t.Fatalf("%+v", *a.Stats.Reads)
	}
}

// A snapshot is answered by what it names: after its source and index went on, after retention, in an archive's new home, in a fork; and says what is missing.
func TestDF255Snapshots(t *testing.T) {
	df249Set(t, &annFlat, 200)
	r := rand.New(rand.NewPCG(255, 5))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, index, models, gens := df255Course(t, s, r, &VectorIndexBuild{Kind: "quant", Metric: "cosine"}) // of another metric: kept, and no help
	keep := func(gen uint64, series string) *VectorSnapshot {
		t.Helper()
		return must2(s.VectorSnapshotKeep(id, &VectorKeep{Generation: gen, Name: "release", Series: series}))
	}
	one := keep(gens[0], "")
	series, _, _ := strings.Cut(one.Snapshot, "@")
	three, four := keep(gens[2], series), keep(0, series)
	if len(one.Indexes) != 2 || one.Indexes[0].ID != index || len(three.Indexes) != 0 || len(three.Why) != 2 || len(four.Indexes) != 2 || four.Source.Generation != gens[3] || four.Snapshot != series+"@3" {
		t.Fatalf("%+v %+v %+v", one, three, four)
	}
	// The same operation again is the same snapshot; other requests are refused.
	op := newUUIDv7()
	a, b := must2(s.VectorSnapshotKeep(id, &VectorKeep{Name: "x", Operation: op})), must2(s.VectorSnapshotKeep(id, &VectorKeep{Name: "x", Operation: op}))
	if a.Snapshot != b.Snapshot {
		t.Fatalf("%+v %+v", a, b)
	}
	other := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	plain := must2(s.TypedCreate(df244Schema(t, `{"fields":[{"name":"id","type":"int64"}],"key":["id"]}`), "")).ID
	for _, x := range []struct {
		id  string
		q   VectorKeep
		err error
	}{{id, VectorKeep{}, errVectors}, {id, VectorKeep{Name: "a/b"}, errVectors}, {id, VectorKeep{Name: "x", Generation: gens[2], Indexes: []string{index}}, errAnnStale}, {id, VectorKeep{Name: "x", Indexes: []string{other}}, errNoAnn},
		{id, VectorKeep{Series: newUUIDv7()}, errNoSuchFileTree}, {other, VectorKeep{Series: series}, errVolumeConflict}, {plain, VectorKeep{Name: "x"}, errVectors}, {id, VectorKeep{Name: "x", Generation: 99}, errNoSuchRecords}} {
		if got, err := s.VectorSnapshotKeep(x.id, &x.q); !errors.Is(err, x.err) {
			t.Fatalf("%+v: %+v %v, want %v", x.q, got, err, x.err)
		}
	}
	// The collection and its index go on, and retention takes all it may.
	rows := df251Islands(r, 400)
	df251Load(t, s, id, rows, VectorLoad{})
	must2(s.VectorIndexRefresh(t.Context(), index, 0, true))
	must2(s.RecordsRetain(id, 1))
	must2(s.RecordsRetain(index, 1))
	if left := must2(s.RecordsGenerations(id)); !slices.Contains(left, gens[0]) || slices.Contains(left, gens[1]) || !slices.Contains(left, gens[2]) {
		t.Fatalf("retention left %v of %v", left, gens)
	}
	asks := [][]float32{{1, 2, 3, 4, 5}, rows[3].Emb, {9, 0, 1, 0, 9}}
	check := func(s *Store, name string, gen uint64, mode string, way string) *VectorAnswers {
		t.Helper()
		vtOnly = way
		defer func() { vtOnly = "" }()
		a, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, Snapshot: name, Field: "emb", K: 7, Vectors: df251Asks(asks...), Mode: mode})
		mustOK(t, err)
		if a.Snap != name || a.Root.Generation != gen || a.Root.Commitment == "" || a.Stats.Way != way {
			t.Fatalf("snapshot %s: %+v %+v", name, a.Root, a.Stats)
		}
		for i, v := range asks {
			if got, want := df251Hits(a.Hits[i]), df251Want(models[gen].nearest("l2sq", v, 7, func(df251Row) bool { return true })); a.Stats.Complete && !slices.Equal(got, want) {
				t.Fatalf("snapshot %s: %v, want %v", name, got, want)
			}
		}
		return a
	}
	for _, way := range []string{"rows", "codes", "walk"} {
		if a := check(s, one.Snapshot, gens[0], "", way); way != "rows" && *a.Stats.IndexAt != one.Indexes[0] {
			t.Fatalf("%+v, the snapshot names %+v", a.Stats.IndexAt, one.Indexes[0])
		}
	}
	if a := check(s, three.Snapshot, gens[2], "complete", "rows"); len(a.Stats.Why) == 0 || !strings.Contains(a.Stats.Why[0], "no index") {
		t.Fatalf("%+v", a.Stats)
	}
	if _, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, Snapshot: three.Snapshot, Field: "emb", K: 7, Vectors: df251Asks(asks...), Mode: "approx"}); !errors.Is(err, errIndexStale) {
		t.Fatalf("an index that the snapshot does not name answered: %v", err)
	}
	// A record that somebody else made may name what does not go together, or what is not there as it says.
	craft := func(change func(m []CaptureMember)) string {
		rec := CaptureRecord{Format: captureFormat, Version: captureVersion, Name: "x", Series: newUUIDv7(), Generation: 1, Operation: newUUIDv7(), Created: time.Now().UTC(), Members: []CaptureMember{
			{Name: "vectors", Kind: "records", ID: id, Generation: gens[3], Commitment: four.Source.Commitment}, {Name: "index-1", Kind: "records", ID: index, Generation: one.Indexes[0].Generation, Commitment: one.Indexes[0].Commitment}}}
		change(rec.Members)
		w := must2(s.fileTreeNewOnly(rec.Series))
		defer w.Close()
		mustOK(t, rec.write(w))
		must2(w.Commit())
		return rec.Series + "@1"
	}
	other1 := craft(func([]CaptureMember) {})
	if a := check(s, other1, gens[3], "complete", "rows"); !strings.Contains(strings.Join(a.Stats.Why, ";"), "other contents") {
		t.Fatalf("an index of another generation: %+v", a.Stats)
	}
	wrong := strings.Repeat("0", 64)
	if x := must2(s.VectorSnapshotAt(craft(func(m []CaptureMember) { m[1].Commitment = wrong }))); len(x.Missing) != 1 {
		t.Fatalf("%+v", x)
	}
	if _, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, Snapshot: craft(func(m []CaptureMember) { m[0].Commitment = wrong }), Field: "emb", K: 7, Vectors: df251Asks(asks...)}); !errors.Is(err, errRecordsConflict) {
		t.Fatalf("a source of another commitment: %v", err)
	}
	// A question by another metric finds no index of it.
	if a, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, Snapshot: one.Snapshot, Field: "emb", Metric: "ip", K: 7, Vectors: df251Asks(asks...), Mode: "complete"}); err != nil || a.Stats.Way != "rows" || a.Stats.IndexAt != nil {
		t.Fatalf("%v %+v", err, a.Stats)
	}
	// A fork of the generation has the same contents: the index that is named answers for it, and only then.
	fork := must2(s.RecordsFork(id, gens[0], ""))
	q := &VectorQuery{Version: 1, From: RecordsAt{ID: fork.ID}, Field: "emb", K: 7, Vectors: df251Asks(asks...), Mode: "approx", Index: index}
	if a := must2(s.VectorsQuery(t.Context(), q)); a.Stats.Way != "walk" || a.Stats.IndexAt.Generation != one.Indexes[0].Generation {
		t.Fatalf("%+v", a.Stats)
	}
	must2(s.TypedCommit(fork.ID, &TypedBatch{Raw: []json.RawMessage{json.RawMessage(`{"op":"delete","key":` + rows[0].keyJSON() + `}`), json.RawMessage(`{"op":"put","row":{"tag":"zz","id":1,"n":1}}`)}}))
	if _, err := s.VectorsQuery(t.Context(), q); !errors.Is(err, errIndexStale) {
		t.Fatalf("an index of other contents answered for a fork: %v", err)
	}
	if l := must2(s.VectorSnapshots(id)); len(l) != 7 || l[0].Snapshot != one.Snapshot || len(must2(s.VectorSnapshots(other))) != 0 {
		t.Fatalf("%+v", l)
	}
	mustOK(t, s.Close())

	// The archive of a snapshot has both; where it is brought in, it answers as it did, though neither was ever the newest there.
	file := filepath.Join(t.TempDir(), "a.tar")
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	run := func(args ...string) string {
		t.Helper()
		var out, errs bytes.Buffer
		c := exec.Command(bin, args...)
		c.Stdout, c.Stderr = &out, &errs
		if err := c.Run(); err != nil {
			t.Fatalf("%q: %v %s", args, err, errs.String())
		}
		return out.String() + errs.String()
	}
	to := t.TempDir()
	mustOK(t, must2(OpenStore(to)).Close())
	run("capture", "archive", "-store", dir, "-out", file, one.Snapshot)
	run("archive", "import", "-store", to, file)
	s = must2(OpenStore(to))
	for _, way := range []string{"rows", "codes", "walk"} {
		check(s, one.Snapshot, gens[0], "", way)
	}
	if x := must2(s.VectorSnapshotAt(one.Snapshot)); len(x.Missing) != 0 {
		t.Fatalf("%+v", x)
	}
	mustOK(t, s.Close())
	if out := run("vectors", "query", "-store", to, "-snapshot", one.Snapshot, "-field", "emb", "-vector", "[1,2,3,4,5]", "-k", "3", "-mode", "complete"); strings.Count(out, `"query":0`) != 3 || !strings.Contains(out, one.Source.Commitment) {
		t.Fatal(out)
	}
	if out := run("vectors", "snapshots", "-store", to); !strings.Contains(out, one.Snapshot) {
		t.Fatal(out)
	}
	if out := run("vectors", "places", id, "-store", to, "-field", "emb"); !strings.Contains(out, one.Indexes[0].Commitment) || !strings.Contains(out, one.Source.Commitment) {
		t.Fatal(out)
	}
	if out := run("vectors", "query", id, "-store", to, "-gen", fmt.Sprint(gens[0]), "-field", "emb", "-vector", "[1,2,3,4,5]", "-explain", "-remote-bytes", "0", "-remote-requests", "0", "-expect-questions", "9"); !strings.Contains(out, `"way":"codes"`) {
		t.Fatal(out)
	}
	if out := run("vectors", "keep", id, "-store", to, "-name", "again", "-index", index); !strings.Contains(out, one.Indexes[0].Commitment) {
		t.Fatal(out)
	}
	// Without its index the snapshot says so, and the rows answer.
	s = must2(OpenStore(to))
	defer s.Close()
	mustOK(t, s.RecordsDelete(index))
	if x := must2(s.VectorSnapshotAt(one.Snapshot)); len(x.Missing) != 1 || !strings.Contains(x.Missing[0], index) {
		t.Fatalf("%+v", x)
	}
	if a := check(s, one.Snapshot, gens[0], "complete", "rows"); len(a.Stats.Why) == 0 || !strings.Contains(a.Stats.Why[0], index) {
		t.Fatalf("%+v", a.Stats)
	}
	// An index that was made anew under the collection is not the one that the snapshot names.
	must2(s.VectorIndexCreate(t.Context(), id, &VectorIndexBuild{Field: "emb", Without: true}))
	check(s, one.Snapshot, gens[0], "complete", "rows")
	mustOK(t, s.RecordsDelete(id))
	if _, err := s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, Snapshot: one.Snapshot, Field: "emb", K: 1, Vectors: df251Asks(asks[0])}); !errors.Is(err, errNoSuchRecords) {
		t.Fatalf("a snapshot without its source: %v", err)
	}
	for _, q := range []VectorQuery{{Snapshot: "x"}, {Snapshot: one.Snapshot, From: RecordsAt{ID: id}}, {From: RecordsAt{ID: id}, Expect: -1}, {From: RecordsAt{ID: id}, Budget: &VectorBudget{Bytes: new(int64(-1))}}, {From: RecordsAt{ID: id}, Mode: "complete", Effort: 3}} {
		q.Version, q.Field, q.K, q.Vectors = 1, "emb", 1, df251Asks(asks[0])
		if _, err := s.VectorsQuery(t.Context(), &q); !errors.Is(err, errVectors) {
			t.Fatalf("%+v: %v", q, err)
		}
	}
	if _, err := s.VectorSnapshotAt(newUUIDv7()); !errors.Is(err, errVectorSnap) {
		t.Fatal(err)
	}
}

// What the group made, together: a build in parts that is under way beside the graph that answers, loads that bring all kinds of index along, a
// snapshot taken in between, and then history that is remote. Every way of every index answers for what it names, and the build still ends well.
func TestDF255Group(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	df249Set(t, &remoteHedge, false)
	df249Set(t, &annPartBytes, int64(100<<10))
	r := rand.New(rand.NewPCG(255, 9))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id := must2(s.TypedCreate(df244Schema(t, df251Schema(df251Dim)), "")).ID
	rows := df251Islands(r, 1600)
	m := df251Map(rows)
	models := map[uint64]df251Rows{}
	load := func(part []df251Row, op string, indexes ...string) uint64 {
		t.Helper()
		l := VectorLoad{To: id, Op: op, Field: "emb", Source: fmt.Sprint(r.Uint64())}
		at := must2(s.VectorLoadBegin(l))
		must2(s.VectorLoadPart(at.Stage, df251Part(0, part, false)))
		res := must2(s.VectorLoadCommit(t.Context(), at.Stage, int64(len(part)), "", indexes))
		if len(res.Behind) > 0 {
			t.Fatalf("indexes were left behind: %v", res.Behind)
		}
		c := df251Rows{}
		for k, v := range m {
			c[k] = v
		}
		models[res.Root.Gen] = c
		return res.Root.Gen
	}
	load(rows, "put")
	kinds := map[string]string{}
	for _, kind := range []string{"graph", "cells", "quant"} {
		kinds[kind] = must2(s.VectorIndexCreate(t.Context(), id, &VectorIndexBuild{Field: "emb", Kind: kind, Tune: VectorTune{Sample: 50}})).ID
	}
	graph := kinds["graph"]
	change := func(from int) []df251Row {
		part := slices.Clone(rows[from : from+150])
		for i := range part {
			part[i].Emb = df251Vec(r, df251Dim)
			m[part[i].key()] = part[i]
		}
		return part
	}
	// A transaction takes all three along, and so does not wait for a build.
	gens := []uint64{load(change(0), "update", "all")}
	// The graph is built anew, step by step, and answers meanwhile.
	x, err := s.VectorIndexAdvance(t.Context(), graph, 0, true, 2)
	if err != nil && !errors.Is(err, errAnnPaused) {
		t.Fatal(err)
	}
	if x == nil || x.Building == nil || !x.Head {
		t.Fatalf("a build in parts beside the graph that answers: %+v %v", x, err)
	}
	snap := must2(s.VectorSnapshotKeep(id, &VectorKeep{Name: "between"}))
	if len(snap.Indexes) != 3 || snap.Source.Generation != gens[0] {
		t.Fatalf("%+v", snap)
	}
	gens = append(gens, load(change(300), "update", "all"))
	for _, ix := range kinds {
		must2(s.VectorIndexRefresh(t.Context(), ix, 0, false))
		if b := must2(json.Marshal(must2(s.vectorsOp(t.Context(), nil, "GET vectors/index-check", url.Values{"id": {ix}}.Encode(), nil)))); bytes.Contains(b, []byte(`"problems"`)) {
			t.Fatalf("%s: %s", ix, b)
		}
	}
	if x := must2(s.vectorIndexAt(graph, id)); x.Building != nil || !x.Head {
		t.Fatalf("the build did not end: %+v", x)
	}
	gens = append(gens, load(change(700), "update", "all"))
	must2(s.RecordsRetain(id, 1))
	for _, ix := range kinds {
		must2(s.RecordsRetain(ix, 1))
	}
	mustOK(t, s.Close())
	net := df255Cold(t, dir, false)
	for _, c := range []struct {
		snapshot string
		gen      uint64
	}{{snap.Snapshot, gens[0]}, {"", gens[2]}} {
		for kind, ix := range kinds {
			for _, mode := range []string{"complete", "approx"} {
				s = df255Fresh(t, dir, net)
				v := df251Vec(r, df251Dim)
				q := &VectorQuery{Version: 1, Snapshot: c.snapshot, Field: "emb", K: 8, Vectors: df251Asks(v), Mode: mode, Index: ix}
				if c.snapshot == "" {
					q.From = RecordsAt{ID: id, Generation: c.gen}
				}
				if mode == "approx" {
					q.Recall = 0.8
				}
				vtOnly = map[string]string{"complete": "codes"}[mode]
				a, err := s.VectorsQuery(t.Context(), q)
				vtOnly = ""
				mustOK(t, err)
				if a.Stats.IndexAt == nil || a.Stats.IndexAt.ID != ix || a.Root.Generation != c.gen || a.Stats.Reads.Requests != net.gets.Load() || (a.Stats.Reads.Requests > 0) != (c.snapshot != "") {
					t.Fatalf("%s %s %+v: %+v %+v, %d requests", kind, mode, c, a.Stats, *a.Stats.Reads, net.gets.Load())
				}
				want := df251Want(models[c.gen].nearest("l2sq", v, 8, func(df251Row) bool { return true }))
				if got := df251Hits(a.Hits[0]); a.Stats.Complete && !slices.Equal(got, want) || mode == "complete" && !a.Stats.Complete {
					t.Fatalf("%s %s: %+v\n%v, want\n%v", kind, mode, a.Stats, got, want)
				}
				mustOK(t, s.Close())
			}
		}
	}
	// Of what is local, a graph answers an expression: only for it the rows that are selected are weighed against the index (section 16zz12).
	df249Set(t, &vtPrices.step, 1e7) // dear without one
	s = must2(OpenStore(dir))
	defer s.Close()
	for _, mode := range []string{"", "approx"} {
		for range 10 {
			n := int64(1 + r.IntN(20))
			q := &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gens[2]}, Field: "emb", K: 8, Vectors: df251Asks(df251Vec(r, df251Dim)), Mode: mode, Effort: 40, Where: &QueryExpr{Field: "n", Op: "lt", Value: json.RawMessage(fmt.Sprint(n))}}
			if a := must2(s.VectorsQuery(t.Context(), q)); a.Stats.Way == "cells" || a.Stats.Index != "" && !strings.HasPrefix(a.Stats.Index, graph) {
				t.Fatalf("mode %q, where n < %d: %+v", mode, n, a.Stats)
			}
		}
	}
}

// A snapshot and what it names stay with their owner.
func TestDF255Owners(t *testing.T) {
	s := newTestStore(t)
	cfg := df145Serve(t, s)
	df231Owner(t, s, "one")
	df231Owner(t, s, "two")
	a, b := df231At(cfg, "one"), df231At(cfg, "two")
	call := func(c syncClientConfig, op string, q url.Values, body []byte, want int) []byte {
		t.Helper()
		method, name, _ := strings.Cut(op, " ")
		resp, data, err := c.signAndDo(t.Context(), method, zeros3RecordsPrefix+name+"?"+q.Encode(), body, nil)
		mustOK(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s: %d %s", op, resp.StatusCode, data)
		}
		return data
	}
	var root struct{ ID string }
	mustOK(t, json.Unmarshal(call(a, "POST typed/create", nil, []byte(df251Schema(df251Dim)), 200), &root))
	on := url.Values{"id": {root.ID}}
	df251Load(t, s, root.ID, []df251Row{{Tag: "a", ID: 1, Emb: []float32{1, 2, 3, 4, 5}}, {Tag: "a", ID: 2, Emb: []float32{1, 2, 3, 4, 9}}}, VectorLoad{})
	call(a, "POST vectors/index-build", on, []byte(`{"field":"emb"}`), 200)
	call(b, "POST vectors/keep", on, []byte(`{"name":"x"}`), 404)
	var x VectorSnapshot
	mustOK(t, json.Unmarshal(call(a, "POST vectors/keep", on, []byte(`{"name":"x"}`), 200), &x))
	series, _, _ := strings.Cut(x.Snapshot, "@")
	if len(x.Indexes) != 1 || s.ownerOf("tree", series) == nil {
		t.Fatalf("%+v", x)
	}
	named := url.Values{"snapshot": {x.Snapshot}}
	call(b, "GET vectors/snapshots", named, nil, 404)
	call(a, "GET vectors/snapshots", named, nil, 200)
	if got := call(b, "GET vectors/snapshots", nil, nil, 200); string(bytes.TrimSpace(got)) != "[]" {
		t.Fatalf("another's snapshots: %s", got)
	}
	if got := call(a, "GET vectors/snapshots", on, nil, 200); !bytes.Contains(got, []byte(x.Snapshot)) {
		t.Fatalf("%s", got)
	}
	call(b, "GET vectors/places", url.Values{"id": {root.ID}, "field": {"emb"}}, nil, 404)
	call(a, "GET vectors/places", url.Values{"id": {root.ID}, "field": {"emb"}}, nil, 200)
	ask := []byte(`{"version":1,"snapshot":"` + x.Snapshot + `","field":"emb","k":1,"vectors":[[1,2,3,4,4]]}`)
	call(b, "POST vectors/query", nil, ask, 404)
	if got := call(a, "POST vectors/query", nil, ask, 200); !bytes.Contains(got, []byte(`"hits":[[{"key":["a",1],"distance":1,`)) {
		t.Fatalf("%s", got)
	}
	// An index of one owner is not used, nor kept, for another who names it; nor is a series gone on with.
	var mine struct{ ID string }
	mustOK(t, json.Unmarshal(call(b, "POST typed/create", nil, []byte(df251Schema(df251Dim)), 200), &mine))
	call(b, "POST vectors/query", nil, []byte(`{"version":1,"from":{"id":"`+mine.ID+`"},"index":"`+x.Indexes[0].ID+`","field":"emb","k":1,"vectors":[[1,2,3,4,4]]}`), 404)
	call(b, "POST vectors/keep", url.Values{"id": {mine.ID}}, []byte(`{"name":"x","indexes":["`+x.Indexes[0].ID+`"]}`), 404)
	call(b, "POST vectors/keep", url.Values{"id": {mine.ID}}, []byte(`{"series":"`+series+`"}`), 404)
}

// Questions to a cold generation at once, with a budget or without, and a collection that goes on and whose old generations are taken away meanwhile.
func TestDF255Beside(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	r := rand.New(rand.NewPCG(255, 6))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, index, models, gens := df255Course(t, s, r)
	snap := must2(s.VectorSnapshotKeep(id, &VectorKeep{Generation: gens[0], Name: "x"}))
	mustOK(t, s.Close())
	net := df255Cold(t, dir, false)
	s = df255Fresh(t, dir, net)
	defer s.Close()
	var wg sync.WaitGroup
	ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()
	for w := range 6 {
		r := rand.New(rand.NewPCG(255, uint64(100+w)))
		wg.Go(func() {
			for range 15 {
				v := df251Vec(r, df251Dim)
				q := &VectorQuery{Version: 1, Snapshot: snap.Snapshot, Field: "emb", K: 6, Vectors: df251Asks(v), Mode: []string{"exact", "complete", "approx"}[w%3]}
				if w == 4 {
					q.Budget = &VectorBudget{Bytes: new(int64(r.IntN(1 << 20)))}
				}
				a, err := s.VectorsQuery(ctx, q)
				if w == 4 && errors.Is(err, errVectorBudget) {
					continue
				}
				if err != nil {
					t.Error(err)
					return
				}
				if want := df251Want(models[gens[0]].nearest("l2sq", v, 6, func(df251Row) bool { return true })); a.Stats.Complete && !slices.Equal(df251Hits(a.Hits[0]), want) {
					t.Errorf("%v, want %v", df251Hits(a.Hits[0]), want)
				}
			}
		})
	}
	for i := range 3 {
		df251Load(t, s, id, df251Islands(r, 50), VectorLoad{})
		must2(s.VectorIndexRefresh(t.Context(), index, 0, i == 1))
		must2(s.RecordsRetain(id, 1))
		must2(s.RecordsRetain(index, 1))
	}
	wg.Wait()
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.VectorsQuery(ended, &VectorQuery{Version: 1, Snapshot: snap.Snapshot, Field: "emb", K: 6, Vectors: df251Asks([]float32{1, 2, 3, 4, 5}), Mode: "complete"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("a request that was given up: %v", err)
	}
}

// What questions pay for a few rows at a time counts towards fetching all, and is forgotten when that is done.
func TestDF255Paid(t *testing.T) {
	df249Set(t, &annFlat, 200)
	df249Set(t, &annPageBytes, 1<<10)
	df249Set(t, &vecCacheBytes, int64(64<<20))
	r := rand.New(rand.NewPCG(255, 7))
	dir := t.TempDir()
	s := must2(OpenStore(dir))
	id, _, _, gens := df255Course(t, s, r)
	mustOK(t, s.Close())
	net := df255Cold(t, dir, false)
	s = df255Fresh(t, dir, net)
	defer s.Close()
	ask := func(way string) *VectorAnswers {
		t.Helper()
		vtOnly = way
		defer func() { vtOnly = "" }()
		return must2(s.VectorsQuery(t.Context(), &VectorQuery{Version: 1, From: RecordsAt{ID: id, Generation: gens[0]}, Field: "emb", K: 3, Vectors: df251Asks(df251Vec(r, df251Dim)), Mode: "complete", Explain: way == ""}))
	}
	paid := func() float64 {
		for k, z := range s.vols.sizes.m {
			if strings.HasPrefix(k.part, "vectors") {
				return math.Float64frombits(z.paid.Load())
			}
		}
		t.Fatal("no size")
		return 0
	}
	price := func() float64 { return ask("").Stats.Ways[0].MS }
	before := price()
	ask("codes")
	now := paid()
	if after := price(); now <= 0 || after >= before {
		t.Fatalf("paid %v, a price of %v after %v", now, after, before)
	}
	if a := ask("rows"); a.Stats.Way != "rows" || paid() != 0 {
		t.Fatalf("%+v, paid %v", a.Stats, paid())
	}
	if a := ask("codes"); a.Stats.Reads.Requests != 0 || paid() != 0 {
		t.Fatalf("all is here: %+v, paid %v", *a.Stats.Reads, paid())
	}
}

// What is read once is shared by the questions that are expected, and a price rises with what it has to fetch.
func TestDF255Prices(t *testing.T) {
	if n := vtSpread(0, 5) + vtSpread(1, 1); n != 1 || vtSpread(100, 1) < .999 || vtSpread(100, 1e6) < 99.9 || vtSpread(100, 1e6) > 100 {
		t.Fatalf("%v", n)
	}
	var h vtMost
	l := []float64{5, 1, 4, 4, math.Inf(1), 0, 9, 2}
	for i, x := range l {
		h.add(x, 3)
		want := slices.Sorted(slices.Values(l[:i+1]))
		if want = want[:min(3, len(want))]; h[0] != want[len(want)-1] || !slices.Equal(slices.Sorted(slices.Values(h)), want) {
			t.Fatalf("%v, want %v", h, want)
		}
	}
	ws := make([]remoteWant, 10)
	for i := range ws {
		ws[i].hi = int64(i)
	}
	n, at := 0, 0
	for l := range vtWindows(ws, 12) {
		for range l {
			if ws[at].hi != int64(at) {
				t.Fatal("order")
			}
			at++
		}
		n++
	}
	if at != 10 || n != 3 { // 0 to 5, 6 and 7, 8 and 9
		t.Fatalf("%d in %d windows", at, n)
	}
	// Where the best way is over the budget another one is taken that is not, and one that is not complete only if it is much cheaper.
	for _, c := range []struct {
		budget VectorBudget
		want   string
	}{{VectorBudget{}, "rows"}, {VectorBudget{Bytes: new(int64(50))}, "codes"}, {VectorBudget{Requests: new(int64(4))}, "codes"}, {VectorBudget{Bytes: new(int64(9))}, "walk"}, {VectorBudget{Bytes: new(int64(1))}, ""}} {
		x := &vqAt{reads: &vecReads{p: &remotePlanner{}, budget: c.budget}}
		l := []*VectorWay{{Way: "rows", MS: 10, Reads: VectorReads{Remote: 100, Requests: 9}}, {Way: "codes", MS: 12, Reads: VectorReads{Remote: 10, Requests: 2}}, {Way: "walk", MS: 9, Reads: VectorReads{Remote: 5, Requests: 1}}}
		got := ""
		if w := x.choose(&VectorQuery{}, l); w != nil {
			got = w.Way
		}
		if got != c.want || (c.budget.Bytes != nil || c.budget.Requests != nil) && !strings.HasPrefix(l[0].Not, "over the budget") {
			t.Fatalf("%+v: %q, want %q: %+v", c.budget, got, c.want, l[0])
		}
	}
	if (*vecReads)(nil).on() || (*vecReads)(nil).take(ws) != nil || (*vecReads)(nil).spent() != nil || (*vecReads)(nil).roll(ws).at(3) != nil {
		t.Fatal("no account")
	}
}
