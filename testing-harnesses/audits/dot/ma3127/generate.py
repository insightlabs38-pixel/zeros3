from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	if pol.AllowRep {
		if pol.CompiledTransforms {
			if err := g.compiledOpts(ctx, m, eligible); err != nil {'''
b='''    if ma3127Drop.Load(){
        // No warm-block consumers follow the delta generation loop.
        g.preRank=nil
        g.preEst=nil
        g.preOps=nil
        g.preProg=nil
        g.preFor=nil
        g.preUnion=nil
    }
	if pol.AllowRep {
		if pol.CompiledTransforms {
			if err := g.compiledOpts(ctx, m, eligible); err != nil {'''
assert s.count(a)==1
s=s.replace(a,b)
i=s.index('func (g *rgGraph) compiledOpts(')
s=s[:i]+'var ma3127Drop atomic.Bool\n\n'+s[i:]
Path(sys.argv[2]).write_text(s)
