from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func xdDemote(')
j=s.index('// xdResidual is',i)
p=s[i:j]
old='var out []xdOp'
new='''var out []xdOp
    if ma4074Mode!=0{
        pb,pd:=-1,int64(0)
        first,count:=-1,0
        previousLiteral:=false
        for ix,op:=range ops{
            literal:=op.base<0
            if !literal{
                d:=op.off-op.tpos
                if op.n<xdDemoteBelow&&pb>=0&&(op.base!=pb||d!=pd){
                    literal=true
                    if first<0{first=ix}
                    if ma4074Mode==1{break}
                }else{
                    pb,pd=op.base,d
                }
            }
            if !literal||!previousLiteral{count++}
            previousLiteral=literal
        }
        if first<0{return nil}
        if ma4074Mode>=2{out=make([]xdOp,0,count)}
    }'''
assert p.count(old)==1
p=p.replace(old,new)
s=s[:i]+p+s[j:]
i=s.index('func xdFramePayload(')
p=s[i:]
old='if ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {'
new='''var ops []xdOp
        if demote||ma4074Mode!=3{ops=xdDemote(f.ops,tgt,f.tpos)}
        if demote && ops != nil {'''
assert p.count(old)==1
b.write_text(s[:i]+p.replace(old,new))
