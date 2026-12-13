from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a=src.index('func planWholeGroups(');b=src.index('// wholePrefetch tells',a)
old=src[a:b]
c=old.index('type wholeFarEnt struct')
patch=old[:c]
def replace(a,b):
 global patch
 assert patch.count(a)==1,(a,patch.count(a))
 patch=patch.replace(a,b)
replace('\tkeptNext := make(map[uint32]int32)\n','')
replace('delete(keptNext, c)','far.drop(c)')
assert patch.count('keptNext[c] = nu\n\t\t\theap.Push(&far, wholeFarEnt{nu, c})')==1
patch=patch.replace('keptNext[c] = nu\n\t\t\theap.Push(&far, wholeFarEnt{nu, c})','far.set(wholeFarEnt{nu, c})')
replace('''			keptNext[c] = nu
			used += tbl.lens[c]
			heap.Push(&far, wholeFarEnt{nu, c})''','''			used += tbl.lens[c]
			far.set(wholeFarEnt{nu, c})''')
replace('''				e := heap.Pop(&far).(wholeFarEnt)
				if kept[e.c] < 0 || keptNext[e.c] != e.next {
					continue // stale
				}
				kept[e.c] = -1
				delete(keptNext, e.c)''','''				e := far.pop()
				kept[e.c] = -1''')
patch+=Path('ma2609/heap.txt').read_text()+'\n'
if sys.argv[3]=='native':
 Path(sys.argv[2]).write_text(src[:a]+patch+src[b:])
else:
 td=src[src.index('type wholeMember struct {'):src.index('// wholeOrder gives')]
 Path(sys.argv[2]).write_text('package main\nimport("container/heap";"math")\ntype digestTable struct{ lens []int64 }\n'+td+old.replace('planWholeGroups','stockPlanWholeGroups').replace('wholeFar','stockWholeFar')+patch)
