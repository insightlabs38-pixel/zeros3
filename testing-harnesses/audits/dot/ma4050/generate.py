from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (o *ncNumcoreObject) ReadRange(')
j=s.index('// ncNumcoreDecodeTokens',i)
p=s[i:j]
start='''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts) ([]byte, ncNumcoreDecStats, error) {
	s := ncNumcore_newSession(rv, opt.CacheBytes)'''
assert p.startswith(start)
p=p.replace(start,'''func (o *ncNumcoreObject) ReadRange(ctx context.Context,off,n int64,rv ncNumcoreResolver,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){
    return o.ma4050Range(ctx,off,n,ncNumcore_newSession(rv,opt.CacheBytes),opt,nil)
}
func (o *ncNumcoreObject) ma4050Range(ctx context.Context,off,n int64,s *ncNumcore_session,opt ncNumcoreDecOpts,out []byte)([]byte,ncNumcoreDecStats,error){''',1)
x='out := make([]byte, n)'
assert p.count(x)==1
p=p.replace(x,'if out==nil{out=make([]byte,n)}else if int64(len(out))!=n{return nil,s.stats(o),ncNumcoreErrRange7}')
s=s[:i]+p+s[j:]
x='type authZN7Body struct {'
assert s.count(x)==1
s=s.replace(x,x+'''
    ma4050Wide bool
    ma4050Cache *ncNumcoreWinCache
''')
x='''if zn, ok := body.(*authZN7Body); ok && !whole {
		zn.directRange = true
	}'''
assert s.count(x)==1
s=s.replace(x,'''if zn, ok := body.(*authZN7Body); ok && !whole {
		zn.directRange = true
        zn.ma4050Wide = rng.end-rng.start+1 > authReadPiece
	}''')
i=s.index('func (b *authZN7Body) ReadAt(')
j=s.index('// ---- planning and encoding',i)
p=s[i:j]
x='data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)'
assert p.count(x)==1
p=p.replace(x,'''mode:=ma4050Mode.Load()
        carry:=mode&1!=0&&b.ma4050Wide
        q:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
        var dst []byte
        if mode&2!=0{dst=p[:n]}
        if carry{
           if b.ma4050Cache==nil{b.ma4050Cache=q.cache}else{q.cache=b.ma4050Cache}
        }
        data,stat,err:=b.obj.ma4050Range(context.Background(),off,n,q,b.opt,dst)
        var held,within int64
        if carry {
            within=q.cache.used
            q.cache.ma4050Trim(256<<10)
            held=q.cache.used
        }
        if ma4050Watch!=nil{ma4050Watch(stat,held,within)}''')
x='copied := copy(p, data)'
assert p.count(x)==1
p=p.replace(x,'copied:=len(data);if dst==nil{copied=copy(p,data)}')
s=s[:i]+p+s[j:]
x='// session is one decode context: resolver, bounded window cache, opened dependencies.'
assert s.count(x)==1
s=s.replace(x,'''func (c *ncNumcoreWinCache) ma4050Trim(max int64) {
    c.mu.Lock()
    defer c.mu.Unlock()
    for c.used>max {
      tail:=c.ll.Back()
      e:=tail.Value.(*ncNumcore_winEnt)
      c.ll.Remove(tail)
      delete(c.m,e.key)
      c.used-=int64(len(e.data))
    }
}

'''+x)
b.write_text(s)
