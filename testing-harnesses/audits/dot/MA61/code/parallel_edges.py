"""Optional exact duplicate, not dominance, reduction in a solver vertex's edges."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a,b=s.index("func (e *rgEval) arborescence("),s.index("func b2f(")
z=s[a:b]
old="""	for i, v := range part {
		nd := g.nodes[v]"""
assert z.count(old)==1
z=z.replace(old,"""	type edgeKey struct { from int; weight uint64 }
	seen := make(map[edgeKey]struct{})
	for i, v := range part {
		start := len(edges)
		nd := g.nodes[v]""",1)
old="""	}
	chosen := rgEdmonds(n+1, n, edges)"""
assert z.count(old)==1
z=z.replace(old,"""		// Equal endpoint and bitwise weight guarantee identical later
		// arithmetic. Do not discard heavier parallels: rounding during
		// contraction can make their adjusted weights tie by input order.
		end, pos := len(edges), start
		clear(seen)
		for k := start; k < end; k++ {
			ed := edges[k]
			key := edgeKey{ed.from, math.Float64bits(ed.w)}
			if _, ok := seen[key]; ok { continue }
			seen[key] = struct{}{}
			edges[pos], edgeOpt[pos] = ed, edgeOpt[k]
			pos++
		}
		edges, edgeOpt = edges[:pos], edgeOpt[:pos]
	}
	chosen := rgEdmonds(n+1, n, edges)""")
dst.write_text(s[:a]+z+s[b:])
