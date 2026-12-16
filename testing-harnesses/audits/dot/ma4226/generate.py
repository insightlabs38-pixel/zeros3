from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(p,x,y):
    assert p.count(x)==1,(x,p.count(x))
    return p.replace(x,y)
def part(x,y,f):
    global s
    i=s.index(x);j=s.index(y,i+len(x));s=s[:i]+f(s[i:j])+s[j:]
part('func (o *ncNumcoreObject) ReadRange(', '// ncNumcoreDecodeTokens',lambda p:one(one(p,
's := ncNumcore_newSession(rv, opt.CacheBytes)',
'''return o.ma4226ReadRange(ctx,off,n,ncNumcore_newSession(rv,opt.CacheBytes),opt.Workers)
}
func (o *ncNumcoreObject) ma4226ReadRange(ctx context.Context,off,n int64,s *ncNumcore_session,workers int)([]byte,ncNumcoreDecStats,error){'''),
'ncNumcore_runJobs(ctx, jobs, opt.Workers)','ncNumcore_runJobs(ctx, jobs, workers)'))
part('type authZN7Body struct {', 'func (c *authCtx) newZN7',lambda p:one(p,'directRange bool','''directRange bool
    ma4226Win *ncNumcoreWinCache
    ma4226Until int64'''))
part('func (b *authZN7Body) ReadAt(', '// ---- planning and encoding',lambda p:one(one(p,
'b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)',
'b.ma4226Range(off,n)'),
'b.obj.ReadRange(context.Background(), lo, readN, b.res, b.opt)',
'b.ma4226Range(lo,readN)')+'''
// Only the verified window LRU is optionally retained; fresh open/base,
// gap and aux state is used for every call. No extra lifetime crosses a body.
func (b *authZN7Body) ma4226Range(off,n int64)([]byte,ncNumcoreDecStats,error){
    mode:=ma4226Mode.Load()
    if mode==0{return b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)}
    s:=ncNumcore_newSession(b.res,1<<20)
    if mode==2 && b.ma4226Win!=nil && b.ma4226Until==off { s.cache=b.ma4226Win }
    p,st,e:=b.obj.ma4226ReadRange(context.Background(),off,n,s,b.opt.Workers)
    if e==nil && mode==2 {
        b.ma4226Win,b.ma4226Until=s.cache,off+n
        ma4226Observe(s.cache.used)
    }else{b.ma4226Win,b.ma4226Until=nil,0}
    return p,st,e
}
''')
b.write_text(s)
