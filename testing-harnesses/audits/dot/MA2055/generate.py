from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index('func xdResidProgram('); b=s.index('// xdDemoteBelow',a)
r=s[a:b]
def rep(old,new):
 global r
 assert r.count(old)==1,(old,r.count(old))
 r=r.replace(old,new,1)
rep('ops := make([]xdOp, 0, len(fops)+8)','''mode:=ma2055Mode.Load()
 ops := make([]xdOp, 0, len(fops)+8)
 var residual []byte
 diff:=func(a,b []byte) []byte{
  if mode&1==0{return xdResidual(a,b)}
  at:=len(residual)
  residual=append(residual,make([]byte,len(a))...)
  for i:=range a{residual[at+i]=a[i]-b[i]}
  return residual[at:at+len(a)]
 }''')
rep('res: xdResidual(lit[:lf], fwd)','res: diff(lit[:lf], fwd)')
rep('res: xdResidual(lit[len(lit)-lb:], back[len(back)-lb:])','res: diff(lit[len(lit)-lb:], back[len(back)-lb:])')
rep('var head, lits, res []byte','''var head, lits, res []byte
 if mode&1!=0{
  res=residual
  // Point the selected ops to the final backing allocation and drop old growth buffers.
  at:=0
  for i:=range ops{
   if n:=len(ops[i].res);n!=0{
    ops[i].res=res[at:at+n:at+n]
    at+=n
   }
  }
 }
 if mode&2!=0{
  n:=0
  for _,op:=range ops{n+=len(op.lit)}
  if n>0{lits=make([]byte,0,n)}
 }''')
rep('res = append(res, op.res...)','if mode&1==0{res = append(res, op.res...)}')
rep('p := binary.AppendUvarint(nil, uint64(len(res)))','''var p []byte
 if mode&2!=0{p=make([]byte,0,len(head)+len(lits)+len(res)+2*binary.MaxVarintLen64)}
 p = binary.AppendUvarint(p, uint64(len(res)))''')
s=s[:a]+'var ma2055Mode atomic.Int64\n\n'+r+s[b:]
p.write_text(s)
