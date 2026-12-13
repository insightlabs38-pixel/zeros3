from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def grab(name):
 a=s.index('func '+name+'(');b=s.index('\n}\n',a)+3
 return s[a:b]
def edit(t,a,b):
 assert t.count(a)==1,a
 return t.replace(a,b)
old=grab('wholeGroups')
body=edit(old,'func wholeGroups(tbl *digestTable, ms []wholeMember, at []packLoc) [][]int32 {','''func wholeGroupsInto(ms []wholeMember, at []packLoc, owner []int32) [][]int32 {''')
body=edit(body,'\towner := make([]int32, tbl.len())\n\tfor i := range owner {\n\t\towner[i] = -1\n\t}\n','')
body=edit(body,'''if o := owner[c]; o < 0 {
				owner[c] = int32(j)
			} else if a, b := root(o), root(int32(j)); a != b {''','''if o := owner[c]; o == 0 {
				owner[c] = int32(j) + 1
			} else if a, b := root(o-1), root(int32(j)); a != b {''')
wrap='''func wholeGroups(tbl *digestTable, ms []wholeMember, at []packLoc) [][]int32 {
	return wholeGroupsInto(ms, at, make([]int32, tbl.len()))
}

// wholeGroupsInto uses zeroed caller-owned scratch. Its 1-based member
// ordinals are not retained, so whole planning can reuse the same array.
'''
s=edit(s,old,wrap+body)
stock=edit(old,'func wholeGroups(', 'func ma2709StockWholeGroups(')
Path(sys.argv[3]).write_text('package main\nimport("cmp";"maps";"slices")\n'+stock)
v=grab('(s *Store) verifyWholeObjects')
n=edit(v,'''bad := make([]bool, rr.tbl.len())
	for _, i := range rr.invalidChunks {
		bad[i] = true
	}''','''var bad []bool
	if len(rr.invalidChunks) != 0 {
		bad = make([]bool, rr.tbl.len())
		for _, i := range rr.invalidChunks {
			bad[i] = true
		}
	}''')
n=edit(n,'''\tvar ms []wholeMember
	for _, pt := range parts {''','''\tvar count int
	for _, pt := range parts {
		count += len(pt)
	}
	ms := make([]wholeMember, 0, count)
	for _, pt := range parts {''')
n=edit(n,'''\t\tgroups := wholeGroups(rr.tbl, ms, s.wholeOrder(rr.tbl, ms))
		scratch := wholeScratch(rr.tbl)''','''\t\tscratch := make([]int32, rr.tbl.len())
		groups := wholeGroupsInto(ms, s.wholeOrder(rr.tbl, ms), scratch)
		// The planner initializes the touched scratch entries for every
		// window, regardless of the old grouping values.''')
s=edit(s,v,n)
v=grab('(s *Store) wholeCollect')
s=edit(s,v,edit(v,'if idx < 0 || bad[idx] {','if idx < 0 || bad != nil && bad[idx] {'))
v=grab('planWhole')
s=edit(s,v,edit(v,'return planWholeGroups(tbl, ms, wholeGroups(tbl, ms, at), budget, wholeScratch(tbl))','scratch := make([]int32, tbl.len())\n\treturn planWholeGroups(tbl, ms, wholeGroupsInto(ms, at, scratch), budget, scratch)'))
Path(sys.argv[2]).write_text(s)
