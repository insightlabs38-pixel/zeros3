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
p=p.replace(start,'''func (o *ncNumcoreObject) ReadRange(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts) ([]byte, ncNumcoreDecStats, error) {
    return o.ma4014RangeInto(ctx,off,n,rv,opt,nil)
}
func (o *ncNumcoreObject) ma4014RangeInto(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts, out []byte) ([]byte, ncNumcoreDecStats, error) {
    s := ncNumcore_newSession(rv, opt.CacheBytes)''',1)
x='out := make([]byte, n)'
assert p.count(x)==1
p=p.replace(x,'if out == nil {out=make([]byte,n)} else if int64(len(out))!=n {return nil,s.stats(o),ncNumcoreErrRange7}')
s=s[:i]+p+s[j:]
i=s.index('func (b *authZN7Body) ReadAt(')
j=s.index('// ---- planning and encoding',i)
p=s[i:j]
x='data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)'
assert p.count(x)==1
p=p.replace(x,'''var data []byte
        var stat ncNumcoreDecStats
        var err error
        direct:=ma4014Mode.Load()==1
        if direct{
          data,stat,err=b.obj.ma4014RangeInto(context.Background(),off,n,b.res,b.opt,p[:n])
        }else{
          data,stat,err=b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)
        }
        if ma4014Watch!=nil{ma4014Watch(stat,n)}''')
x='copied := copy(p, data)'
assert p.count(x)==1
p=p.replace(x,'''copied:=len(data)
        if !direct {copied=copy(p,data)}''')
b.write_text(s[:i]+p+s[j:])
