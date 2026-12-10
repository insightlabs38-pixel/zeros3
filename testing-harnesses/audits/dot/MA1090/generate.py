from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1079/src/zeros3.go').read_text()
a=s.index('type repPQcutter struct {')
b=s.index('// Node fan-out',a)
q=s[a:b]
q=q.replace('type repPQcutter struct {','type repPQcutter struct {\n reciprocal uint64',1)
o='''	return c
}'''
assert q.count(o)==1
q=q.replace(o,'''    if c.modeAudit&4!=0&&c.p<=uint64(^uint32(0)){
        c.reciprocal=^uint64(0)/c.p+1
    }
    return c
}''',1)
o='''	if c.inv != 0 {'''
n='''    if c.modeAudit&4!=0&&c.p<=uint64(^uint32(0)){
        for _, b:=range rec{
            c.h=c.h<<1+repPQgear[b]
            pos++
            if pos>=c.min&&uint64(uint32(c.h>>32))*c.reciprocal<=c.reciprocal-1{pending=true}
        }
    }else '''+o.lstrip()
assert q.count(o)==1
q=q.replace(o,n,1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
