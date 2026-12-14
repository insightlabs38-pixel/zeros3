from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	if pol.AllowRep {
		if pol.CompiledTransforms {
			if err := g.compiledOpts(ctx, m, eligible); err != nil {'''
b='''    // The remaining phases use chosen options, not warm trial scratch.
    g.preRank, g.preEst, g.preOps, g.preProg, g.preFor, g.preUnion = nil, nil, nil, nil, nil, nil
	if pol.AllowRep {
		if pol.CompiledTransforms {
			if err := g.compiledOpts(ctx, m, eligible); err != nil {'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b,1))
