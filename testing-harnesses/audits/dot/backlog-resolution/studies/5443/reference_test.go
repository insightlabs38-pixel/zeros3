package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
)

type event5443 struct {
	Project, Filename, Key, SHA256 string
	T, V                           int64
}

func TestActualNativeRegret5443(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5443"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	var events []event5443
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event5443
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		events = append(events, x)
	}
	if sc.Err() != nil || len(events) != 21559 {
		t.Fatal("source", len(events), sc.Err())
	}
	var vals []int64
	freq := map[string]int{}
	for _, x := range events {
		vals = append(vals, x.V)
		freq[x.Project]++
	}
	slices.Sort(vals)
	vals = slices.Compact(vals)
	var projects []string
	for p := range freq {
		projects = append(projects, p)
	}
	slices.SortFunc(projects, func(a, b string) int {
		if freq[a] > freq[b] {
			return -1
		}
		if freq[a] < freq[b] {
			return 1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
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
	var ps, hs, cs TypedSchema
	for _, v := range []struct {
		dest *TypedSchema
		raw  string
	}{
		{&ps, `{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`},
		{&hs, `{"fields":[{"name":"v","type":"int64"}],"key":["v"]}`},
		{&cs, `{"fields":[{"name":"project","type":"text"}],"key":["project"]}`},
	} {
		if e = json.Unmarshal([]byte(v.raw), v.dest); e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	at := func(r *RecordsRoot) RecordsAt {
		return RecordsAt{ID: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
	}
	learn := func(r *RecordsRoot) {
		t.Helper()
		if _, e := s.RecordsAnalyze(ctx, at(r), nil); e != nil {
			t.Fatal("analyze", e)
		}
	}
	put := func(id string, rows []map[string]any) {
		t.Helper()
		for i := 0; i < len(rows); i += 256 {
			q := &TypedBatch{}
			for _, r := range rows[i:min(i+256, len(rows))] {
				z, e := json.Marshal(map[string]any{"op": "insert", "row": r})
				if e != nil {
					t.Fatal(e)
				}
				q.Raw = append(q.Raw, z)
			}
			if _, e := s.TypedCommit(id, q); e != nil {
				t.Fatal(e)
			}
		}
	}
	p, e := s.TypedCreate(&ps, "native regret source")
	if e != nil {
		t.Fatal(e)
	}
	var prows []map[string]any
	for i, x := range events {
		prows = append(prows, map[string]any{"id": i, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": x.T, "v": x.V})
	}
	put(p.ID, prows)
	pr, e := s.RecordsRootAt(p.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	learn(pr)
	type cohort struct {
		name       string
		h, c       *RecordsRoot
		where      *QueryExpr
		count, sum int64
	}
	var cohorts []cohort
	for _, spec := range []struct {
		name         string
		hv, cp       int
		rare, middle bool
	}{{"small-hot", 64, 8, false, false}, {"scatter-rare", 512, 128, true, false}, {"broad-hot", 2048, 256, false, false}, {"filtered", 256, 32, false, true}} {
		hv, cp := min(spec.hv, len(vals)), min(spec.cp, len(projects))
		hset := map[int64]bool{}
		cset := map[string]bool{}
		var hrows, crows []map[string]any
		for i := 0; i < hv; i++ {
			x := vals[i*(len(vals)-1)/max(1, hv-1)]
			hset[x] = true
			hrows = append(hrows, map[string]any{"v": x})
		}
		for i := 0; i < cp; i++ {
			j := i
			if spec.rare {
				j = len(projects) - 1 - i
			}
			x := projects[j]
			cset[x] = true
			crows = append(crows, map[string]any{"project": x})
		}
		h, e := s.TypedCreate(&hs, spec.name+"-keys")
		if e != nil {
			t.Fatal(e)
		}
		put(h.ID, hrows)
		hr, e := s.RecordsRootAt(h.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		learn(hr)
		c, e := s.TypedCreate(&cs, spec.name+"-projects")
		if e != nil {
			t.Fatal(e)
		}
		put(c.ID, crows)
		cr, e := s.RecordsRootAt(c.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		learn(cr)
		co := cohort{name: spec.name, h: hr, c: cr}
		low, high := vals[len(vals)/4], vals[len(vals)*3/4]
		if spec.middle {
			co.where = &QueryExpr{And: []QueryExpr{{Field: "v", Op: "ge", Value: json.RawMessage(fmt.Sprint(low))}, {Field: "v", Op: "le", Value: json.RawMessage(fmt.Sprint(high))}}}
		}
		for _, x := range events {
			if !hset[x.V] || !cset[x.Project] || spec.middle && (x.V < low || x.V > high) {
				continue
			}
			co.count++
			co.sum += x.V
		}
		t.Logf("cohort%s keys%d projects%d expected%d sum%d", co.name, len(hset), len(cset), co.count, co.sum)
		cohorts = append(cohorts, co)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	type variant struct {
		name  string
		force *PlanForce
	}
	variants := []variant{{"auto", nil}, {"hash-h", &PlanForce{Join: "hash", Order: []string{"p", "h", "c"}}}, {"hash-c", &PlanForce{Join: "hash", Order: []string{"p", "c", "h"}}}, {"lookup-h", &PlanForce{Join: "lookup", Order: []string{"p", "h", "c"}}}, {"lookup-c", &PlanForce{Join: "lookup", Order: []string{"p", "c", "h"}}}}
	var complete, refused int
	autoOK := map[string]int{}
	for _, c := range cohorts {
		for _, budget := range []int64{1 << 20, 2 << 20, 8 << 20} {
			for _, sample := range []int{0, 8} {
				for _, v := range variants {
					store, e := OpenStore(db)
					if e != nil {
						t.Fatal(e)
					}
					q := &PlanRequest{Version: qpVersion, Tables: []PlanTable{{As: "p", From: at(pr), Where: c.where}, {As: "h", From: at(c.h)}, {As: "c", From: at(c.c)}}, Join: []PlanEqual{{Left: "p.v", Right: "h.v"}, {Left: "p.project", Right: "c.project"}}, Aggregate: []QueryAggregate{{Op: "count"}, {Op: "sum", Field: "p.v"}}, MaxMemory: budget, Sample: sample, Prices: "fixed", Force: v.force}
					res, e := store.RecordsPlan(ctx, q, nil)
					closeErr := store.Close()
					if closeErr != nil {
						t.Fatal(closeErr)
					}
					if e != nil {
						if v.name == "auto" && !errors.Is(e, errPlanMemory) && !errors.Is(e, errQueryBudget) {
							t.Fatal("native auto", c.name, budget, sample, e)
						}
						refused++
						t.Logf("cohort%s memory%d sample%d variant%s refused%q", c.name, budget, sample, v.name, e)
						continue
					}
					wantSum := fmt.Sprint(c.sum)
					if c.count == 0 {
						wantSum = "null"
					}
					if res.Rows != c.count || len(res.Aggregates) != 2 || string(res.Aggregates[0]) != fmt.Sprint(c.count) || string(res.Aggregates[1]) != wantSum {
						t.Fatal("native independent oracle", c.name, budget, sample, v.name, res.Rows, res.Aggregates, c.count, wantSum)
					}
					var read, peak int64
					var passes int
					var walk func(*PlanNode) string
					walk = func(n *PlanNode) string {
						if n == nil {
							return ""
						}
						peak = max(peak, n.Memory)
						passes += n.Passes
						if n.Op == "scan" || n.Op == "lookup" {
							read += n.RowsRead
						}
						return fmt.Sprintf("%s:%s(%s,%s)", n.Op, n.Table, walk(n.Probe), walk(n.Build))
					}
					shape := walk(res.Plan)
					complete++
					if v.name == "auto" {
						autoOK[c.name]++
					}
					t.Logf("cohort%s memory%d sample%d variant%s worst%.3f estimate%v rows%d read%d bytes%d peakNode%d passes%d planMs%.3f runMs%.3f shape%s", c.name, budget, sample, v.name, res.Worst, res.Plan.Estimate, res.Rows, read, res.Bytes, peak, passes, res.PlanMS, res.RunMS, shape)
				}
			}
		}
	}
	for _, c := range cohorts {
		if autoOK[c.name] == 0 {
			t.Fatal("no complete auto arm", c.name)
		}
	}
	if complete < 24 {
		t.Fatal("qualification coverage", complete, refused)
	}
	t.Logf("complete%d refused%d", complete, refused)
}
