package main
import("slices")
func (g *rgGraph) stockReleased2388(e *rgEval, part, pinned []int32) *rgEval {
	depths := make([]int, len(pinned))
	for i, v := range pinned {
		depths[i], g.nodes[v].extDep = g.nodes[v].extDep, 0
	}
	defer func() {
		for i, v := range pinned {
			g.nodes[v].extDep = depths[i]
		}
	}()
	ev := newRGEval(g, slices.Clone(e.sel))
	j0, start := ev.objective(), stockSnapshot2388(ev, part)
	g.stockSearchB72388(ev, part, slices.Clone(e.sel))
	g.stockGroups2388(ev, part)
	if !ev.feasibleAll(part) || ev.objective() > j0 {
		stockRestore2388(ev, part, start)
	}
	return ev
}
func (g *rgGraph) stockSolve2388(alg string, readWeight float64) (*rgEval, int) {
	saved := g.pol.ReadWeight
	g.pol.ReadWeight = readWeight
	defer func() { g.pol.ReadWeight = saved }()
	e := newRGEval(g, g.currentSel())
	oracled := 0
	for _, part := range g.parts {
		movable := false
		for _, v := range part {
			if len(g.nodes[v].opts) > 1 {
				movable = true
			}
		}
		if !movable {
			continue
		}
		// DF24: a partition whose every input equals one an earlier search left unchanged is settled.
		var settled [32]byte
		memo := alg == g.pol.Algorithm && alg == "global"
		var fam [32]byte
		var signed bool
		if memo {
			var old bool
			if fam, signed, old = g.famSettled(part); signed && old {
				g.pc.st.SettledHits++
				continue
			}
			if settled, memo = g.partSig(part); memo && g.pc.get('S', settled) != nil {
				g.pc.st.SettledHits++
				if signed {
					g.famDone = append(g.famDone, fam)
				}
				continue
			}
		}
		// a current graph the policy no longer allows is repaired toward CDC first
		for _, v := range part {
			if !e.feasible(v) {
				for o, opt := range g.nodes[v].opts {
					if opt.kind == rgCDC {
						e.set(v, int32(o))
					}
				}
			}
		}
		j0, bytes0 := e.objective(), e.retainedBytes()
		saved := slices.Clone(e.sel)
		valid := e.feasibleAll(part)
		switch alg {
		case "current":
		case "local":
			e.emulateLocal(part)
		case "single":
			e.single = true
			e.localSearch(part, g.pol.MaxEvals)
			e.single = false
		case "edmonds":
			e.arborescence(part)
		case "oracle":
			if e.oracle(part, 1<<20) {
				oracled++
			} else {
				e.localSearch(part, g.pol.MaxEvals)
			}
		default:
			var generic []int32
			var genericCost float64
			if !g.pol.B7Search && g.legacyRepIn(part) {
				e.noRep = true
				g.stockSearchB72388(e, part, saved)
				g.stockGroups2388(e, part)
				if e.feasibleAll(part) {
					generic, genericCost = stockSnapshot2388(e, part), e.objective()
				}
				e.noRep = false
				stockRestore2388(e, part, saved)
			}
			if g.pol.B7Search || !g.canonIn(part) {
				g.stockSearchB72388(e, part, saved)
				if !g.pol.B7Search {
					g.stockGroups2388(e, part)
				}
				if generic != nil && (genericCost < e.objective() || !e.feasibleAll(part)) {
					stockRestore2388(e, part, generic)
				}
				break
			}
			// B8: the best plan without canonical options is the incumbent the full search must beat;
			// B10: so is the best plan without deep-stream options (more options never plan worse).
			e.noCanon = true
			g.stockSearchB72388(e, part, saved)
			g.stockGroups2388(e, part)
			e.noCanon = false
			ji, selI := e.objective(), stockSnapshot2388(e, part)
			if g.spliceIn(part) {
				stockRestore2388(e, part, saved)
				e.noSplice = true
				g.stockSearchB72388(e, part, saved)
				g.stockGroups2388(e, part)
				e.noSplice = false
				if e.objective() < ji && e.feasibleAll(part) {
					ji, selI = e.objective(), stockSnapshot2388(e, part)
				}
			}
			stockRestore2388(e, part, saved)
			g.stockSearchB72388(e, part, saved)
			g.stockGroups2388(e, part)
			if ji < e.objective() || !e.feasibleAll(part) {
				stockRestore2388(e, part, selI)
			}
			if generic != nil && (genericCost < e.objective() || !e.feasibleAll(part)) {
				stockRestore2388(e, part, generic)
			}
		}
		if alg == "global" && g.pol.JointPlacement && g.pol.CohortExchange {
			e.exchangeCompiledCohorts(part)
		}
		// Preserve a valid current selection when a search loses it. Archive
		// also requires a non-increasing modeled retained closure.
		if valid && alg != "local" && alg != "current" &&
			(e.objective() > j0 || !e.feasibleAll(part) || g.pol.Profile == "archive" && e.retainedBytes() > bytes0) {
			stockRestore2388(e, part, saved)
		}
		// MinGain: a partition is rewritten only for a real improvement over its current form.
		var stored int64
		for _, v := range part {
			for _, c := range e.opt(v).comps {
				if stored += g.cphys[c]; g.share != nil {
					stored += g.share.own[c] - g.cphys[c]
				}
			}
		}
		if alg != "local" && alg != "current" && j0-e.objective() < g.pol.MinGain*float64(stored) {
			for _, v := range part {
				e.set(v, saved[v])
			}
		}
		if memo && all(part, func(v int32) bool { return e.sel[v] == g.nodes[v].curOpt }) {
			g.pc.put('S', settled, []byte{1})
			if signed {
				g.famDone = append(g.famDone, fam)
			}
		}
	}
	return e, oracled
}
func (g *rgGraph) stockSearchB72388(e *rgEval, part []int32, saved []int32) {
	e.arborescence(part)
	e.localSearch(part, g.pol.MaxEvals/2)
	ja, selA := e.objective(), make([]int32, len(part))
	for k, v := range part {
		selA[k] = e.sel[v]
	}
	for _, v := range part {
		e.set(v, saved[v])
	}
	e.localSearch(part, g.pol.MaxEvals/2)
	if ja < e.objective() {
		for k, v := range part {
			e.set(v, selA[k])
		}
	}
	// B7: multi-base options can lead single moves into a worse optimum than the single-base
	// options alone reach; a start searched over single-base options, then over all, bounds that.
	if g.multiIn(part) && !g.pol.noRestrictedStart {
		jb, selB := e.objective(), make([]int32, len(part))
		for k, v := range part {
			selB[k] = e.sel[v]
			e.set(v, saved[v])
		}
		e.maxBases = 1
		e.arborescence(part)
		e.localSearch(part, g.pol.MaxEvals/4)
		e.maxBases = 0
		e.localSearch(part, g.pol.MaxEvals/4)
		if jb <= e.objective() {
			for k, v := range part {
				e.set(v, selB[k])
			}
		}
	}
}
func stockSnapshot2388(e *rgEval, part []int32) []int32 {
	out := slices.Clone(e.sel)
	_ = part
	return out
}
func stockRestore2388(e *rgEval, part []int32, sel []int32) {
	for _, v := range part {
		e.set(v, sel[v])
	}
}
func (g *rgGraph) stockGroups2388(e *rgEval, part []int32) {
	try := func(pick func(*rgOpt) bool) {
		j0, sel0 := e.objective(), stockSnapshot2388(e, part)
		moved := false
		for _, v := range part {
			for o, opt := range g.nodes[v].opts {
				if pick(opt) && e.allowed(v, int32(o)) {
					e.set(v, int32(o))
					moved = true
					break
				}
			}
		}
		if !moved {
			return
		}
		e.localSearch(part, g.pol.MaxEvals/8)
		if !(e.objective() < j0-1) || !e.feasibleAll(part) {
			stockRestore2388(e, part, sel0)
		}
	}
	if !e.noCanon {
		try(func(o *rgOpt) bool { return o.canon })
		if !e.noSplice && g.spliceIn(part) { // B10: all deep streams, and all canonical forms but deep streams
			try(func(o *rgOpt) bool { return o.splice })
			try(func(o *rgOpt) bool { return o.canon && !o.splice })
		}
	}
	try(func(o *rgOpt) bool { return o.kind == rgRep && !o.canon })
	g.stockJoint2388(e, part)
	// read-priced objectives re-evaluate reads on every move: a smaller exhaustive budget
	limit := int64(1 << 14)
	if g.pol.ReadWeight > 0 || g.pol.WholeWeight > 0 {
		limit = 1 << 10
	}
	j0, sel0 := e.objective(), stockSnapshot2388(e, part)
	if e.oracle(part, limit) && (!(e.objective() <= j0) || !e.feasibleAll(part)) {
		stockRestore2388(e, part, sel0)
	}
}
func (g *rgGraph) stockJoint2388(e *rgEval, part []int32) {
	whole := func(v int32) bool {
		for o, opt := range g.nodes[v].opts {
			if (opt.kind == rgCDC || opt.pin()) && e.allowed(v, int32(o)) {
				e.set(v, int32(o))
				return true
			}
		}
		return false
	}
	var start, best []int32
	var j float64
	for _, in := range g.joint {
		if g.partOf[in[0].v] != g.partOf[part[0]] {
			continue
		}
		if start == nil {
			start, j = stockSnapshot2388(e, part), e.objective()
		}
		for _, x := range in {
			if !e.allowed(x.v, x.o) {
				continue
			}
			e.set(x.v, x.o)
			for _, b := range e.opt(x.v).bases {
				if o := e.opt(b); o.kind != rgCDC && !o.pin() {
					whole(b)
				}
			}
		}
		for range len(part) {
			i := slices.IndexFunc(part, func(v int32) bool { return !e.nodeOK(v) })
			if i < 0 || !whole(part[i]) {
				break
			}
		}
		if e.feasibleAll(part) {
			e.localSearch(part, g.pol.MaxEvals/16)
			if v := e.objective(); v < j-1 && e.feasibleAll(part) {
				best, j = stockSnapshot2388(e, part), v
			}
		}
		stockRestore2388(e, part, start)
	}
	if best != nil {
		stockRestore2388(e, part, best)
	}
}
