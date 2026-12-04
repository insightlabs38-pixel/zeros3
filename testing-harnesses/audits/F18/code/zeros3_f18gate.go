package main

// F18 research gates on the optimizer's trial encodes (research only; default off).
//
//	ZEROS3_F18_GATE=est<K>  memOpts keeps only the K single-base candidates whose locality-0 program estimate
//	                        (dwDcoreEstimateProgram, no payload compression) is smallest; multi-base sets unchanged
//	ZEROS3_F18_GATE=loc     per candidate base, only the locality whose program estimate is smallest is encoded
//
// Both may be combined ("est1,loc"). Everything else (discovery, shortlist verification, pricing of encoded options,
// search, apply) is the engine's own.
//
//	ZEROS3_F18_ADDNEXT=N    after the engine's region discovery, also offer the N nearest newer versions of the
//	                        target's key as single-base candidates (union of region and newest-anchored same-key)

import (
	"cmp"
	"fmt"
	"math"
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

var f18AddNext = func() int { n, _ := strconv.Atoi(os.Getenv("ZEROS3_F18_ADDNEXT")); return max(n, 0) }()

// f18AddSameKeyNewer appends up to ZEROS3_F18_ADDNEXT nearest newer same-key versions to a discovered set.
func (g *rgGraph) f18AddSameKeyNewer(v int32, cs rgCandSet) rgCandSet {
	if f18AddNext == 0 || g.nodes[v].obj == nil {
		return cs
	}
	_, newer := f18SameKey(g, v)
	for _, u := range newer[:min(f18AddNext, len(newer))] {
		if !slices.Contains(cs.singles, u) {
			cs.singles = append(cs.singles, u)
			g.f18Added++
		}
	}
	return cs
}

// ZEROS3_F18_ADDROOT=1 offers every version of a key with history the key's newest version as one more candidate
// (research, default off). Under -order newest that version is a forced CDC root, so it is the one base that never
// costs a level of depth; discovery ranks bases by pairwise cost alone and can leave it out for a version whose nearest
// neighbours are best encoded against that version itself (a hub).
var f18AddRoot = os.Getenv("ZEROS3_F18_ADDROOT") != ""

func (g *rgGraph) f18AddKeyRoot(v int32, cs rgCandSet) rgCandSet {
	if !f18AddRoot || g.nodes[v].obj == nil {
		return cs
	}
	_, newer := f18SameKey(g, v)
	for _, u := range newer {
		if g.nodes[u].newest && !slices.Contains(cs.singles, u) {
			cs.singles = append(cs.singles, u)
			g.f18Added++
		}
	}
	return cs
}

// ZEROS3_F18_LEVELSTART=1 adds one more start to searchGroups for partitions of 2..8 nodes (research, default off):
// every assignment of depth levels 0..MaxDepth to the partition's nodes gives each node its cheapest allowed option
// whose bases all sit on lower levels of the same partition (level 0: an option without bases), priced statically
// (record allocation plus own component bytes); each distinct selection is evaluated with the engine's objective
// and feasibility, local search runs from the best, and the result replaces the selection only when it is better
// (by more than 1) and feasible, as the other starts in searchGroups.
var f18LevelStartOn = os.Getenv("ZEROS3_F18_LEVELSTART") != ""

type f18LevelStats struct {
	Parts, Evals, Improved int
	Gain                   float64
}

var f18Level f18LevelStats

func (g *rgGraph) f18LevelStart(e *rgEval, part []int32) {
	n := len(part)
	if n < 2 || n > 8 {
		return
	}
	L := g.pol.MaxDepth + 1
	if L < 2 {
		return
	}
	idx := make(map[int32]int, n)
	for k, v := range part {
		idx[v] = k
	}
	// static price and in-partition base positions of each allowed option
	type cand struct {
		o     int32
		price float64
		bases []int
	}
	cands := make([][]cand, n)
	for k, v := range part {
		for o, opt := range g.nodes[v].opts {
			if !e.allowed(v, int32(o)) {
				continue
			}
			c := cand{o: int32(o), price: float64(opt.meta)}
			for _, ci := range opt.comps {
				c.price += float64(g.clen[ci])
			}
			ok := true
			for _, b := range opt.bases {
				p, in := idx[b]
				if !in {
					ok = false
					break
				}
				c.bases = append(c.bases, p)
			}
			if ok {
				cands[k] = append(cands[k], c)
			}
		}
		if len(cands[k]) == 0 {
			return
		}
	}
	f18Level.Parts++
	j0, sel0 := e.objective(), snapshotSel(e, part)
	bestJ, best := math.Inf(1), []int32(nil)
	seen := map[string]bool{}
	lv, choice := make([]int, n), make([]int32, n)
	total := 1
	for range n {
		total *= L
	}
	const maxEvals = 4096
	for code := 0; code < total && f18Level.Evals < 1<<30; code++ {
		c := code
		for k := range n {
			lv[k] = c % L
			c /= L
		}
		feasible := true
		for k := range n {
			bi, bp := -1, math.Inf(1)
			for i, cd := range cands[k] {
				if (lv[k] == 0) != (len(cd.bases) == 0) {
					continue
				}
				fits := true
				for _, b := range cd.bases {
					if lv[b] >= lv[k] {
						fits = false
						break
					}
				}
				if fits && cd.price < bp {
					bi, bp = i, cd.price
				}
			}
			if bi < 0 {
				feasible = false
				break
			}
			choice[k] = cands[k][bi].o
		}
		if !feasible {
			continue
		}
		key := fmt.Sprint(choice)
		if seen[key] {
			continue
		}
		seen[key] = true
		if len(seen) > maxEvals {
			break
		}
		f18Level.Evals++
		for k, v := range part {
			e.set(v, choice[k])
		}
		if e.feasibleAll(part) {
			if j := e.objective(); j < bestJ {
				bestJ, best = j, slices.Clone(choice)
			}
		}
	}
	if best == nil {
		restoreSel(e, part, sel0)
		return
	}
	for k, v := range part {
		e.set(v, best[k])
	}
	e.localSearch(part, g.pol.MaxEvals/8)
	if j := e.objective(); j < j0-1 && e.feasibleAll(part) {
		f18Level.Improved++
		f18Level.Gain += j0 - j
		return
	}
	restoreSel(e, part, sel0)
}
