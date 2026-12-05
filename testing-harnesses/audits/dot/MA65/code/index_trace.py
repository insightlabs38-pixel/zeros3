"""Optional lab index trace: capture real requests, initial residency, builds, unions and evictions."""
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
edit('var ma65Observe func(byte, *rgEval, []int32)','var ma65Observe func(byte, *rgEval, []int32)\nvar ma65IndexTrace func(byte,[32]byte,int64)')
edit('e := c.m[sha]\n\tif e == nil {','''e := c.m[sha]
 if ma65IndexTrace!=nil {
   state:=byte('M')
   var cost int64
   if e!=nil { if e.cost>0 {state='H';cost=e.cost}else{state='J'} }
   ma65IndexTrace(state,sha,cost)
 }
	if e == nil {''')
edit('e.cost = int64(len(x.table))*8 + int64(cap(b))\n\t\tif e.cost > c.budget {','''e.cost = int64(len(x.table))*8 + int64(cap(b))
 if ma65IndexTrace!=nil {ma65IndexTrace('B',sha,e.cost)}
		if e.cost > c.budget {''')
edit('c.used -= c.m[old].cost\n\t\t\tdelete(c.m, old)','''if ma65IndexTrace!=nil {ma65IndexTrace('E',old,c.m[old].cost)}
 c.used -= c.m[old].cost
			delete(c.m, old)''')
a=s.index('func (g *rgGraph) encodeBlob(')
b=s.index('func (g *rgGraph) writeBlob(',a)
q=s[a:b]
assert q.count('x, err = dwDcoreBuildIndex(xs, prm)')==1
q=q.replace('x, err = dwDcoreBuildIndex(xs, prm)', "if ma65IndexTrace!=nil {ma65IndexTrace('U',nd.sha,int64(len(xs)))}\n x, err = dwDcoreBuildIndex(xs, prm)",1)
p.write_text(s[:a]+q+s[b:])
