from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts) ([]byte, ncNumcoreDecStats, error) {
	s := ncNumcore_newSession(rv, opt.CacheBytes)'''
assert s.count(x)==1
s=s.replace(x,'''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off,n int64,rv ncNumcoreResolver,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){
    return o.ma4016Range(ctx,off,n,ncNumcore_newSession(rv,opt.CacheBytes),opt)
}
func (o *ncNumcoreObject) ma4016Range(ctx context.Context,off,n int64,s *ncNumcore_session,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){''')
x='type authZN7Body struct {'
assert s.count(x)==1
s=s.replace(x,x+'\n ma4016Cache *ncNumcoreWinCache\n')
i=s.index('func (b *authZN7Body) ReadAt(');j=s.index('// ---- planning and encoding',i)
p=s[i:j]
x='data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)'
assert p.count(x)==1
p=p.replace(x,'''var data []byte
        var stats ncNumcoreDecStats
        var err error
        var held,within int64
        if mode:=ma4016Mode.Load();mode>0 {
          q:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
          if b.ma4016Cache==nil{b.ma4016Cache=q.cache}else{q.cache=b.ma4016Cache}
          data,stats,err=b.obj.ma4016Range(context.Background(),off,n,q,b.opt)
          within=q.cache.used
          switch mode{case 2:q.cache.ma4016Trim(128<<10);case 3:q.cache.ma4016Trim(256<<10);case 4:q.cache.ma4016Trim(512<<10)}
          held=q.cache.used
        }else{
          data,stats,err=b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)
        }
        if ma4016Watch!=nil {ma4016Watch(stats,held,within)}''')
s=s[:i]+p+s[j:]

anchor='// session is one decode context: resolver, bounded window cache, opened dependencies.'
assert s.count(anchor)==1
s=s.replace(anchor,'''func(c *ncNumcoreWinCache) ma4016Trim(max int64){
    c.mu.Lock()
    defer c.mu.Unlock()
    for c.used>max{
      tail:=c.ll.Back()
      e:=tail.Value.(*ncNumcore_winEnt)
      c.ll.Remove(tail)
      delete(c.m,e.key)
      c.used-=int64(len(e.data))
    }
}

'''+anchor)

b.write_text(s)
