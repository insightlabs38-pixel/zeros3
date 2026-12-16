#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
limit=int(sys.argv[3])
assert limit in (1<<17,1<<18)
s=src.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one("carry       ncNumcore_winEnt","carry       ncNumcoreCarrySuffix")
one("ncNumcore_newSession(rv, opt.CacheBytes), opt.Workers)",
    "ncNumcore_newSession(rv,opt.CacheBytes),opt.Workers,nil)")
one("func (o *ncNumcoreObject) readRangeSession(ctx context.Context, off, n int64, s *ncNumcore_session, workers int)",
'''type ncNumcoreCarrySuffix struct {
    key ncNumcore_winKey
    first int64
    data []byte
}
func (o *ncNumcoreObject) readRangeSession(ctx context.Context, off,n int64,s *ncNumcore_session,workers int,tail *ncNumcoreCarrySuffix)''')
one("win, err := s.window(ctx, o, 0, ti, int64(k))",
'''if tail!=nil && tail.key==(ncNumcore_winKey{o.FileSHA,ti,int64(k)}) &&
    a>=tail.first && b-tail.first<=int64(len(tail.data)) {
        return tail.data[a-tail.first:b-tail.first],nil
    }
    win,err:=s.window(ctx,o,0,ti,int64(k))''')
i=s.index("func (b *authZN7Body) readRangeVerified(")
j=s.index("// ---- planning and encoding",i)
s=s[:i]+'''func (b *authZN7Body) readRangeVerified(off,n int64)([]byte,ncNumcoreDecStats,error){
    prev,at:=b.carry,b.carryAt
    b.carry,b.carryAt=ncNumcoreCarrySuffix{},0
    adjacent:=at==off && len(prev.data)>0
    if n<256<<10 && !adjacent {return b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)}
    s:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
    var carry *ncNumcoreCarrySuffix
    if adjacent {carry=&prev}
    data,st,err:=b.obj.readRangeSession(context.Background(),off,n,s,b.opt.Workers,carry)
    if err!=nil || n<256<<10 {return data,st,err}
    end:=off+n
    if end>=b.obj.FileLen {return data,st,nil}
    ti:=sort.Search(len(b.obj.T),func(i int)bool{return b.obj.T[i].Off+b.obj.T[i].Len>end})
    if ti==len(b.obj.T) {return data,st,nil}
    t:=&b.obj.T[ti]
    delta,w:=end-t.Off,t.Win*int64(t.unit())
    if delta<=0 || w<=0 || delta%w==0 || delta/w>=int64(len(t.W)) {return data,st,nil}
    key:=ncNumcore_winKey{b.obj.FileSHA,ti,delta/w}
    if e:=s.cache.m[key];e!=nil{
        win:=e.Value.(*ncNumcore_winEnt).data
        cut:=delta%w
        if remaining:=int64(len(win))-cut;remaining>0 && remaining<=_LIMIT_ {
            // Detach from the full decoded backing buffer. The caller will
            // see only these already-verified bytes and never the omitted prefix.
            b.carry,b.carryAt=ncNumcoreCarrySuffix{key,cut,bytes.Clone(win[cut:])},end
        }
    }
    return data,st,nil
}

'''.replace("_LIMIT_",str(limit))+s[j:]
dst.write_text(s)
