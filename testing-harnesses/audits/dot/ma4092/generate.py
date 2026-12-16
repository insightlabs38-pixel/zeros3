from pathlib import Path
import re
import sys
origin,changed,stocktests=map(Path,sys.argv[1:])
s=origin.read_text()
subs={name:"ma4092Stock"+name[2:] for name in ("xdEncodeFramed","xdFramePayload","xdResidProgram")}
stocktests.write_text("package main\n\nimport (\"encoding/binary\";\"slices\")\n\n"+"\n".join(
    re.sub(r"\b("+"|".join(subs)+r")\b",lambda m:subs[m[0]],re.search(r"(?ms)^func "+name+r"\(.*?^}\n",s)[0])
    for name in subs))
i=s.index('func xdEncodeFramed(')
j=s.index('// xdRecode',i)
p=s[i:j]
def replace(old,new):
    global p
    assert p.count(old)==1,old
    p=p.replace(old,new)
replace('for _, p := range payloads {\n\t\th = append(h, p...)\n\t}',
'''available,total:=math.MaxInt-len(h),0
    for _,p:=range payloads{
        if len(p)>available-total{return nil,nil,nil,errDelta}
        total+=len(p)
    }
    h=slices.Grow(h,total)
    for _,p:=range payloads{h=append(h,p...)}''')
s=s[:i]+p+s[j:]
i=s.index('func xdResidProgram(')
j=s.index('// xdDemoteBelow',i)
p=s[i:j]
replace('var head, lits, res []byte','''var head []byte
    var resSize,litSize int''')
replace('lits = append(lits, op.lit...)','litSize+=len(op.lit)')
replace('res = append(res, op.res...)','resSize+=len(op.res)')
replace('''p := binary.AppendUvarint(nil, uint64(len(res)))
	p = append(p, res...)
	p = binary.AppendUvarint(p, uint64(len(lits)))
	return append(append(p, lits...), head...), ops''','''// Size both disjoint data lanes before writing the unchanged wire.
    var resPrefix,litPrefix [binary.MaxVarintLen64]byte
    rn:=binary.PutUvarint(resPrefix[:],uint64(resSize))
    ln:=binary.PutUvarint(litPrefix[:],uint64(litSize))
    p:=make([]byte,0,rn+resSize+ln+litSize+len(head))
    p=append(p,resPrefix[:rn]...)
    for _,op:=range ops{
        if op.base>=0&&op.res!=nil{p=append(p,op.res...)}
    }
    p=append(p,litPrefix[:ln]...)
    for _,op:=range ops{
        if op.base<0{p=append(p,op.lit...)}
    }
    return append(p,head...),ops''')
changed.write_text(s[:i]+p+s[j:])
