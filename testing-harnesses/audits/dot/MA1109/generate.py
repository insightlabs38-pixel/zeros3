from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1107/src/zeros3.go').read_text().replace('ma1107','ma1109')
o='cost := 4*size + 256 // parsed members are several times their wire size'
assert s.count(o)==1
n=o+'''
    if ma1109Mode.Load()==3&&rep.Kind==repKindParquet {
        physical:=int64(reflect.TypeOf(repObject{}).Size())+int64(cap(rep.Recipe))
        physical+=int64(cap(rep.Members))*int64(reflect.TypeOf(repMember{}).Size())
        physical+=int64(cap(rep.Indexes))*int64(reflect.TypeOf(repIndex{}).Size())
        for i:=range rep.Members{physical+=int64(cap(rep.Members[i].Frame.Prefix))}
        cost=physical+max(physical/8,4096)
    }'''
s=s.replace(o,n,1)
a=s.index('func (c *repReadCache) getRep(')
b=s.index('func (c *repReadCache) putRep(',a)
q=s[a:b]
assert q.count('c.hits.Add(1)')==1 and q.count('c.misses.Add(1)')==1
q=q.replace('c.hits.Add(1)','c.hits.Add(1);ma1109WrapHit.Add(1)',1).replace('c.misses.Add(1)','c.misses.Add(1);ma1109WrapMiss.Add(1)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
