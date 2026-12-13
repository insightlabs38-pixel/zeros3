from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func planWhole("); b=s.index("\n}\n",a)+3
old=s[a:b]
stock=old.replace("func planWhole(","func ma2564StockPlan(",1)
Path(sys.argv[3]).write_text('package main\nimport("cmp";"math";"slices")\n'+stock)
x=old.replace("func planWhole(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) *wholePlan {",'''func planWhole(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) *wholePlan {
	return planWholeLocate(tbl, ms, func(j int) (int32, uint64) { return at[j].pack, at[j].off }, budget)
}

// planWholeLocate needs physical positions only to order multiple groups.
func planWholeLocate(tbl *digestTable, ms []wholeMember, locate func(int) (int32, uint64), budget int64) *wholePlan {''')
x=x.replace('''		// Root is the group's minimum member, hence its first observed
		// position in the stock loop before the comparison pass.
		ordered = append(ordered, group{int32(r), n, at[r].pack, at[r].off})''','''		ordered = append(ordered, group{r: int32(r), start: n})''')
x=x.replace('''			if l := at[j]; l.pack < g.pack || l.pack == g.pack && l.off < g.off {
				g.pack, g.off = l.pack, l.off
			}''','''			pack, off := locate(j)
			// The first member of this group is its minimum index, and
			// supplies the initial location even for an unpacked chunk.
			if int32(j) == r || pack < g.pack || pack == g.pack && off < g.off {
				g.pack, g.off = pack, off
			}''')
assert "at[j]" in x and x.count("at[j]")==2 and "at[r]" not in x
s=s[:a]+x+s[b:]
code='p := planWhole(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), verifyReuseBudget())'
assert s.count(code)==1
s=s.replace(code,'''st := s.packSnap()
		p := planWholeLocate(rr.tbl, ms, func(j int) (int32, uint64) {
			if loc, ok := st.lookup(rr.tbl.keys[ms[j].refs[0]]); ok {
				return loc.pack + 1, loc.off
			}
			return 0, 0
		}, verifyReuseBudget())''')
Path(sys.argv[2]).write_text(s)
