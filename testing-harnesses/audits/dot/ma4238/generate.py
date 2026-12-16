#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one("ma4226Until int64","""ma4226Until int64
    ma4238Carry ncNumcore_winEnt
    ma4238Until int64""")
one("mode := ma4226Mode.Load()","""mode := ma4226Mode.Load()
    if mode==3 { return b.ma4238Range(off,n) }""")
i=s.index("// ---- planning and encoding",s.index("func (b *authZN7Body) ma4226Range"))
s=s[:i]+'''// The candidate is always scoped to one authority body and one endpoint.
func (b *authZN7Body) ma4238Range(off,n int64)([]byte,ncNumcoreDecStats,error){
    s:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
    prev, until:=b.ma4238Carry,b.ma4238Until
    b.ma4238Carry,b.ma4238Until=ncNumcore_winEnt{},0
    if until==off && len(prev.data)>0 && int64(len(prev.data))<=s.cache.max {
        s.cache.ll.PushFront(&ncNumcore_winEnt{prev.key,prev.data})
        s.cache.m[prev.key]=s.cache.ll.Front()
        s.cache.used=int64(len(prev.data))
    }
    p,st,e:=b.obj.ma4226ReadRange(context.Background(),off,n,s,b.opt.Workers)
    if e!=nil || n<=0 { return p,st,e }
    end:=off+n
    key,ok:=b.obj.ma4238Boundary(end)
    if ok {
        // All workers finished before this lookup. Only immutable, authenticated bytes are kept.
        if entry:=s.cache.m[key];entry!=nil{
            d:=entry.Value.(*ncNumcore_winEnt).data
            if len(d)>0 && len(d)<=256<<10 {
                b.ma4238Carry,b.ma4238Until=ncNumcore_winEnt{key,d},end
                ma4226Observe(int64(len(d)))
            }
        }
    }
    return p,st,e
}

func (o *ncNumcoreObject) ma4238Boundary(end int64)(ncNumcore_winKey,bool){
    if end<=0 || end>=o.FileLen {return ncNumcore_winKey{},false}
    ti:=sort.Search(len(o.T),func(i int)bool{return o.T[i].Off+o.T[i].Len>end})
    if ti==len(o.T) {return ncNumcore_winKey{},false}
    t:=&o.T[ti]
    delta,wb:=end-t.Off,t.Win*int64(t.unit())
    if delta<=0 || wb<=0 || delta%wb==0 {return ncNumcore_winKey{},false}
    k:=delta/wb
    if k>=int64(len(t.W)) {return ncNumcore_winKey{},false}
    return ncNumcore_winKey{o.FileSHA,ti,k},true
}

'''+s[i:]
dst.write_text(s)
