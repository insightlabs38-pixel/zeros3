package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type event5476 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativeCommonPlanFactorized5487(t *testing.T) {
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
	}{{"crossover", 999, 950}, {"near", 990, 950}, {"selective-c", 900, 100}, {"broad-c", 750, 250}} {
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
	type charge struct {
		rows, bytes, ns int64
		calls           int
	}

	run := func(r SQLRequest, emit func([]byte) error) (charge, error) {
		start := time.Now()
		end, e := s.SQL(ctx, &r, func(*SQLHead) error { return nil }, emit)
		c := charge{ns: time.Since(start).Nanoseconds(), calls: 1}
		if e != nil {
			return c, e
		}
		var st sqlStats
		if e = json.Unmarshal(end.Stats, &st); e != nil {
			return c, e
		}
		for _, x := range st.Scans {
			if x.RelStats != nil {
				c.rows += x.Rows
				c.bytes += x.BytesRead
			}
		}
		return c, nil
	}

	declined := errors.New("retained degree budget")
	// An explicit empty-control based on the same real domain.
	qs = append(qs, qspec{name: "empty", low: math.MaxInt64, high: math.MinInt64})
	for repeat := 0; repeat < 4; repeat++ {
		for _, l := range layouts {
			for qidx := range qs {
				q := qs[qidx]
				if repeat%2 != 0 {
					q = qs[len(qs)-1-qidx]
				}
				for _, budget := range []int64{1 << 20, 4 << 20} {
					req := SQLRequest{Version: sqlVersion, Memory: budget, Spill: 16 << 20, SQL: "select count(*),sum(p.v) from p join h on p.project=h.project join c on p.v=c.v where h.v >= $1 and c.t <= $2", Params: []json.RawMessage{json.RawMessage(fmt.Sprint(q.low)), json.RawMessage(fmt.Sprint(q.high))}, From: map[string]SQLFrom{"p": source(p), "h": source(l.h), "c": source(l.c)}}
					var stock []byte
					ordinary, e := run(req, func(b []byte) error { stock = bytes.Clone(b); return nil })
					if e != nil {
						t.Fatal("stock", l.name, q.name, e)
					}
					expected := []byte(fmt.Sprintf("[%d,%q]", q.count, fmt.Sprint(q.sum)))
					if q.count == 0 {
						expected = []byte("[0,null]")
					}
					if !bytes.Equal(stock, expected) {
						t.Fatal("stock oracle", string(stock), string(expected))
					}
					startFactor := time.Now()
					question, e := s.sqlAsk(ctx, &req)
					if e != nil {
						t.Fatal(e)
					}
					shape, ok := shape5487(question)
					if !ok {
						question.held.release()
						t.Logf("repeat%d layout%s cohort%s memory%d plan shape declined", repeat, l.name, q.name, budget)
						continue
					}
					memory, e := bagMemory(ctx, budget, filepath.Join(s.root, "tmp"), 16<<20)
					if e != nil {
						t.Fatal(e)
					}
					x := &sqlExec{s: s, ctx: ctx, b: question.b, m: memory, workers: min(4, runtime.GOMAXPROCS(0)), bytes: min(max(budget/64, 64<<10), 4<<20)}
					var held int64
					sets := [2]map[factorKey5487]uint64{make(map[factorKey5487]uint64), make(map[factorKey5487]uint64)}
					var count uint64
					var sum, term, weight big.Int
					e = func() error {
						for i, d := range shape.dims {
							typ := question.b.cols[d.key].typ
							if e := readShape5487(x, d.r, []int{d.key}, func(v []TypedValue) error {
								if v[0].State != TypedPresent {
									return nil
								}
								key := key5487(v[0], typ)
								if _, ok := sets[i][key]; !ok {
									cost := int64(128 + len(key.text)*2)
									if held > budget/4-cost || !memory.take(cost) {
										return declined
									}
									held += cost
								}
								sets[i][key]++
								return nil
							}); e != nil {
								return e
							}
							if len(sets[i]) == 0 {
								return nil
							}
						}
						// Key may also be the aggregate column; duplicate projection positions are allowed.
						if e := readShape5487(x, shape.mid, []int{shape.keys[0], shape.keys[1], shape.sum}, func(v []TypedValue) error {
							if v[0].State != TypedPresent || v[1].State != TypedPresent {
								return nil
							}
							a := sets[0][key5487(v[0], question.b.cols[shape.keys[0]].typ)]
							b := sets[1][key5487(v[1], question.b.cols[shape.keys[1]].typ)]
							hi, w := bits.Mul64(a, b)
							if hi != 0 || w > math.MaxInt64-count {
								return fmt.Errorf("count overflow")
							}
							if w == 0 {
								return nil
							}
							count += w
							if v[2].State != TypedPresent {
								return fmt.Errorf("unexpected nullable fixture")
							}
							term.SetInt64(v[2].Int())
							weight.SetUint64(w)
							sum.Add(&sum, term.Mul(&term, &weight))
							return nil
						}); e != nil {
							return e
						}
						return nil
					}()
					for _, f := range x.leaves {
						f()
					}
					var fc charge
					fc.ns = time.Since(startFactor).Nanoseconds()
					fc.calls = 1
					for _, y := range x.scans {
						if y.plan != nil {
							y.plan.mu.Lock()
							z := y.plan.stats
							y.plan.mu.Unlock()
							fc.rows += z.Rows
							fc.bytes += z.BytesRead
						} else if y.op != nil {
							fc.rows += y.op.Read
						}
					}
					memory.charge(-held)
					peak := memory.peak
					memory.close()
					question.held.release()
					if errors.Is(e, declined) || errors.Is(e, errBagMemory) {
						t.Logf("repeat%d layout%s cohort%s memory%d common plan budget declined held%d peak%d", repeat, l.name, q.name, budget, held, peak)
						continue
					}
					if e != nil {
						t.Fatal(e)
					}
					got := []byte(fmt.Sprintf("[%d,%q]", count, sum.String()))
					if count == 0 {
						got = []byte("[0,null]")
					}
					if !bytes.Equal(got, stock) {
						t.Fatal("common plan factor exact", string(got), string(stock))
					}

					var warm []byte
					wc, e := run(req, func(b []byte) error { warm = bytes.Clone(b); return nil })
					if e != nil || !bytes.Equal(warm, stock) {
						t.Fatal("warm", e)
					}
					t.Logf("repeat%d layout%s cohort%s memory%d keys%d/%d charge%d peak%d matches%d stock%+v warm%+v common%+v", repeat, l.name, q.name, budget, len(sets[0]), len(sets[1]), held, peak, count, ordinary, wc, fc)
				}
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

type factorKey5487 struct {
	n    int64
	text string
}

func key5487(v TypedValue, t TypedType) factorKey5487 {
	if t.Kind == TypedInt64 {
		return factorKey5487{n: v.Int()}
	}
	return factorKey5487{text: string(v.B)}
}
func readShape5487(x *sqlExec, r *sqlRel, ids []int, fn func([]TypedValue) error) error {
	f, e := x.flow(r)
	if e != nil {
		return e
	}
	for _, id := range ids {
		if _, ok := f.at[id]; !ok {
			return fmt.Errorf("missing exact wanted projection")
		}
	}
	f = x.pick(f, ids)
	op := x.toRel(f)
	defer op.Close()
	types := op.Fields()
	vals := make([]TypedValue, len(ids))
	for {
		b, e := op.Next(x.ctx)
		if e != nil {
			return e
		}
		if b == nil {
			return x.ctx.Err()
		}
		for _, p := range b.Places() {
			for i := range vals {
				vals[i] = b.Cols[i].Value(types[i].Type, p)
			}
			if e = fn(vals); e != nil {
				return e
			}
		}
	}
}
