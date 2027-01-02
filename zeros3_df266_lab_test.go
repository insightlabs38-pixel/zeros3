//go:build df266lab

package main

// The lab of DF266: traces of testing-harnesses/deep-frontier/DF266/code/trace.py through events, index and result, against a scan and against making all anew, with answers for code/oracle.py.
//
//	DF266_TRACE=DIR/NAME.events.jsonl [DF266_ANSWERS=DIR] [DF266_EVERY=K] go test -tags df266lab -run TestDF266Lab -v

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type df266Times []time.Duration

func (l df266Times) String() string {
	if len(l) == 0 {
		return "-"
	}
	s := slices.Sorted(slices.Values(l))
	ms := func(d time.Duration) string { return strconv.FormatFloat(float64(d.Microseconds())/1000, 'g', 4, 64) }
	return fmt.Sprintf("p50 %s p95 %s max %s ms (%d)", ms(s[len(s)/2]), ms(s[len(s)*95/100]), ms(s[len(s)-1]), len(s))
}

func df266Disk(dir string) (n int64) {
	filepath.Walk(dir, func(_ string, i os.FileInfo, err error) error {
		if err == nil && i.Mode().IsRegular() {
			n += i.Size()
		}
		return nil
	})
	return n
}

func TestDF266Lab(t *testing.T) {
	name := os.Getenv("DF266_TRACE")
	if name == "" {
		t.Skip("DF266_TRACE is not set")
	}
	every, _ := strconv.Atoi(os.Getenv("DF266_EVERY"))
	every = max(every, 1)
	s := newTestStore(t)
	schema, err := os.ReadFile(strings.Replace(name, "events.jsonl", "schema.json", 1))
	mustOK(t, err)
	root, err := s.GraphCreate(df260Schema(t, string(schema)), "")
	mustOK(t, err)
	ctx, id := t.Context(), root.ID
	ix, err := s.TemporalCreate(ctx, id, 0, TemporalDef{Kind: "index"}, "")
	mustOK(t, err)
	at := "1990-01-01T00:00:00Z"
	res, err := s.TemporalCreate(ctx, id, 0, TemporalDef{Kind: "result"}, at)
	mustOK(t, err)
	f, err := os.Open(name)
	mustOK(t, err)
	defer f.Close()
	in := bufio.NewScanner(f)
	in.Buffer(nil, 1<<20)
	rules := &TemporalRules{Make: true}
	took := map[string]*df266Times{}
	bytesOf := map[string]int64{}
	clock := func(what string, fn func()) {
		if took[what] == nil {
			took[what] = &df266Times{}
		}
		at := time.Now()
		fn()
		*took[what] = append(*took[what], time.Since(at))
	}
	var events []TemporalEvent
	n, said := 0, 0
	how := map[string]int{}
	var changed, rows int64
	ats := []string{at}
	count := strings.Count(string(must2(os.ReadFile(name))), `{"batch":true}`)
	for in.Scan() {
		if in.Text() != `{"batch":true}` {
			var e TemporalEvent
			mustOK(t, json.Unmarshal(in.Bytes(), &e))
			if e.Valid != nil {
				if x := strings.Trim(string(e.Valid[0]), `"`); x != "null" && x > at {
					at = x
				}
			}
			events = append(events, e)
			continue
		}
		n++
		said += len(events)
		clock("apply", func() {
			r, err := s.TemporalApply(ctx, id, rules, events, 0, "")
			mustOK(t, err)
			if r.Batch != nil {
				bytesOf["graph"] += r.Batch.NodeBytes
			}
		})
		events = events[:0]
		refresh := func(what string, x *TemporalMade, o TemporalRefreshOptions) (m *TemporalMade) {
			clock(what, func() {
				m, err = s.TemporalRefresh(ctx, x.Root.ID, o)
				mustOK(t, err)
			})
			how[what+" "+m.How]++
			bytesOf[what] += m.NodeBytes
			return m
		}
		refresh("index", ix, TemporalRefreshOptions{})
		m := refresh("result", res, TemporalRefreshOptions{At: at, Index: ix.Root.ID})
		changed += m.Changed
		for k, x := range []string{id, ix.Root.ID, res.Root.ID} { // what a copy of each version would write
			head := must2(s.RecordsRootAt(x, 0))
			bytesOf[[]string{"graph whole", "index whole", "result whole"}[k]] += head.KeyBytes + head.ValueBytes
		}
		rows += m.Rows
		ats = append(ats, at)
		if n%every != 0 && n != count {
			continue
		}
		// The same made anew, in the same place, so that time is compared with time; and as a collection of its own, for its bytes and digest.
		before := df266Contents(m.Root)
		x := refresh("result anew", res, TemporalRefreshOptions{At: at, Anew: true})
		if df266Contents(x.Root) != before {
			t.Fatalf("batch %d: by differences and anew are not the same", n)
		}
		y := must2(s.RecordsRootAt(ix.Root.ID, 0))
		x = refresh("index anew", ix, TemporalRefreshOptions{Anew: true})
		if df266Contents(x.Root) != df266Contents(y) {
			t.Fatalf("batch %d: the index is not the same", n)
		}
		if dir := os.Getenv("DF266_ANSWERS"); dir != "" {
			df266Answer(t, s, id, res.Root.ID, ix.Root.ID, at, n, filepath.Join(dir, fmt.Sprintf("%s.%d.json", strings.Split(filepath.Base(name), ".")[0], n)))
			back := ats[1+len(ats)/2] // an instant of the past, as known now
			_, err := s.TemporalRefresh(ctx, res.Root.ID, TemporalRefreshOptions{At: back, Index: ix.Root.ID})
			mustOK(t, err)
			df266Answer(t, s, id, res.Root.ID, ix.Root.ID, back, n, filepath.Join(dir, fmt.Sprintf("%s.%d.back.json", strings.Split(filepath.Base(name), ".")[0], n)))
			_, err = s.TemporalRefresh(ctx, res.Root.ID, TemporalRefreshOptions{At: at, Index: ix.Root.ID})
			mustOK(t, err)
		}
	}
	mustOK(t, in.Err())
	g, err := s.GraphOpen(id, 0)
	mustOK(t, err)
	defer g.Close()
	v, e := g.Counts()
	xr := must2(s.TemporalOpen(ix.Root.ID, 0))
	rr := must2(s.TemporalOpen(res.Root.ID, 0))
	t.Logf("%s: %d events in %d batches; %d vertices, %d edges, %d pieces; at the end %+v", filepath.Base(name), said, n, v, e, xr.levels.pieces, rr.Sums())
	t.Logf("how %v; edges that changed in a result, mean %d; its rows written, mean %d", how, changed/int64(n), rows/int64(n))
	for _, k := range []string{"apply", "index", "index anew", "result", "result anew"} {
		t.Logf("%-12s %s", k, took[k])
	}
	t.Logf("a copy of each version instead: graph %d index %d result %d bytes of rows", bytesOf["graph whole"], bytesOf["index whole"], bytesOf["result whole"])
	t.Logf("node bytes new by kind, all batches: graph %d index %d result %d; rows: index %d bytes, result %d bytes; store %d bytes", bytesOf["graph"], bytesOf["index"], bytesOf["result"],
		xr.rd.root.KeyBytes+xr.rd.root.ValueBytes, rr.rd.root.KeyBytes+rr.rd.root.ValueBytes, df266Disk(s.root))
	// Questions, the ways in turn.
	r := rand.New(rand.NewPCG(1, 1))
	ask := func(what string, q TemporalQuery, index string) (n int) {
		clock(what, func() {
			_, err := s.TemporalEdges(ctx, g, &q, index, func(*TemporalEdge, string) error { n++; return nil })
			mustOK(t, err)
		})
		return n
	}
	by, err := s.TemporalCreate(ctx, id, 0, TemporalDef{Kind: "index", Vertices: true}, "")
	mustOK(t, err)
	t.Logf("an index by vertex too: %d rows, %d bytes, %d new on nodes", by.Root.Records, by.Root.KeyBytes+by.Root.ValueBytes, by.NodeBytes)
	hub, most := uint64(0), int64(0)
	mustOK(t, rr.Vertices(nil, func(v *TemporalVertex) error {
		if v.Out+v.In > most {
			hub, most = v.ID, v.Out+v.In
		}
		return nil
	}))
	got := 0
	for i := range 60 {
		a := ats[1+r.IntN(len(ats)-1)]
		day, err := time.Parse(time.RFC3339, a)
		mustOK(t, err)
		q := TemporalQuery{At: a, Bare: true}
		early := TemporalQuery{Until: ats[1+len(ats)/50], Bare: true} // few edges
		w := TemporalQuery{Since: a, Until: day.Add(24 * time.Hour).Format(time.RFC3339), Bare: true}
		x := ask("at: index", q, ix.Root.ID)
		got += x
		ask("few: index", early, ix.Root.ID)
		ask("day: index", w, ix.Root.ID)
		if i%6 == 0 {
			if y := ask("at: scan", q, ""); x != y {
				t.Fatalf("%d edges by the index, %d by a scan", x, y)
			}
			if x, y := ask("few: index", early, ix.Root.ID), ask("few: scan", early, ""); x != y {
				t.Fatal(x, y)
			}
		}
		q.Vertex, q.Dir = GraphID(hub), "both"
		x, y := ask("at hub, both ways", q, ""), ask("at hub: by vertex", q, by.Root.ID)
		if x != y {
			t.Fatalf("%d edges at the hub, %d by the index", x, y)
		}
		q.Vertex, q.Dir = GraphID(r.Uint64N(v)), "out"
		ask("at a vertex, out", q, "")
		clock("a vertex of a result", func() { _, _, err := rr.Vertex(r.Uint64N(v)); mustOK(t, err) })
	}
	t.Logf("edges at an instant, mean %d; at the hub over all time %d", got/60, must2(g.Degree(hub, GraphBoth, nil)))
	for _, k := range []string{"at: index", "at: scan", "few: index", "few: scan", "day: index", "at hub, both ways", "at hub: by vertex", "at a vertex, out", "a vertex of a result"} {
		t.Logf("%-22s %s", k, took[k])
	}
	// Small changes at the end: one correction of a random edge, and a day on.
	var nodes [4]int64
	for i := range 80 {
		e, _, err := g.Edge(r.Uint64N(e), []string{"rev", "valid_from", "valid_to"})
		mustOK(t, err)
		if e.Values[0].State != TypedPresent {
			continue
		}
		from, _, _ := g.Vertex(e.From, []string{})
		to, _, _ := g.Vertex(e.To, []string{})
		rev, day := e.Values[0].Int()+1000+int64(i), time.UnixMicro(e.Values[1].Int()).UTC().Add(-time.Hour).Format(time.RFC3339)
		ev := TemporalEvent{Edge: &GraphElement{Key: e.Key, Type: g.TypeName(e.Type), From: GraphKey(from.Key), To: GraphKey(to.Key)}, Rev: &rev, Valid: []json.RawMessage{json.RawMessage(strconv.Quote(day)), json.RawMessage("null")}}
		clock("one: apply", func() {
			did, err := s.TemporalApply(ctx, id, rules, []TemporalEvent{ev}, 0, "")
			mustOK(t, err)
			nodes[0] += did.Batch.NodeBytes
		})
		for k, x := range []*TemporalMade{ix, by, res} {
			clock([]string{"one: index", "one: index by vertex", "one: result"}[k], func() {
				m, err := s.TemporalRefresh(ctx, x.Root.ID, TemporalRefreshOptions{})
				mustOK(t, err)
				nodes[k+1] += m.NodeBytes
				if m.How != "differences" {
					t.Error(m.Why)
				}
			})
		}
		if i%4 == 0 {
			a, err := time.Parse(time.RFC3339, ats[len(ats)/2+i/4])
			mustOK(t, err)
			for k := range 2 {
				what := []string{"to another year", "a day on"}[k]
				clock(what, func() {
					m, err := s.TemporalRefresh(ctx, res.Root.ID, TemporalRefreshOptions{At: a.Add(time.Duration(k) * 24 * time.Hour).Format(time.RFC3339), Index: ix.Root.ID})
					mustOK(t, err)
					how[what+" "+m.How]++
				})
			}
		}
	}
	for _, k := range []string{"one: apply", "one: index", "one: index by vertex", "one: result", "to another year", "a day on"} {
		t.Logf("%-22s %s", k, took[k])
	}
	t.Logf("node bytes for one event, mean: graph %d index %d by vertex %d result %d; %v", nodes[0]/80, nodes[1]/80, nodes[2]/80, nodes[3]/80, how)
	_, err = s.TemporalVerify(ctx, res.Root.ID, 0)
	mustOK(t, err)
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	t.Logf("heap from the system %d MB", ms.HeapSys>>20)
}

// df266Answer writes what the head of a result and the index say, by keys.
func df266Answer(t *testing.T, s *Store, id, res, ix, at string, batches int, file string) {
	x := must2(s.TemporalFor(res, must2(s.RecordsRootAt(id, 0)), at))
	defer x.Close()
	g := must2(s.GraphOpen(id, 0))
	defer g.Close()
	key := map[uint64]string{}
	mustOK(t, g.Vertices(GraphScan{Fields: []string{}}, func(v *GraphVertex) error { key[v.ID] = v.Key; return nil }))
	least := map[uint64]string{}
	var l []TemporalVertex
	mustOK(t, x.Vertices(nil, func(v *TemporalVertex) error {
		if k := key[v.ID]; least[v.Component] == "" || k < least[v.Component] {
			least[v.Component] = k
		}
		l = append(l, *v)
		return nil
	}))
	verts := map[string][]any{}
	for _, v := range l {
		verts[key[v.ID]] = []any{v.Out, v.In, v.Neighbours, v.Triangles, least[v.Component]}
	}
	edges := []string{}
	_, err := s.TemporalEdges(t.Context(), g, &TemporalQuery{At: at, Fields: []string{}}, ix, func(e *TemporalEdge, _ string) error { edges = append(edges, e.Key); return nil })
	mustOK(t, err)
	b, err := json.Marshal(map[string]any{"batches": batches, "at": at, "summary": x.Sums(), "vertices": verts, "edges": edges})
	mustOK(t, err)
	mustOK(t, os.WriteFile(file, b, 0o644))
}
