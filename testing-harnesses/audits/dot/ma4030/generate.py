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
    return o.readRangeInto(ctx,off,n,rv,opt,nil)
}
// readRangeInto accepts an optional exact-size owned destination. Its caller
// must not expose the destination on error; some verified spans may be filled.
func (o *ncNumcoreObject) readRangeInto(ctx context.Context, off, n int64, rv ncNumcoreResolver, opt ncNumcoreDecOpts, out []byte) ([]byte, ncNumcoreDecStats, error) {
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
p=p.replace(x,'data, _, err := b.obj.readRangeInto(context.Background(), off, n, b.res, b.opt, p[:n])')
x='copied := copy(p, data)'
assert p.count(x)==1
p=p.replace(x,'copied := len(data)')
b.write_text(s[:i]+p+s[j:])
