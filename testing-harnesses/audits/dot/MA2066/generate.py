from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def region(a,b,x,y):
 global s
 i=s.index(a);j=s.index(b,i)
 assert s[i:j].count(x)==1,(x,s[i:j].count(x))
 s=s[:i]+s[i:j].replace(x,y,1)+s[j:]
a='func xdEncodeFramed('
b='// xdRecode serializes'
region(a,b,'copies := make([][]xdOp, len(frames))','''modeBits:=ma2051Mode.Load()
 wantCopies:=modeBits&1==0||o.lay!=nil
 var copies [][]xdOp
 if wantCopies{copies=make([][]xdOp,len(frames))}''')
region(a,b,'for _, op := range fops {','''if wantCopies{
   if modeBits&8!=0||modeBits&16!=0&&len(fops)>=8{
    n:=0;for _,op:=range fops{if op.base>=0{n++}}
    if n>0{copies[i]=make([]xdOp,0,n)}
   }
   for _, op := range fops {''')
region(a,b,'\t\tif modes[i]&xdModeResid != 0 {','\t\t}\n\t\tif modes[i]&xdModeResid != 0 {')
region(a,b,'h := append([]byte(xdMagic), ver)','''h:=append([]byte(xdMagic),ver)
 if modeBits&4!=0{
  nvar:=func(v uint64)int{return max(1,(bits.Len64(v)+6)/7)}
  need:=len(xdMagic)+1+nvar(uint64(len(target)))+len(sum)+1+nvar(uint64(len(frames)))
  for _,r:=range refs{need+=len(r.SHA)+nvar(uint64(r.Size))}
  for i,f:=range frames{need+=nvar(uint64(f.span))+1+nvar(uint64(len(payloads[i])))+len(payloads[i])}
  if need>=0{h=make([]byte,0,need);h=append(append(h,xdMagic...),ver)}
 }''')
a='func xdFramePayload('
b='// xdLZRCRecode is'
region(a,b,'if ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {','''var ops []xdOp
        if ma2051Mode.Load()&2==0 || demote{ops=xdDemote(f.ops,tgt,f.tpos)}
        if demote && ops != nil {''')
i=s.index('// xdFramePayload picks')
extra="""var ma2051Mode atomic.Int64

func ma2051NeedsDemote(ops []xdOp)bool{
 pb,pd:=-1,int64(0)
 for _,o:=range ops{
  if o.base<0{continue}
  d:=o.off-o.tpos
  if o.n<xdDemoteBelow && pb>=0 && (o.base!=pb||d!=pd){return true}
  pb,pd=o.base,d
 }
 return false
}

"""
p.write_text(s[:i]+extra+s[i:])
