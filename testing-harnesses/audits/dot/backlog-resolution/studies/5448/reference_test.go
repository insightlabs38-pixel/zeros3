package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type event5448 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestActualNativeRegretCrossover5448(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5448"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var ev []event5448
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5448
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
	makeRoot := func(name string, rows []event5448) *RecordsRoot {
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
			slices.SortStableFunc(h, func(a, b event5448) int {
				if a.V < b.V {
					return -1
				}
				if a.V > b.V {
					return 1
				}
				return 0
			})
			slices.SortStableFunc(c, func(a, b event5448) int {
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
	ctx := context.Background()
	at := func(r *RecordsRoot) RecordsAt {
		return RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	variants := []struct {
		name  string
		force *PlanForce
	}{{"auto", nil}, {"hash-h", &PlanForce{Join: "hash", Order: []string{"p", "h", "c"}}}, {"hash-c", &PlanForce{Join: "hash", Order: []string{"p", "c", "h"}}}}
	complete, refused := 0, 0
	for _, l := range layouts {
		for _, q := range qs {
			for _, budget := range []int64{1 << 20, 4 << 20} {
				for _, sample := range []int{-1, 8} {
					for _, v := range variants {
						// Clear only the test-owned derived facts files between arms, so neither
						// persistent learning nor in-memory counted results favor later alternatives.
						for _, name := range []string{factsFile, factsOldFile} {
							if e = os.Remove(filepath.Join(db, rgPlanCacheDir, name)); e != nil && !os.IsNotExist(e) {
								t.Fatal(e)
							}
						}
						store, e := OpenStore(db)
						if e != nil {
							t.Fatal(e)
						}
						req := &PlanRequest{Version: qpVersion, Tables: []PlanTable{{As: "p", From: at(p)}, {As: "h", From: at(l.h), Where: &QueryExpr{Field: "v", Op: "ge", Value: json.RawMessage(fmt.Sprint(q.low))}}, {As: "c", From: at(l.c), Where: &QueryExpr{Field: "t", Op: "le", Value: json.RawMessage(fmt.Sprint(q.high))}}}, Join: []PlanEqual{{Left: "p.project", Right: "h.project"}, {Left: "p.v", Right: "c.v"}}, Aggregate: []QueryAggregate{{Op: "count"}, {Op: "sum", Field: "p.v"}}, MaxMemory: budget, Sample: sample, Prices: "fixed", Force: v.force}
						res, e := store.RecordsPlan(ctx, req, nil)
						ce := store.Close()
						if ce != nil {
							t.Fatal(ce)
						}
						if e != nil {
							if !errors.Is(e, errPlanMemory) && !errors.Is(e, errQueryBudget) {
								t.Fatal(l.name, q.name, v.name, e)
							}
							refused++
							t.Logf("layout%s cohort%s memory%d sample%d variant%s refused%q", l.name, q.name, budget, sample, v.name, e)
							continue
						}
						sum := fmt.Sprint(q.sum)
						if q.count == 0 {
							sum = "null"
						}
						if res.Rows != q.count || len(res.Aggregates) != 2 || string(res.Aggregates[0]) != fmt.Sprint(q.count) || string(res.Aggregates[1]) != sum {
							t.Fatal("native exact", l.name, q.name, v.name, res.Rows, res.Aggregates, q.count, sum)
						}
						var read, peak, intermediate int64
						var passes int
						var walk func(*PlanNode, bool) string
						walk = func(n *PlanNode, root bool) string {
							if n == nil {
								return ""
							}
							peak = max(peak, n.Memory)
							passes += n.Passes
							if n.Op == "scan" || n.Op == "lookup" {
								read += n.RowsRead
							}
							if !root && n.Op == "hash" {
								intermediate += n.Rows
							}
							return fmt.Sprintf("%s:%s(%s,%s)", n.Op, n.Table, walk(n.Probe, false), walk(n.Build, false))
						}
						shape := walk(res.Plan, true)
						complete++
						t.Logf("layout%s cohort%s memory%d sample%d variant%s worst%.3f estimate%v actual%d intermediate%d read%d bytes%d peakNode%d passes%d planMs%.3f runMs%.3f shape%s", l.name, q.name, budget, sample, v.name, res.Worst, res.Plan.Estimate, res.Rows, intermediate, read, res.Bytes, peak, passes, res.PlanMS, res.RunMS, shape)
					}
				}
			}
		}
	}
	if complete < 32 {
		t.Fatal("insufficient actual plans", complete, refused)
	}
	t.Logf("complete%d refused%d", complete, refused)
}
