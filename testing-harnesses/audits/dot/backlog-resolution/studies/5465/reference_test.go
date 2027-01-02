package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type event5465 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestNativeOpposedRegret5465(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5465"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var ev []event5465
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5465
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
	makeRoot := func(name string, rows []event5465) *RecordsRoot {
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
			slices.SortStableFunc(h, func(a, b event5465) int {
				if a.V < b.V {
					return -1
				}
				if a.V > b.V {
					return 1
				}
				return 0
			})
			slices.SortStableFunc(c, func(a, b event5465) int {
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
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	at := func(r *RecordsRoot) RecordsAt {
		return RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}

	complete := 0
	for _, l := range layouts {
		for _, q := range qs {
			// Exact independent table and pair counts for the oracle-only scenario.
			var hCount, cCount int64
			for _, x := range hRows {
				if x.V >= q.low {
					hCount++
				}
			}
			for _, x := range cRows {
				if x.T <= q.high {
					cCount++
				}
			}
			for _, budget := range []int64{1 << 20, 4 << 20} {
				for _, sample := range []int{-1, 8} {
					for _, name := range []string{factsFile, factsOldFile} {
						if e = os.Remove(filepath.Join(db, rgPlanCacheDir, name)); e != nil && !os.IsNotExist(e) {
							t.Fatal(e)
						}
					}
					store, e := OpenStore(db)
					if e != nil {
						t.Fatal(e)
					}
					req := &PlanRequest{Version: qpVersion, Tables: []PlanTable{{As: "p", From: at(p)}, {As: "h", From: at(l.h), Where: &QueryExpr{Field: "v", Op: "ge", Value: json.RawMessage(fmt.Sprint(q.low))}}, {As: "c", From: at(l.c), Where: &QueryExpr{Field: "t", Op: "le", Value: json.RawMessage(fmt.Sprint(q.high))}}}, Join: []PlanEqual{{Left: "p.project", Right: "h.project"}, {Left: "p.v", Right: "c.v"}}, Aggregate: []QueryAggregate{{Op: "count"}, {Op: "sum", Field: "p.v"}}, MaxMemory: budget, Sample: sample, Prices: "fixed"}
					pl, e := store.qpOpen(req)
					if e != nil {
						t.Fatal(e)
					}
					if e = pl.plan(); e != nil {
						t.Fatal(e)
					}
					masks := map[string]uint32{}
					for i, x := range pl.tabs {
						masks[x.as] = 1 << i
					}
					ph, pc := masks["p"]|masks["h"], masks["p"]|masks["c"]
					full := ph | pc
					old := maps.Clone(pl.sizes)
					// Ensure all supported masks have their actual native estimated ranges;
					// no fabricated non-connected subplans.
					for _, m := range []uint32{masks["p"], masks["h"], masks["c"], ph, pc, full} {
						old[m] = pl.size(m)
					}
					pairH, pairC := old[ph], old[pc]
					shape := func(n *qpNode) string {
						var visit func(*qpNode) string
						visit = func(n *qpNode) string {
							if n == nil {
								return ""
							}
							if n.op == "scan" {
								return pl.tabs[n.t].as
							}
							return n.op + "(" + visit(n.a) + "," + visit(n.b) + ")"
						}
						return visit(n)
					}
					first := func(n *qpNode) uint32 {
						if n.a != nil && bits.OnesCount32(n.a.mask) == 2 {
							return n.a.mask
						}
						if n.b != nil && bits.OnesCount32(n.b.mask) == 2 {
							return n.b.mask
						}
						return 0
					}
					actual := func(n *qpNode) int64 {
						switch first(n) {
						case ph:
							return q.hp
						case pc:
							return q.cp
						default:
							return -1
						}
					}
					stock := pl.root
					// Exact pair/cardinality oracle. Does not propose paying for such
					// observations; isolates whether native cost/search can use them.
					pl.sizes = maps.Clone(old)
					for m, n := range map[uint32]int64{masks["p"]: int64(len(pRows)), masks["h"]: hCount, masks["c"]: cCount, ph: q.hp, pc: q.cp, full: q.count} {
						pl.sizes[m] = qpExactly(float64(n))
					}
					oracle, e := pl.search(1)
					if e != nil {
						t.Fatal(e)
					}
					// Independent two-pair row scenarios; path and other cost components
					// stay at native likely values. This is a diagnostic cost panel.
					candidates := []*qpNode{stock, oracle}
					scenarios := make([]map[uint32]PlanRange, 0, 9)
					for i := 0; i < 3; i++ {
						for j := 0; j < 3; j++ {
							v := maps.Clone(old)
							v[ph] = qpExactly(pairH[i])
							v[pc] = qpExactly(pairC[j])
							pl.sizes = maps.Clone(v)
							n, e := pl.search(1)
							if e != nil {
								t.Fatal(e)
							}
							if !slices.ContainsFunc(candidates, func(x *qpNode) bool { return shape(x) == shape(n) }) {
								candidates = append(candidates, n)
							}
							scenarios = append(scenarios, v)
						}
					}
					// Candidate oracle included only for regret comparison; robust choice
					// must not require access to the actual counts.
					knownOracleOnly := true
					for _, v := range scenarios {
						pl.sizes = maps.Clone(v)
						n, e := pl.search(1)
						if e != nil {
							t.Fatal(e)
						}
						if shape(n) == shape(oracle) {
							knownOracleOnly = false
							break
						}
					}
					if knownOracleOnly && shape(oracle) != shape(stock) {
						candidates = slices.Delete(candidates, 1, 2)
					}
					worsts := make([]float64, len(candidates))
					for i := range worsts {
						worsts[i] = 1
					}
					for _, v := range scenarios {
						pl.sizes = maps.Clone(v)
						best := math.Inf(1)
						cost := make([]float64, len(candidates))
						for i, n := range candidates {
							cost[i] = pl.costOf(n, 1)
							best = min(best, cost[i])
						}
						for i, c := range cost {
							worsts[i] = max(worsts[i], c/max(1, best))
						}
					}
					choose := 0
					for i, v := range worsts {
						if v < worsts[choose] {
							choose = i
						}
					}
					robust := candidates[choose]
					if actual(stock) < 0 || actual(oracle) < 0 || actual(robust) < 0 {
						t.Fatal("non-connected first join", shape(stock), shape(oracle), shape(robust))
					}
					complete++
					t.Logf("layout%s cohort%s budget%d sample%d rangeH%v rangeC%v actualH%d actualC%d stock%d oracle%d robust%d stockWorst%.5f robustWorst%.5f candidates%d shape%s|%s|%s", l.name, q.name, budget, sample, pairH, pairC, q.hp, q.cp, actual(stock), actual(oracle), actual(robust), worsts[0], worsts[choose], len(candidates), shape(stock), shape(oracle), shape(robust))
					pl.sizes = old
					pl.close()
					if e = store.Close(); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
	if complete != 32 {
		t.Fatal("panel completeness", complete)
	}
}
