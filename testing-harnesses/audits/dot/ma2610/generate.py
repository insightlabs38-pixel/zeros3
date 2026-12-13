from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('// wholeScratch is');b=s.index('// planWholeGroups merges',a)
source=s[a:b]
g=source.index('func wholeGroups(')
head=source[:g]
stock=source[g:]
mod=stock.replace('func wholeGroups(tbl *digestTable, ms []wholeMember, at []packLoc) [][]int32 {','''func wholeGroups(tbl *digestTable, ms []wholeMember, at []packLoc) [][]int32 {
	return wholeGroupsInto(ms, at, wholeScratch(tbl))
}

// wholeGroupsInto borrows the planner's digest positions, initially -1,
// then resets them so the retention planner can use the same buffer.
func wholeGroupsInto(ms []wholeMember, at []packLoc, owner []int32) [][]int32 {''')
old='''	owner := make([]int32, tbl.len())
	for i := range owner {
		owner[i] = -1
	}
	nrefs := 0
	for j := range ms {
		nrefs += len(ms[j].refs)'''
assert mod.count(old)==1
mod=mod.replace(old,'''	for j := range ms {''')
anchor='''	// group members by root; a group sorts at its earliest first chunk'''
assert mod.count(anchor)==1
mod=mod.replace(anchor,'''	for i := range owner {
		owner[i] = -1
	}
'''+anchor)
if sys.argv[3]=='prod':
 s=s[:a]+head+mod+s[b:]
 key='''		groups := wholeGroups(rr.tbl, ms, s.wholeOrder(rr.tbl, ms))
		scratch := wholeScratch(rr.tbl)'''
 assert s.count(key)==1
 s=s.replace(key,'''		scratch := wholeScratch(rr.tbl)
		groups := wholeGroupsInto(ms, s.wholeOrder(rr.tbl, ms), scratch)''')
 key='''	return planWholeGroups(tbl, ms, wholeGroups(tbl, ms, at), budget, wholeScratch(tbl))'''
 assert s.count(key)==1
 s=s.replace(key,'''	scratch := wholeScratch(tbl)
	return planWholeGroups(tbl, ms, wholeGroupsInto(ms, at, scratch), budget, scratch)''')
else:
 s='''package main
import("cmp";"maps";"slices")
type digestTable struct{ n int }
func (d *digestTable)len()int{return d.n}
type packLoc struct{pack uint32;off uint64}
type wholeMember struct{refs []uint32}

'''+head+stock.replace('func wholeGroups(','func stockGroups(')+mod
Path(sys.argv[2]).write_text(s)
