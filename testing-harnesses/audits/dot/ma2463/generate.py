from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func planWhole(');b=s.index('\ntype wholeFarEnt',a)
orig=s[a:b]
lo=orig.index('\t// group members by root;')
hi=orig.index('\tp := &wholePlan',lo)
candidate=orig[:lo]+'''	// Flatten groups in root order. The per-root cursor doubles as the
	// exclusive end after filling, so only two int32 arrays are needed.
	end := make([]int32, len(ms))
	members := make([]int32, len(ms))
	for j := range ms {
		r := root(int32(j))
		parent[j] = r
		end[r]++
	}
	type group struct { r int32; start int32; pack int32; off uint64 }
	var ordered []group
	var n int32
	for r, count := range end {
		if count == 0 { continue }
		// Root is the group's minimum member, hence its first observed
		// position in the stock loop before the comparison pass.
		ordered=append(ordered,group{int32(r),n,at[r].pack,at[r].off})
		end[r]=n
		n+=count
	}
	if len(ordered)>1 {
		// The active group ordinal is a temporary per-root lookup.
		keys:=make([]int32,len(ms))
		for j,g:=range ordered {keys[g.r]=int32(j)}
		for j,r:=range parent {
			members[end[r]]=int32(j)
			end[r]++
			g:=&ordered[keys[r]]
			if l:=at[j];l.pack<g.pack||l.pack==g.pack&&l.off<g.off {g.pack,g.off=l.pack,l.off}
		}
	} else if len(ordered)==1 {
		g:=&ordered[0]
		for j:=range members{
			members[j]=int32(j)
		}
		end[g.r]=int32(len(members))
	}
	slices.SortFunc(ordered,func(a,b group) int {
		return cmp.Or(cmp.Compare(a.pack,b.pack),cmp.Compare(a.off,b.off),cmp.Compare(a.r,b.r))
	})
'''+orig[hi:]
# Reuse the array containing flattened root IDs as a read-only source
# until all members are placed. All current stock group scans are stable by j.
candidate=candidate.replace('for _, r := range keys {\n\t\th = h[:0]\n\t\tfor _, j := range groups[r] {',
 'for _, g := range ordered {\n\t\th = h[:0]\n\t\tfor _, j := range members[g.start:end[g.r]] {')
assert candidate.count('func planWhole(')==1 and 'maps.' not in candidate and 'groups[' not in candidate
p.write_text(s[:a]+orig+candidate.replace('func planWhole(','func ma2463Flat(',1)+s[b:])
