from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (st *packState) appendLocs(")
b=s.index("\n}\n",a)+3
v=s[a:b]
x=v.index("\tfor _, ix := range st.levels {\n")
y=v.index("\n\tif len(st.levels) > 1",x)
body=v[x:y]
start=body.index("\n")+1
end=body.rindex("\n\t}")
inside=body[start:end]
inside="\n".join(l[1:] if l.startswith("\t") else l for l in inside.split("\n"))
assert inside.count("\t\t\tcontinue")==1
inside=inside.replace("\t\t\tcontinue","\t\t\treturn dst")
inside=inside.replace("ix.run.rows(&sum,","ix.run.rows(sum,").replace("ix.find(&sum)","ix.find(sum)").replace("ix.dupsOf(&sum)","ix.dupsOf(sum)")
v=v[:x]+"""	for _, ix := range st.levels {
		dst=st.ma2783AppendLevel(dst,ix,&sum)
	}"""+v[y:]
v+="""

// Diagnostic switches keep the lookup counter off in the timed lanes.
var ma2783Lazy = os.Getenv("MA2783_MODE") == "lazy"
var ma2783Count = os.Getenv("MA2783_COUNT") == "1"
var ma2783Levels atomic.Uint64

func (st *packState) ma2783AppendLevel(dst []packLoc, ix *locIndex, sum *[32]byte) []packLoc {
	if ma2783Count {
		ma2783Levels.Add(1)
	}
"""+inside+"""
	return dst
}

func (st *packState) ma2783ReadLocs(scratch []packLoc,sum [32]byte) iter.Seq[packLoc] {
	return func(yield func(packLoc) bool) {
		if !ma2783Lazy || len(st.levels)<2 {
			for _, l := range st.appendLocs(scratch,sum) {
				if !yield(l) { return }
			}
			return
		}
		var coldSmall [4]packLoc
		cold := coldSmall[:0]
		for _, ix := range st.levels {
			copies:=st.ma2783AppendLevel(scratch[:0],ix,&sum)
			for _, l:=range copies {
				if l.tier==tierHot {
					if !yield(l) { return }
				} else {
					cold=append(cold,l)
				}
			}
		}
		slices.SortStableFunc(cold,func(a,b packLoc)int {return cmp.Compare(a.tier,b.tier)})
		for _, l:=range cold {
			if !yield(l) { return }
		}
	}
}
"""
s=s[:a]+v+s[b:]
a=s.index("func (s *Store) casReadH(")
b=s.index("\n}\n",a)+3
v=s[a:b]
needle="for _, loc := range st.appendLocs(locs[:0], sum) {"
assert v.count(needle)==1
s=s[:a]+v.replace(needle,"for loc := range st.ma2783ReadLocs(locs[:0], sum) {")+s[b:]
Path(sys.argv[2]).write_text(s)
