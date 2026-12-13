from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) casReadWin(")
b=s.index("\n}\n",a)+3
v=s[a:b]
old="""	var locs [4]packLoc
	if l := st.appendLocs(locs[:0], sum); len(l) > 0 && l[0].tier == tierHot && int(l[0].pack) < len(st.packs) && !st.packs[l[0].pack].open {
		loc := l[0]"""
new="""	// A request window only tries the primary hot sealed copy.
	// The ordinary CAS path still tries alternatives on failure.
	if r := st.best(&sum); r != nil && r.tier() == tierHot {
		loc := r.loc()
		if int(loc.pack) >= len(st.packs) || st.packs[loc.pack].open {
			return s.casRead(sum)
		}"""
assert v.count(old)==1
Path(sys.argv[2]).write_text(s[:a]+v.replace(old,new)+s[b:])
