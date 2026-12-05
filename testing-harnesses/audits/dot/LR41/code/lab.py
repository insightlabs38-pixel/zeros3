"""Attach lab-only index decision and per-build duration observability."""
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b,1)
edit("var ma65Observe func(byte, *rgEval, []int32)",'''var ma65Observe func(byte, *rgEval, []int32)
var lr41Trace func(byte,[32]byte,int64)
var lr41Build func([32]byte,int,int,int64)
var lr41AdviceResult func(bool,int,int)
''')
edit("e := c.m[sha]\n\tif e == nil {",'''e := c.m[sha]
 if lr41Trace!=nil {
  code:=byte('M');var cost int64
  if e!=nil{if e.cost>0 {code='H';cost=e.cost}else{code='J'}}
  lr41Trace(code,sha,cost)
 }
 if e == nil {''')
edit("x, err := dwDcoreBuildIndex([][]byte{b}, p)\n\t\tc.mu.Lock()",'''var start time.Time
 if lr41Build!=nil {start=time.Now()}
 x, err := dwDcoreBuildIndex([][]byte{b}, p)
 if !start.IsZero() && err==nil {lr41Build(sha,len(b),len(x.table),time.Since(start).Nanoseconds())}
 c.mu.Lock()''')
edit("e.cost = int64(len(x.table))*8 + int64(cap(b))",'''e.cost = int64(len(x.table))*8 + int64(cap(b))
 if lr41Trace!=nil{lr41Trace('B',sha,e.cost)}''')
edit("if e.cost > c.budget {\n\t\t\tdelete(c.m, sha)",'''if e.cost > c.budget {
 if lr41Trace!=nil{lr41Trace('D',sha,e.cost)}
 delete(c.m, sha)''')
a=s.index('func (c *authIdxCache) get(');z=s.index('\n}',a)
q=s[a:z]
if 'if a != nil && a.valid && !a.admit(sha, e.cost, c) {' in q:
 q=q.replace('if a != nil && a.valid && !a.admit(sha, e.cost, c) {','if a != nil && a.valid && !a.admit(sha, e.cost, c) {\n if lr41Trace!=nil{lr41Trace(\'D\',sha,e.cost)}')
q=q.replace('c.used -= c.m[old].cost','if lr41Trace!=nil{lr41Trace(\'E\',old,c.m[old].cost)}\n c.used -= c.m[old].cost',1)
s=s[:a]+q+s[z:]
a=s.index("func (g *rgGraph) encodeBlob(");b=s.index("func (g *rgGraph) writeBlob(",a)
q=s[a:b]
assert q.count("x, err = dwDcoreBuildIndex(xs, prm)")==1
q=q.replace("x, err = dwDcoreBuildIndex(xs, prm)","if lr41Trace!=nil{lr41Trace('U',nd.sha,int64(len(xs)))}\n x, err = dwDcoreBuildIndex(xs, prm)",1)
s=s[:a]+q+s[b:]
if "defer func() { g.xidx.applyAdvice = nil }()" in s:
 edit("defer func() { g.xidx.applyAdvice = nil }()", """defer func(){
  if a:=g.xidx.applyAdvice; a!=nil && lr41AdviceResult!=nil {
   remaining:=0
   for _,q:=range a.nextUse{remaining+=len(q)}
   lr41AdviceResult(a.valid,a.at,remaining)
  }
  g.xidx.applyAdvice=nil
 }()""")
p.write_text(s)
