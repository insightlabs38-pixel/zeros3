package main
import("bytes";"encoding/json";"fmt";"slices")
func (g *rgGraph) stockPartSig2394(part []int32) ([32]byte, bool) {
	var sig [32]byte
	if g.pc == nil || g.pol.JointPlacement || g.pol.Oracle {
		return sig, false
	}
	nodes := slices.Clone(part)
	slices.SortFunc(nodes, func(a, b int32) int { return bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]) })
	sp := g.pol
	sp.Apply, sp.ReserveFreeBytes, sp.Pareto, sp.IndexedGeneration, sp.WorkBudget = false, 0, nil, "", 0
	pol, err := json.Marshal(sp)
	if err != nil {
		return sig, false
	}
	w := rgPW{b: append(g.pc.params['S'][:], pol...)}
	w.b = fmt.Appendf(w.b, "%v|%d|%v|%v|", g.model, g.block, g.grouped, g.share != nil)
	phrases := map[int32]uint64{} // in order of first use: their numbers change from pass to pass
	for _, v := range nodes {
		nd := g.nodes[v]
		w.sha(nd.sha)
		w.i(nd.size)
		w.u(uint64(b2i(nd.live) | b2i(nd.fixed)<<1 | b2i(nd.newest)<<2 | b2i(int(v) < len(g.survives) && g.survives[v])<<3 | b2i(nd.obj == nil)<<4))
		w.i(int64(nd.extDep))
		w.i(int64(nd.curOpt))
		w.u(uint64(len(nd.opts)))
		for _, o := range nd.opts {
			if o.id == ([32]byte{}) {
				return sig, false
			}
			w.sha(o.id)
			w.i(o.write)
			w.i(o.meta)
			for _, c := range o.comps {
				w.i(g.cphys[c])
				w.u(uint64(b2i(g.craw[c])))
				w.i(g.pend(c))
				w.i(int64(g.ext[c]))
				if g.share == nil {
					continue
				}
				w.i(g.share.own[c])
				w.u(uint64(len(g.share.phrases[c])))
				for _, p := range g.share.phrases[c] {
					k, ok := phrases[p]
					if !ok {
						k = uint64(len(phrases))
						phrases[p] = k
						w.i(int64(g.share.cost[p]))
					}
					w.u(k)
				}
			}
		}
	}
	return g.pc.key('S', w.b), true
}
