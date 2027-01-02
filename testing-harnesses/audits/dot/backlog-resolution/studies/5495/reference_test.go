package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

type event5476 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativeFactorAdmission5495(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5476"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var ev []event5476
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5476
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		ev = append(ev, x)
	}
	if sc.Err() != nil || len(ev) != 21559 {
		t.Fatal("source", len(ev), sc.Err())
	}
	pRows, hRows, cRows := ev[:4096], ev[2048:8192], ev[1024:7168]
	var hv, ct []int64
	for _, x := range hRows {
		hv = append(hv, x.V)
	}
	for _, x := range cRows {
		ct = append(ct, x.T)
	}
	slices.Sort(hv)
	slices.Sort(ct)
	type qspec struct {
		name               string
		low, high          int64
		hp, cp, count, sum int64
	}
	var qs []qspec
	for _, v := range []struct {
		name string
		h, c int
	}{{"crossover", 999, 950}, {"near", 990, 950}, {"selective-c", 900, 100}, {"broad-c", 750, 250}, {"held01", 975, 5}, {"held02", 950, 50}, {"held03", 850, 150}, {"held04", 650, 350}, {"held05", 500, 500}, {"held06", 250, 500}, {"held07", 750, 750}, {"held08", 900, 900}} {
		q := qspec{name: v.name, low: hv[min(len(hv)-1, len(hv)*v.h/1000)], high: ct[min(len(ct)-1, len(ct)*v.c/1000)]}
		ph := map[string]int64{}
		cv := map[int64]int64{}
		for _, x := range hRows {
			if x.V >= q.low {
				ph[x.Project]++
			}
		}
		for _, x := range cRows {
			if x.T <= q.high {
				cv[x.V]++
			}
		}
		for _, x := range pRows {
			a, b := ph[x.Project], cv[x.V]
			q.hp += a
			q.cp += b
			q.count += a * b
			q.sum += x.V * a * b
		}
		t.Logf("oracle%s hThreshold%d cThreshold%d ph%d pc%d rows%d sum%d", q.name, q.low, q.high, q.hp, q.cp, q.count, q.sum)
		qs = append(qs, q)
	}
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	makeRoot := func(name string, rows []event5476) *RecordsRoot {
		t.Helper()
		r, e := s.TypedCreate(&schema, name)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < len(rows); i += 256 {
			q := &TypedBatch{}
			for j := i; j < min(i+256, len(rows)); j++ {
				x := rows[j]
				z, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": j, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": x.T, "v": x.V}})
				if e != nil {
					t.Fatal(e)
				}
				q.Raw = append(q.Raw, z)
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
		}
		head, e := s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		return head
	}
	p := makeRoot("regret-crossover-p", pRows)
	type layout struct {
		name string
		h, c *RecordsRoot
	}
	var layouts []layout
	for _, name := range []string{"natural", "clustered"} {
		h, c := slices.Clone(hRows), slices.Clone(cRows)
		if name == "clustered" {
			slices.SortStableFunc(h, func(a, b event5476) int {
				if a.V < b.V {
					return -1
				}
				if a.V > b.V {
					return 1
				}
				return 0
			})
			slices.SortStableFunc(c, func(a, b event5476) int {
				if a.T < b.T {
					return -1
				}
				if a.T > b.T {
					return 1
				}
				return 0
			})
		}
		layouts = append(layouts, layout{name, makeRoot(name+"-h", h), makeRoot(name+"-c", c)})
	}

	ctx := context.Background()
	source := func(r *RecordsRoot) SQLFrom {
		return SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	for _, l := range layouts {
		for _, q := range qs {
			for _, budget := range []int64{1 << 20, 4 << 20} {
				req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select count(*),sum(p.v) from p join h on p.project=h.project join c on p.v=c.v where h.v >= $1 and c.t <= $2", Params: []json.RawMessage{json.RawMessage(fmt.Sprint(q.low)), json.RawMessage(fmt.Sprint(q.high))}, From: map[string]SQLFrom{"p": source(p), "h": source(l.h), "c": source(l.c)}}
				ask, e := s.sqlAsk(ctx, &req)
				if e != nil {
					t.Fatal(e)
				}
				shape, ok := shape5487(ask)
				if !ok {
					ask.held.release()
					t.Logf("layout%s cohort%s budget%d shape declined", l.name, q.name, budget)
					continue
				}
				outer := ask.plan.in[0].in[0]
				total := shape.mid.est + shape.dims[0].r.est + shape.dims[1].r.est
				if total <= 0 {
					t.Fatal("missing planner estimate", outer.est, total)
				}
				admit := outer.est >= 32768 && outer.est >= 8*total
				child := outer.in[0]
				if child.op != "join" {
					child = outer.in[1]
				}
				t.Logf("layout%s cohort%s budget%d trueRows%d estRows%.2f estScans%.2f estFirst%.2f center%.2f side0%.2f side1%.2f admit%v", l.name, q.name, budget, q.count, outer.est, total, child.est, shape.mid.est, shape.dims[0].r.est, shape.dims[1].r.est, admit)
				ask.held.release()
			}
		}
	}
}

type factorLeaf5487 struct {
	r   *sqlRel
	key int
}
type factorShape5487 struct {
	mid  *sqlRel
	keys [2]int
	dims [2]factorLeaf5487
	sum  int
	out  []int
}

func shape5487(q *sqlQuestion) (z factorShape5487, ok bool) {
	if len(q.before) != 0 {
		return z, false
	}
	r := q.plan
	// Outer projection consists only of references to the two aggregate outputs.
	if r.op != "project" || len(r.in) != 1 || len(r.exprs) != 2 {
		return z, false
	}
	for _, e := range r.exprs {
		if e.op != "col" {
			return z, false
		}
		z.out = append(z.out, e.col)
	}
	g := r.in[0]
	if g.op != "group" || len(g.exprs) != 0 || len(g.aggs) != 2 || len(g.in) != 1 || len(g.out) != 2 {
		return z, false
	}
	if g.aggs[0].op != "count" || g.aggs[0].arg != nil || g.aggs[0].distinct || g.aggs[1].op != "sum" || g.aggs[1].distinct || g.aggs[1].arg == nil || g.aggs[1].arg.op != "col" || g.aggs[1].arg.typ.Kind != TypedInt64 {
		return z, false
	}
	if !slices.Equal(z.out, g.out) {
		return z, false
	}
	z.sum = g.aggs[1].arg.col
	var scans []*sqlRel
	var eqs [][2]*sqlExpr
	var visit func(*sqlRel) bool
	visit = func(r *sqlRel) bool {
		if r.op == "scan" {
			if r.ask || r.src == nil {
				return false
			}
			t, yes := r.src.handle.(*Relation)
			if !yes || t.rd == nil || t.typed == nil {
				return false
			}
			for _, c := range r.conj {
				if c.risky {
					return false
				}
			}
			scans = append(scans, r)
			return true
		}
		if r.op != "join" || r.kind != "inner" || len(r.in) != 2 || len(r.eq) != 1 || len(r.conj) != 0 {
			return false
		}
		eqs = append(eqs, r.eq[0])
		return visit(r.in[0]) && visit(r.in[1])
	}
	if !visit(g.in[0]) || len(eqs) != 2 || len(scans) != 3 {
		return z, false
	}
	var used int
	for _, l := range scans {
		if slices.Contains(l.out, z.sum) {
			if z.mid != nil {
				return z, false
			}
			z.mid = l
		}
	}
	if z.mid == nil {
		return z, false
	}
	for _, e := range eqs {
		a, b := e[0], e[1]
		if a.op != "col" || b.op != "col" || a.typ != b.typ || a.typ.Kind != TypedText && a.typ.Kind != TypedInt64 {
			return z, false
		}
		if !slices.Contains(z.mid.out, a.col) {
			a, b = b, a
		}
		if !slices.Contains(z.mid.out, a.col) || slices.Contains(z.mid.out, b.col) {
			return z, false
		}
		var side *sqlRel
		for _, l := range scans {
			if l != z.mid && slices.Contains(l.out, b.col) {
				side = l
			}
		}
		if side == nil || used > 0 && side == z.dims[0].r {
			return z, false
		}
		z.keys[used] = a.col
		z.dims[used] = factorLeaf5487{side, b.col}
		used++
	}
	return z, used == 2
}
