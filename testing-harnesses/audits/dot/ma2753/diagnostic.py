from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agCompact(')
b=s.index('\n}\n',a)+3
v=s[a:b]
i=v.index('\tx.mu.RLock()\n\tvar victims []*agGroup')
j=v.index('\n\tif len(victims) > 0 {',i)
v=v[:i]+'''	x.mu.RLock()
	selectAt := time.Now()
	var victims []*agGroup
	isVictim := func(g *agGroup) bool {
		if len(g.damaged) > 0 {
			rep.DamagedRetained++
			return false
		}
		return g.sealed && float64(g.live)<agCompactLive*float64(g.end-agHeaderLen)
	}
	switch ma2753Mode {
	case "ids", "ids-guard":
		var keys []uint64
		for id,g:=range x.groups {
			if isVictim(g) { keys=append(keys,id) }
		}
		slices.Sort(keys)
		if len(keys)>0 {
			victims=make([]*agGroup,len(keys))
			for i,id:=range keys { victims[i]=x.groups[id] }
		}
	case "pointers":
		for _,g:=range x.groups {
			if isVictim(g){ victims=append(victims,g) }
		}
	default:
		for _,id:=range slices.Sorted(maps.Keys(x.groups)) {
			if g:=x.groups[id]; isVictim(g) { victims=append(victims,g) }
		}
	}
	ma2753SelectNS.Add(time.Since(selectAt).Nanoseconds())
	x.mu.RUnlock()
	if ma2753Mode == "pointers" {
		slices.SortFunc(victims,func(a,b *agGroup)int{return cmp.Compare(a.seq,b.seq)})
	}'''+v[j:]
s=s[:a]+v+s[b:]
a=s.index('func (s *Store) agRewrite(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''			outside := slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })'''
y='''			var outside bool
			if ma2753Mode != "ids-guard" || (w == e.loc && e.loc.kind == agTombFrame) {
				outside = slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })
			}'''
assert v.count(x)==1
v=v.replace(x,y);s=s[:a]+v+s[b:]
a=s.index('// agCompact regroups')
s=s[:a]+'''var ma2753Mode = os.Getenv("MA2753_MODE")
var ma2753SelectNS atomic.Int64

'''+s[a:]
Path(sys.argv[2]).write_text(s)
