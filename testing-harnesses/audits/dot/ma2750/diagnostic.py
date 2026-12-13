from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='''	live    int64    // bytes of frames that decide their content'''
y='''	live    int64    // bytes of frames that decide their content
	frameBytes int64 // data/tomb frames, excluding the group seal and header
	hasTomb bool     // even a live tomb can have reclamation work'''
assert s.count(x)==1
s=s.replace(x,y)
x='''	for _, e := range ents {
		if prev, ok := x.win[e.sha]; ok {'''
y='''	for _, e := range ents {
		g.frameBytes += e.loc.n
		g.hasTomb = g.hasTomb || e.loc.kind == agTombFrame
		if prev, ok := x.win[e.sha]; ok {'''
assert s.count(x)==1
s=s.replace(x,y)
x='''		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {'''
y='''		if ma2750FullGuard && g.sealed && !g.hasTomb && g.frameBytes > 0 &&
			g.live == g.frameBytes && g.frameBytes >= agTargetBytes-agHeaderLen {
			// This group already fills a target and every data frame
			// still decides its content. Rebuilding it re-creates
			// the seal index that depressed the old utilization.
			continue
		}
		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {'''
assert s.count(x)==1
s=s.replace(x,y)
i=s.index('// agCompact regroups')
s=s[:i]+'''var ma2750FullGuard = os.Getenv("MA2750_ARM") == "guard"

'''+s[i:]
Path(sys.argv[2]).write_text(s)
