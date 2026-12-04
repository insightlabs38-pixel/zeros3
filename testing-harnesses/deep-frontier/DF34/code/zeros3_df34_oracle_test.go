//go:build df34bench

package main

// DF34 exact-small reference (research instrument): per partition of a store's planning graph, the global
// search's selection against exhaustive enumeration of every allowed option combination under the same
// model, feasibility (depth, bases, roots, read gates) and objective. Exact in the planner's modeled objective
// only; partitions whose combination count exceeds DF34_ORACLE_LIMIT are reported as not enumerated.
//
//	DF34_STORE  store directory (opened read-only in effect: plan only)
//	DF34_OUT    JSONL receipt (appended)
//	DF34_LABEL  label; DF34_NOROOT=1 plans without the forced-root candidate

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestDF34Oracle(t *testing.T) {
	dir := os.Getenv("DF34_STORE")
	if dir == "" {
		t.Skip("DF34_STORE unset")
	}
	limit := int64(1 << 22)
	if v, err := strconv.ParseInt(os.Getenv("DF34_ORACLE_LIMIT"), 10, 64); err == nil && v > 0 {
		limit = v
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pol := defaultServeOptimizePolicy()
	pol.Apply = false
	pol.noRootCand = os.Getenv("DF34_NOROOT") != ""
	pol = pol.norm()
	ctx := context.Background()
	g, err := s.rgBuild(ctx, pol)
	if err != nil {
		t.Fatal(err)
	}
	defer g.close()
	if err := g.generate(ctx); err != nil {
		t.Fatal(err)
	}
	g.markSurvivors()
	g.partition()
	cdc := g.currentSel()
	for i, nd := range g.nodes {
		for o, opt := range nd.opts {
			if opt.kind == rgCDC {
				cdc[i] = int32(o)
			}
		}
	}
	ec := newRGEval(g, cdc)
	for i, nd := range g.nodes {
		if nd.live {
			nd.cdcRead = ec.readCost(int32(i))
			nd.cdcWhole = g.wholeCost(ec, int32(i))
		}
	}
	t0 := time.Now()
	e, _ := g.solve("global", pol.ReadWeight)
	searchS := time.Since(t0).Seconds()
	jg := e.objective()
	out, _ := os.OpenFile(os.Getenv("DF34_OUT"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	defer out.Close()
	enc := json.NewEncoder(out)
	var exact, big, movable, worse int
	var regret, oracleS float64
	for pi, part := range g.parts {
		mov := false
		for _, v := range part {
			mov = mov || len(g.nodes[v].opts) > 1
		}
		if !mov {
			continue
		}
		movable++
		saved := snapshotSel(e, part)
		j0 := e.objective()
		t1 := time.Now()
		ok := e.oracle(part, limit)
		dt := time.Since(t1).Seconds()
		oracleS += dt
		if !ok {
			big++
			restoreSel(e, part, saved)
			continue
		}
		exact++
		jo := e.objective()
		gap := j0 - jo
		if gap > 1 {
			worse++
			regret += gap
			keys := map[string]int{}
			for _, v := range part {
				if g.nodes[v].obj != nil {
					keys[g.nodes[v].obj.key]++
				}
			}
			enc.Encode(map[string]any{"kind": "DF34_ORACLE_PART", "label": os.Getenv("DF34_LABEL"), "part": pi, "nodes": len(part),
				"global": j0, "oracle": jo, "gap": gap, "oracle_s": dt, "keys": keys})
		}
		restoreSel(e, part, saved)
	}
	rec := map[string]any{"kind": "DF34_ORACLE", "label": os.Getenv("DF34_LABEL"), "objective": jg, "search_s": searchS,
		"movable": movable, "exact": exact, "too_big": big, "worse": worse, "regret": regret, "oracle_s": oracleS,
		"planned_bytes": e.state("global", false).Bytes}
	enc.Encode(rec)
	t.Logf("%v", rec)
}
