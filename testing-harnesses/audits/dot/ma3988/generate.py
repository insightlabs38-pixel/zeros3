from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts) ([]byte, ncNumcoreDecStats, error) {
	s := ncNumcore_newSession(rv, opt.CacheBytes)'''
assert s.count(x)==1
s=s.replace(x,'''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off,n int64,rv ncNumcoreResolver,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){
    return o.ma3988Range(ctx,off,n,ncNumcore_newSession(rv,opt.CacheBytes),opt)
}
func (o *ncNumcoreObject) ma3988Range(ctx context.Context,off,n int64,s *ncNumcore_session,opt ncNumcoreDecOpts)([]byte,ncNumcoreDecStats,error){''')
x='type authZN7Body struct {'
assert s.count(x)==1
s=s.replace(x,x+'\n ma3988Cache *ncNumcoreWinCache\n')
i=s.index('func (b *authZN7Body) ReadAt(');j=s.index('// ---- planning and encoding',i)
p=s[i:j]
x='data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)'
assert p.count(x)==1
p=p.replace(x,'''var data []byte
        var stats ncNumcoreDecStats
        var err error
        var held int64
        if ma3988Mode.Load()==1 {
          q:=ncNumcore_newSession(b.res,b.opt.CacheBytes)
          if b.ma3988Cache==nil{b.ma3988Cache=q.cache}else{q.cache=b.ma3988Cache}
          data,stats,err=b.obj.ma3988Range(context.Background(),off,n,q,b.opt)
          held=q.cache.used
        }else{
          data,stats,err=b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)
        }
        if ma3988Watch!=nil {ma3988Watch(stats,held)}''')
b.write_text(s[:i]+p+s[j:])
