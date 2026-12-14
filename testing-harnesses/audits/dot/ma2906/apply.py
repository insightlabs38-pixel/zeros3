from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type agGroup struct')
b=s.index('// agRegroupLocked',a)
x=s[a:b]
def sub(k,v):
 global x
 assert x.count(k)==1,k
 x=x.replace(k,v,1)
sub('\tlive    int64    // bytes of frames that decide their content','''	live    int64    // bytes of frames that decide their content
	ma2906Frames int64
	ma2906HasTomb bool''')
sub('''func (x *agLog) apply(g *agGroup, ents []agEnt) {
	for _, e := range ents {''','''func (x *agLog) apply(g *agGroup, ents []agEnt) {
	for _, e := range ents {
		g.ma2906Frames += e.loc.n
		g.ma2906HasTomb = g.ma2906HasTomb || e.loc.kind == agTombFrame''')
sub('// agCompact regroups legacy record files','var ma2906SkipSpotless atomic.Bool\n\n// agCompact regroups legacy record files')
sub('''		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {''','''		if ma2906SkipSpotless.Load() && g.ma2906Frames > 0 && g.live == g.ma2906Frames && !g.ma2906HasTomb {
			continue
		}
		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {''')
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
