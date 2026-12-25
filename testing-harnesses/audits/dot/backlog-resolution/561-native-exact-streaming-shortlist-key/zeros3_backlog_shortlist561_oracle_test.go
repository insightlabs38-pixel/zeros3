package main

// shortlistKey binds a target and its ranked candidates, with every field regionCands reads.
func (g *rgGraph) shortlistKey561Stock(v int32, cands []rsCand) [32]byte {
	nd := g.nodes[v]
	w := rgPW{b: rgSizeKey(nd.sha, nd.size)}
	for _, c := range cands {
		un := g.nodes[c.u]
		w.sha(un.sha)
		w.i(un.size)
		w.i(c.cov)
		w.i(c.w)
		w.u(uint64(c.lvl))
		w.u(uint64(len(c.bits)))
		for _, x := range c.bits {
			w.u(x)
		}
		w.u(uint64(len(c.share)))
		for _, x := range c.share {
			w.i(int64(x))
		}
	}
	return g.pc.key('D', w.b)
}
