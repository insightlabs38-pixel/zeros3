from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func planWholeGroups('); b=s.index('\n}\n',a)+3
old=s[a:b]
c=s.index('type wholeFarEnt struct',b);d=s.index('// wholePrefetch',c)
out=['''package main
import("container/heap";"math")
type digestTable struct{ lens []int64 }
type wholeMember struct{ refs []uint32 }
type wholePlan struct {
 seqM []uint32
 seqR []int32
 reads []uint32
 uses []int32
 peak int64
 heapPeak int
}
''',s[c:d],old.replace('func planWholeGroups(', 'func stockWhole(').replace('\t\t}\n\t}\n\treturn p','\t\t}\n\t\tp.heapPeak=max(p.heapPeak,len(far))\n\t}\n\treturn p')]
reap=old.replace('func planWholeGroups(', 'func reapedWhole(')
reap=reap.replace('heap.Push(&far, wholeFarEnt{nu, c})','far.pushTyped(wholeFarEnt{nu, c})')
reap=reap.replace('e := heap.Pop(&far).(wholeFarEnt)', 'e := far.popTyped()')
reap=reap.replace('''		}
	}
	return p''','''		}
		if len(far)>2*len(keptNext)+64 {
			l:=far[:0]
			for _,e:=range far {
				if kept[c]>=0 { /* the live check below uses e.c */ }
				if kept[e.c]>=0 && keptNext[e.c]==e.next { l=append(l,e) }
			}
			far=l
			heap.Init(&far)
		}
		p.heapPeak=max(p.heapPeak,len(far))
	}
	return p''').replace('\t\t\t\tif kept[c]>=0 { /* the live check below uses e.c */ }\n','')
out.append(reap)
indexed=old.replace('func planWholeGroups(', 'func indexedWhole(')
indexed=indexed.replace('\tkeptNext := make(map[uint32]int32)\n\tvar far wholeFar','\tfar := indexFar{at:make(map[uint32]int)}')
indexed=indexed.replace('delete(keptNext, c)','far.remove(far.at[c])')
indexed=indexed.replace('keptNext[c] = nu\n\t\t\theap.Push(&far, wholeFarEnt{nu, c})','far.h[far.at[c]].next=nu\n\t\t\tfar.up(far.at[c])',1)
indexed=indexed.replace('\t\t\tkeptNext[c] = nu\n','')
indexed=indexed.replace('heap.Push(&far, wholeFarEnt{nu, c})','far.push(wholeFarEnt{nu,c})')
a=indexed.index('\t\t\t\te := heap.Pop')
b=indexed.index('\n\t\t\t\tused -= ',a)
indexed=indexed[:a]+'''\t\t\t\te:=far.remove(0)
				kept[e.c]=-1'''+indexed[b:]
indexed=indexed.replace('\t\t}\n\t}\n\treturn p','\t\t}\n\t\tp.heapPeak=max(p.heapPeak,len(far.h))\n\t}\n\treturn p')
assert 'keptNext' not in indexed and 'heap.' not in indexed
out.append(indexed)
Path(sys.argv[2]).write_text('\n'.join(out))
