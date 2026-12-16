from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func xdDemote(')
j=s.index('// xdResidual is',i)
p=s[i:j]
old='func xdDemote(ops []xdOp, tgt []byte, tpos int64) []xdOp {'
assert p.count(old)==1
p=p.replace(old,old+'''
    if ma4100Mode!=0{return ma4100LazyDemote(ops,tgt,tpos)}
''')
p+='''
func ma4100DemoteAppend(out []xdOp,o xdOp,tgt []byte,tpos int64)[]xdOp{
    if o.base<0{
        if k:=len(out);k>0&&out[k-1].base<0{
            out[k-1].n+=o.n
            o=out[k-1]
            out=out[:k-1]
        }
        o.lit=tgt[o.tpos-tpos:o.tpos-tpos+o.n]
    }
    return append(out,o)
}
func ma4100LazyDemote(ops []xdOp,tgt []byte,tpos int64)[]xdOp{
    var out []xdOp
    pb,pd:=-1,int64(0)
    for i,o:=range ops{
        if o.base>=0 {
            d:=o.off-o.tpos
            if o.n<xdDemoteBelow&&pb>=0&&(o.base!=pb||d!=pd){
                if out==nil{
                    reserve:=len(ops)
                    if ma4100Mode>=2{reserve=min(reserve,i+128)}
                    out=make([]xdOp,0,reserve)
                    for _,before:=range ops[:i]{out=ma4100DemoteAppend(out,before,tgt,tpos)}
                }
                o=xdOp{tpos:o.tpos,n:o.n,base:-1}
            }else{
                pb,pd=o.base,d
            }
        }
        if out!=nil{out=ma4100DemoteAppend(out,o,tgt,tpos)}
    }
    return out
}
'''
s=s[:i]+p+s[j:]
i=s.index('func xdFramePayload(')
p=s[i:]
old='if ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {'
assert p.count(old)==1
p=p.replace(old,'''var ops []xdOp
    if demote||ma4100Mode!=3{ops=xdDemote(f.ops,tgt,f.tpos)}
    if demote && ops != nil {''')
b.write_text(s[:i]+p)
