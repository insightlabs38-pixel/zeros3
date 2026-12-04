package main

// F18 research gates on the optimizer's trial encodes (research only; default off).
//
//	ZEROS3_F18_GATE=est<K>  memOpts keeps only the K single-base candidates whose locality-0 program estimate
//	                        (dwDcoreEstimateProgram, no payload compression) is smallest; multi-base sets unchanged
//	ZEROS3_F18_GATE=loc     per candidate base, only the locality whose program estimate is smallest is encoded
//
// Both may be combined ("est1,loc"). Everything else (discovery, shortlist verification, pricing of encoded options,
// search, apply) is the engine's own.

import (
	"cmp"
	"os"
	"slices"
	"strconv"
	"strings"
)

type f18GateCfg struct {
	estK int
	loc  bool
}

var f18Gate = func() f18GateCfg {
	var c f18GateCfg
	for _, f := range strings.Split(os.Getenv("ZEROS3_F18_GATE"), ",") {
		switch {
		case f == "loc":
			c.loc = true
		case strings.HasPrefix(f, "est"):
			if n, err := strconv.Atoi(f[3:]); err == nil && n > 0 {
				c.estK = n
			}
		}
	}
	return c
}()

// f18GateSingles keeps the K candidates with the smallest locality-0 program estimate (ties: discovery order).
// A program matched during shortlist verification is reused, as memOpts itself does.
func (g *rgGraph) f18GateSingles(m *authMigrator, v int32, cands []int32, target func() ([]byte, bool)) []int32 {
	k := f18Gate.estK
	if k == 0 || len(cands) <= k {
		return cands
	}
	type ce struct {
		u   int32
		est int64
	}
	var es []ce
	prm := dwDcoreDefaultParams()
	for _, u := range cands {
		un := g.nodes[u]
		if un.size > xdMaxObject {
			continue
		}
		ops, ok := g.vops[v][u]
		if !ok {
			t, ok := target()
			if !ok {
				return cands
			}
			b, err := m.source(un.obj.man)
			if err != nil {
				continue
			}
			x, err := m.idx.get(un.sha, b, prm)
			if err != nil {
				continue
			}
			ops = x.Match(t)
			if g.vops[v] == nil {
				g.vops[v] = map[int32][]dwDcoreOp{}
			}
			g.vops[v][u] = ops
		}
		es = append(es, ce{u, dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Est})
	}
	slices.SortStableFunc(es, func(a, b ce) int { return cmp.Compare(a.est, b.est) })
	var out []int32
	for _, e := range es[:min(k, len(es))] {
		out = append(out, e.u)
	}
	g.f18Gated += len(cands) - len(out)
	return out
}
