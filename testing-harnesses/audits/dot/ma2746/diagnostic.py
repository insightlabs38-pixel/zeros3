from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agCompact(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	for _, q := range slices.Sorted(maps.Keys(x.groups)) {
		g := x.groups[q]
		if len(g.damaged) > 0 {
			rep.DamagedRetained++ // never rewritten: verify reports it, repair is explicit
			continue
		}
		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {
			victims = append(victims, g)
		}
	}
	x.mu.RUnlock()
	if len(victims) > 0 {'''
y='''	visit := func(g *agGroup) {
		if len(g.damaged) > 0 {
			rep.DamagedRetained++ // never rewritten: verify reports it, repair is explicit
			return
		}
		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {
			victims = append(victims, g)
		}
	}
	if ma2746Sort {
		for _, g := range x.groups {
			visit(g)
		}
	} else {
		for _, q := range slices.Sorted(maps.Keys(x.groups)) {
			visit(x.groups[q])
		}
	}
	x.mu.RUnlock()
	if ma2746Sort {
		slices.SortFunc(victims, func(a,b *agGroup) int { return cmp.Compare(a.seq,b.seq) })
	}
	if len(victims) > 0 {'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+v+s[b:]
a=s.index('func (s *Store) agRewrite(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''			outside := slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })'''
y='''			var outside bool
			if !ma2746Guard || (w == e.loc && e.loc.kind == agTombFrame) {
				outside = slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })
			}'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+v+s[b:]
i=s.index('// agCompact regroups')
s=s[:i]+'''var ma2746Mode = os.Getenv("MA2746_MODE")
var ma2746Sort = ma2746Mode == "sort" || ma2746Mode == "both"
var ma2746Guard = ma2746Mode == "guard" || ma2746Mode == "both"

'''+s[i:]
Path(sys.argv[2]).write_text(s)
