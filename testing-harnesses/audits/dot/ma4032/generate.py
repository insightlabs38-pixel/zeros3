from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
x='''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts) ([]byte, ncNumcoreDecStats, error) {
	s := ncNumcore_newSession(rv, opt.CacheBytes)'''
assert s.count(x)==1
s=s.replace(x,'''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off,n int64,rv ncNumcoreResolver,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){
    return o.readRangeSession(ctx,off,n,ncNumcore_newSession(rv,opt.CacheBytes),opt)
}
func (o *ncNumcoreObject) readRangeSession(ctx context.Context,off,n int64,s *ncNumcore_session,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){''')
x='type authZN7Body struct {'
assert s.count(x)==1
s=s.replace(x,x+'''
    retainRangeWindows bool
    rangeWindows *ncNumcoreWinCache
''')
x='''if zn, ok := body.(*authZN7Body); ok && !whole {
		zn.directRange = true
	}'''
assert s.count(x)==1
s=s.replace(x,'''if zn, ok := body.(*authZN7Body); ok && !whole {
		zn.directRange = true
        zn.retainRangeWindows = rng.end-rng.start+1 > authReadPiece
	}''')
i=s.index('func (b *authZN7Body) ReadAt(')
j=s.index('// ---- planning and encoding',i)
p=s[i:j]
x='data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)'
assert p.count(x)==1
p=p.replace(x,'''var data []byte
        var err error
        if b.retainRangeWindows {
           q:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
           if b.rangeWindows==nil{b.rangeWindows=q.cache}else{q.cache=b.rangeWindows}
           data,_,err=b.obj.readRangeSession(context.Background(),off,n,q,b.opt)
           q.cache.trimDecoded(authZN7CarryBytes)
        }else{
           data,_,err=b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)
        }''')
s=s[:i]+p+s[j:]
x='// session is one decode context: resolver, bounded window cache, opened dependencies.'
assert s.count(x)==1
s=s.replace(x,'''// authZN7CarryBytes bounds authenticated decode data kept between HTTP pieces.
const authZN7CarryBytes int64 = 256 << 10

func (c *ncNumcoreWinCache) trimDecoded(max int64) {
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
