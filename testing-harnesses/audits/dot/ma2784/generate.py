from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='var ma2783Lazy = os.Getenv("MA2783_MODE") == "lazy"'
assert s.count(old)==1
s=s.replace(old,'''var ma2784Mode = os.Getenv("MA2784_MODE")
var ma2783Lazy = ma2784Mode == "lazy" || ma2784Mode == "both"
var ma2784WinPrimary = ma2784Mode == "primary" || ma2784Mode == "both"
var ma2784WinHits atomic.Uint64''')
a=s.index('func (s *Store) casReadWin(')
b=s.index("\n}\n",a)+3
v=s[a:b]
x="""	var locs [4]packLoc
	if l := st.appendLocs(locs[:0], sum); len(l) > 0 && l[0].tier == tierHot && int(l[0].pack) < len(st.packs) && !st.packs[l[0].pack].open {
		loc := l[0]"""
assert v.count(x)==1
v=v.replace(x,"""	var loc packLoc
	var have bool
	if ma2784WinPrimary {
		if r:=st.best(&sum); r!=nil {
			loc,have=r.loc(),true
		}
	} else {
		var locs [4]packLoc
		if l:=st.appendLocs(locs[:0],sum); len(l)>0 {
			loc, have=l[0],true
		}
	}
	if have && loc.tier == tierHot && int(loc.pack) < len(st.packs) && !st.packs[loc.pack].open {""")
x="""					return data, nil"""
assert v.count(x)==1
v=v.replace(x,"""					if ma2783Count { ma2784WinHits.Add(1) }
					return data, nil""")
s=s[:a]+v+s[b:]
Path(sys.argv[2]).write_text(s)
