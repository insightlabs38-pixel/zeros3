package main
func (e *rgEval) stockState2389(name string, whole bool) OptimizeState {
	g := e.g
	st := OptimizeState{Name: name, Bytes: e.bytes, MetaBytes: e.meta, ComponentBytes: e.bytes - e.meta, WriteBytes: e.writes, Objective: e.objective(), ReadWeight: g.pol.ReadWeight}
	if g.pol.JointPlacement {
		st.LayoutBytes, st.LayoutWriteBytes = e.projectedPackBytes()
	}
	for c, r := range e.ref {
		if r > 0 {
			st.LogicalBytes += g.clen[c]
			st.Components++
			st.SharedBytes += g.cphys[c]
		}
	}
	st.SharedBytes -= st.ComponentBytes
	if g.survives != nil {
		mask, sv := g.survivorMask(), e.surv
		if sv == nil {
			sv = newRGEvalLive(g, e.sel, mask)
		}
		st.SurvivorBytes = sv.bytes
		for v, r := range sv.req {
			switch {
			case mask[v]:
				st.Survivors++
			case r > 0 && g.nodes[v].live:
				st.SurvivorPinned++
			}
		}
	}
	var live int
	for i, nd := range g.nodes {
		v := int32(i)
		if e.req[v] == 0 {
			continue
		}
		st.Required++
		o := e.opt(v)
		d := e.depth(v)
		st.MaxDepth = max(st.MaxDepth, d)
		st.MaxFanout = max(st.MaxFanout, len(e.users[v]))
		switch {
		case o.kind == rgCDC && e.req[v] > 1:
			st.Pins++
		case o.kind == rgCDC:
			st.CDC++
		case o.kind == rgRep || o.kind == rgKeep && nd.cur.Form == authFormRep:
			st.Reps++
		case o.kind == rgKeep && nd.cur.Form == authFormPin:
			st.Pins++
		default:
			st.Deltas++
			if o.loc > 0 {
				st.LocalDeltas++
			}
		}
		if !nd.live {
			continue
		}
		live++
		st.MeanDepth += float64(d)
		ps := rgProbes(nd.size)
		var c4, c64, r4, d4 float64
		for k, p := range ps {
			rs := g.readStats(e, v, p[0], p[1])
			if k < 8 {
				c4, r4, d4 = c4+rs.US/8, r4+float64(rs.Records)/8, d4+float64(rs.Decoded)/8
			} else {
				c64 += rs.US / 4
			}
		}
		st.Cold4KUS += c4
		st.Cold64KUS += c64
		st.Records4K += r4
		st.Decoded4K += d4
		st.SparseUS += e.readCost(v)
		if whole {
			st.WholeUS += g.wholeCost(e, v)
		}
	}
	if live > 0 {
		f := float64(live)
		st.Cold4KUS, st.Cold64KUS, st.SparseUS, st.WholeUS, st.MeanDepth = st.Cold4KUS/f, st.Cold64KUS/f, st.SparseUS/f, st.WholeUS/f, st.MeanDepth/f
		st.Records4K, st.Decoded4K = st.Records4K/f, st.Decoded4K/f
	}
	return st
}
