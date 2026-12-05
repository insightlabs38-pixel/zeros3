package main

import (
	"fmt"
	"math"
	"slices"
)

type lr39Choice struct {
	v, old, alt int32
}
type lr39Extract struct {
	p                                                                                                   lr39Problem
	choices                                                                                             []lr39Choice
	allowed, stable, multichoice, optVisits, touchVisits, oldShared, anchored, pinTerms, ancestryVisits int
}

func lr39Meta(e *rgEval, v int32, o *rgOpt) int64 {
	nd := e.g.nodes[v]
	if e.req[v] > 0 && (o.kind != rgCDC || e.req[v] > 1 || !e.live[v] || nd.extDep > 0) {
		return o.meta
	}
	return 0
}

// Fixed one-alternate deck, ordered by the proposal score before solving.
// The rank counts alternate choices, never concurrent use of two options.
func lr39ExtractDeck(e *rgEval, part []int32, deck string) (out lr39Extract) {
	g := e.g
	part = slices.Clone(part)
	slices.Sort(part)
	type component struct {
		term     lr39Term
		oldCount int32
	}
	bins := map[int32]*component{}
	anchorSide := byte(2)
	if deck == "anchor-a" || deck == "frozen-a" {
		anchorSide = 0
	}
	if deck == "anchor-b" || deck == "frozen-b" {
		anchorSide = 1
	}
	immutable := func(v int32) bool {
		n := g.nodes[v]
		return n.fixed || n.sha[0]&1 != anchorSide
	}
	anchor := func(v int32) bool {
		n := g.nodes[v]
		return immutable(v) && (e.live[v] || n.extDep > 0) && e.req[v] > 0
	}
	strict := deck == "frozen-a" || deck == "frozen-b"
	state := map[int32]uint8{}
	var stableSubtree func(int32, int) bool
	stableSubtree = func(v int32, limit int) bool {
		out.ancestryVisits++
		if limit == 0 || !immutable(v) {
			return false
		}
		if state[v] != 0 {
			return state[v] == 2
		}
		state[v] = 1 // active recursion or invalid; never traverse a cycle
		for _, b := range e.opt(v).bases {
			if !stableSubtree(b, limit-1) {
				return false
			}
		}
		state[v] = 2
		return true
	}
	// Same bases retain requirements exactly. In the wider lane, a
	// changed base must be frozen and independently permanently required.
	// Negative bucket IDs below account only the fixed CDC anchor's
	// metadata pin; anchor component occupancy never changes.
	stableBases := func(old, next []int32) bool {
		if slices.Equal(old, next) {
			return true
		}
		if anchorSide == 2 {
			return false
		}
		for _, a := range []struct{ all, other []int32 }{{old, next}, {next, old}} {
			for i, b := range a.all {
				if slices.Index(a.all, b) != i {
					return false
				}
				if !slices.Contains(a.other, b) && !anchor(b) {
					return false
				}
			}
		}
		return true
	}
	for _, v := range part {
		if e.req[v] <= 0 || (e.g.nodes[v].fixed) || !(e.live[v] || g.nodes[v].extDep > 0) {
			continue
		}
		if anchorSide != 2 && g.nodes[v].sha[0]&1 != anchorSide {
			continue
		}
		base := e.opt(v)
		best := int32(-1)
		bestCost := int64(math.MaxInt64)
		stable := 0
		for a, o := range g.nodes[v].opts {
			out.optVisits++
			if int32(a) == e.sel[v] || !e.allowed(v, int32(a)) {
				continue
			}
			out.allowed++
			if !stableBases(base.bases, o.bases) {
				continue
			}
			if strict && !slices.Equal(base.bases, o.bases) {
				ok := true
				for _, b := range o.bases {
					if !slices.Contains(base.bases, b) && !stableSubtree(b, authHardDepth+2) {
						ok = false
						break
					}
				}
				if !ok {
					continue
				}
			}
			stable++
			if deck == "joint-alts" && o.kind == rgCDC {
				continue
			}
			// Proposal scoring counts standalone component bytes; exact joint
			// objective below is built from evaluator occupancy, not this score.
			cost := lr39Meta(e, v, o)
			for _, c := range o.comps {
				cost += g.cphys[c]
				out.touchVisits++
			}
			if best < 0 || cost < bestCost {
				best, bestCost = int32(a), cost
			}
		}
		out.stable += stable
		if stable > 1 {
			out.multichoice++
		}
		if best < 0 {
			continue
		}
		alt := g.nodes[v].opts[best]
		i := len(out.choices)
		out.choices = append(out.choices, lr39Choice{v, e.sel[v], best})
		out.p.switchCost = append(out.p.switchCost, lr39Meta(e, v, alt)-lr39Meta(e, v, base))
		local := map[int32]uint8{}
		for _, c := range base.comps {
			local[c] |= 1
			out.touchVisits++
		}
		for _, c := range alt.comps {
			local[c] |= 2
			out.touchVisits++
		}
		if !slices.Equal(base.bases, alt.bases) {
			out.anchored++
			for _, a := range []struct {
				all, other []int32
				role       uint8
			}{{base.bases, alt.bases, 1}, {alt.bases, base.bases, 2}} {
				for _, b := range a.all {
					out.touchVisits++
					if slices.Contains(a.other, b) || e.opt(b).kind != rgCDC || !e.live[b] || g.nodes[b].extDep > 0 {
						continue
					}
					local[-1-b] = a.role
				}
			}
		}
		for c, m := range local {
			p := bins[c]
			if p == nil {
				var cost int64
				if c >= 0 {
					cost = g.cphys[c]
				} else {
					cost = e.opt(-1 - c).meta
				}
				p = &component{term: lr39Term{bytes: cost}}
				bins[c] = p
			}
			if m&1 != 0 {
				p.oldCount++
			}
			if m == 3 {
				p.term.fixed = true
			} else {
				p.term.ls = append(p.term.ls, lr39Lit{i, m == 1})
			}
		}
	}
	keys := make([]int32, 0, len(bins))
	for c := range bins {
		keys = append(keys, c)
	}
	slices.Sort(keys)
	for _, c := range keys {
		p := bins[c]
		var refs int32
		if c >= 0 {
			refs = e.ref[c]
		} else {
			refs = e.req[-1-c] - 1
		}
		if refs > p.oldCount {
			p.term.fixed = true
		}
		if p.term.fixed {
			continue
		}
		if c < 0 {
			out.pinTerms++
		}
		if c >= 0 && p.oldCount > 1 {
			out.oldShared++
		}
		out.p.terms = append(out.p.terms, p.term)
	}
	return
}

// Guard every entrypoint. Absolute native integer bytes must remain exactly
// representable for the actual float-backed objective check.
func lr39EligiblePolicy(e *rgEval) bool {
	p := e.g.pol
	return !p.JointPlacement && p.MigrationWeight == 0 && p.ReadWeight == 0 && p.WholeWeight == 0 &&
		e.surv == nil && e.bytes >= 0 && e.bytes < 1<<52
}
func lr39Apply(e *rgEval, x lr39Extract, a lr39Answer, cap int64) (int64, string) {
	if !lr39EligiblePolicy(e) {
		return 0, "policy"
	}
	if a.delta >= -1 {
		return 0, "nonpositive"
	}
	var count int64
	for _, b := range a.switches {
		if b {
			count++
		}
	}
	if count*2 > cap {
		return 0, "transition-cap"
	}
	old := e.bytes
	evals := e.evals
	for i, b := range a.switches {
		if b {
			c := x.choices[i]
			e.set(c.v, c.alt)
		}
	}
	priced := old+a.delta == e.bytes && e.objective() == float64(e.bytes) && e.bytes < 1<<52
	ok := priced
	for i, b := range a.switches {
		if b && !e.feasible(x.choices[i].v) {
			ok = false
			break
		}
	}
	if ok {
		return e.evals - evals, "keep"
	}
	for i := len(a.switches) - 1; i >= 0; i-- {
		if a.switches[i] {
			c := x.choices[i]
			e.set(c.v, c.old)
		}
	}
	if e.bytes != old {
		panic(fmt.Sprintf("rollback bytes changed: old=%d now=%d", old, e.bytes))
	}
	if !priced {
		return e.evals - evals, "rollback-price"
	}
	return e.evals - evals, "rollback-feasibility"
}
