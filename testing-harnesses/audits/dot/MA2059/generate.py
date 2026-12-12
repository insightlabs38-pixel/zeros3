from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdBuildDictIndex('); b=s.index('type xdBlockKey',a);f=s[a:b]
g=f.replace('func xdBuildDictIndex(', 'func ma2059DictIndex(',1)
g=g.replace('filter := make([]uint64, 1<<18)\n\tslot := func(g uint64) uint64 { return (g * 0x9e3779b97f4a7c15) >> 40 }\n','')
g=g.replace('\n\t\t\t\ts := slot(g)\n\t\t\t\tfilter[s>>6] |= 1 << (s & 63)','')
it='\tfor bi, b := range srcs {'
assert g.count(it)==1 and g.count('make([]uint64, 1<<18)')==0
g=g.replace(it,''' // Start at 32Ki bits only when there are actual grams. Power-of-two size
 // with at least 32 bits per unique gram, but never larger than stock.
 n:=uint64(len(x.pos))
 k:=40-bits.Len64(max(uint64(1),n)-1)
 if ma2059Mode.Load()==1{k=40}else{k=min(49,max(40,k))}
 filter:=make([]uint64,uint64(1)<<(58-k))
 slot:=func(g uint64)uint64{return (g*0x9e3779b97f4a7c15)>>k}
 for g:=range x.pos{
  s:=slot(g)
  filter[s>>6]|=1<<(s&63)
 }
'''+it)
# Compute log2 bit width for a 32 bits/gram target, bounded by 2^15..2^24.
g=g.replace('k:=40-bits.Len64(max(uint64(1),n)-1)','k:=59-bits.Len64(max(uint64(1),n)-1)')
f=f.replace('*xdDictIndex {','*xdDictIndex {\n if ma2059Mode.Load()!=0{return ma2059DictIndex(frames,srcs)}',1)
p.write_text(s[:a]+'var ma2059Mode atomic.Int64\n\n'+f+g+s[b:])
