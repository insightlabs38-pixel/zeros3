#!/usr/bin/env python3
from pathlib import Path
import sys
source, target=map(Path,sys.argv[1:])
s=source.read_text()
def section(a,b,change):
    global s
    i=s.index(a);j=s.index(b,i+len(a));s=s[:i]+change(s[i:j])+s[j:]
def one(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
def session(s):
    s=one(s,"s := ncNumcore_newSession(rv, opt.CacheBytes)",'''return o.readRangeSession(ctx,off,n,ncNumcore_newSession(rv,opt.CacheBytes),opt.Workers)
}
func (o *ncNumcoreObject) readRangeSession(ctx context.Context,off,n int64,s *ncNumcore_session,workers int)([]byte,ncNumcoreDecStats,error){''')
    return one(s,"ncNumcore_runJobs(ctx, jobs, opt.Workers)","ncNumcore_runJobs(ctx, jobs, workers)")
section("func (o *ncNumcoreObject) ReadRange(", "// ncNumcoreDecodeTokens", session)
section("type authZN7Body struct {","func (c *authCtx) newZN7",lambda s:one(s,"directRange bool",'''directRange bool
    carryAt int64
    carry ncNumcore_winEnt'''))
def splice(s):
    s=one(s,"b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)","b.readRangeVerified(off,n)")
    s=one(s,"b.obj.ReadRange(context.Background(), lo, min(int64(authZN7ReadChunk), b.rec.Size-lo), b.res, b.opt)",
          "b.readRangeVerified(lo,min(int64(authZN7ReadChunk),b.rec.Size-lo))")
    return s+'''
// Caller holds the body mutex. The carry is one verified target window,
// scoped to the adjacent internal read of this authority body only.
func (b *authZN7Body) readRangeVerified(off,n int64)([]byte,ncNumcoreDecStats,error){
    prev,at:=b.carry,b.carryAt
    b.carry,b.carryAt=ncNumcore_winEnt{},0
    moved:=at==off && len(prev.data)>0
    if n<256<<10 && !moved {
        return b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)
    }
    s:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
    if moved && int64(len(prev.data))<=s.cache.max {
        // This session is exclusively owned until readRangeSession starts its jobs.
        s.cache.m[prev.key]=s.cache.ll.PushFront(&ncNumcore_winEnt{prev.key,prev.data})
        s.cache.used=int64(len(prev.data))
    }
    data,st,err:=b.obj.readRangeSession(context.Background(),off,n,s,b.opt.Workers)
    if err!=nil || n<256<<10 {return data,st,err}
    end:=off+n
    if end>=b.obj.FileLen {return data,st,nil}
    ti:=sort.Search(len(b.obj.T),func(i int)bool{return b.obj.T[i].Off+b.obj.T[i].Len>end})
    if ti==len(b.obj.T) {return data,st,nil}
    t:=&b.obj.T[ti]
    delta,w:=end-t.Off,t.Win*int64(t.unit())
    if delta<=0 || w<=0 || delta%w==0 || delta/w>=int64(len(t.W)) {return data,st,nil}
    key:=ncNumcore_winKey{b.obj.FileSHA,ti,delta/w}
    // readRangeSession joins all decoder jobs before exposing cached output.
    if e:=s.cache.m[key];e!=nil{
        d:=e.Value.(*ncNumcore_winEnt).data
        if len(d)>0 && len(d)<=256<<10 {b.carry,b.carryAt=ncNumcore_winEnt{key,d},end}
    }
    return data,st,nil
}
'''
section("func (b *authZN7Body) ReadAt(", "// ---- planning and encoding",splice)
target.write_text(s)
