"""Prototype result-set caching for sketch's ordered, serial base refinement."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a,b=s.index('func (g *rgGraph) memOpts('),s.index('// wparams')
q=s[a:b]
start="""	// The target is read only when an encoder runs: cached options need none of its bytes."""
assert q.count(start)==1
q=q.replace(start,"""	// Refinement depends on every single-base estimate and on their stable order.
	// Cache the complete result, never an isolated single. The budgeted path
	// keeps spending and deferral in the original pair order.
	cache := g.pc != nil && g.pol.WorkBudget == 0 && g.pol.yield == nil &&
		nd.canon == nil && !nd.deep && len(g.vops[v]) == 0
	var key [32]byte
	first, gaps := len(nd.opts), m.gaps
	if cache {
		var w rgPW
		w.u(uint64(len(cands)))
		for _, u := range cands {
			n := g.nodes[u]
			w.sha(n.sha)
			w.i(n.size)
		}
		// Existing deltas can suppress an equal envelope; bind exactly that
		// membership before caching only the options this pass added.
		var prior rgPW
		for _, o := range nd.opts {
			if o.kind == rgDelta { prior.sha(o.sum) }
		}
		key = g.pc.key('P', []byte{'r'}, rgSizeKey(nd.sha, nd.size), w.b, prior.b)
		if b := g.pc.get('P', key); b != nil {
			if opts, ok := g.decodeOptions(nd, b); ok {
				g.pc.st.OptionHits++
				nd.opts = append(nd.opts, opts...)
				delete(g.vops, v)
				return nil
			}
			g.pc.st.Corrupt++
		}
		g.pc.st.OptionMisses++
	}
"""+start)
end="	return nil\n}\n\n"
assert q.endswith(end)
q=q[:-len(end)]+"""	if cache && terr == nil && m.gaps == gaps {
		if b, ok := g.encodeOptions(nd.opts[first:]); ok {
			g.pc.put('P', key, b)
		}
	}
"""+end
dst.write_text(s[:a]+q+s[b:])
