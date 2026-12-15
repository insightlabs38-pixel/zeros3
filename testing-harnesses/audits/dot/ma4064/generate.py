from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (o *ncNumcoreObject) ReadRange(')
j=s.index('// ncNumcoreDecodeTokens',i)
p=s[i:j]
def one(p,a,b):
    assert p.count(a)==1,a
    return p.replace(a,b)
p=one(p,'ncNumcore_newSession(rv,opt.CacheBytes),opt)','ncNumcore_newSession(rv,opt.CacheBytes),opt,nil)')
p=one(p,'s *ncNumcore_session,opt ncNumcoreDecOpts)', 's *ncNumcore_session,opt ncNumcoreDecOpts,out []byte)')
p=one(p,'out := make([]byte, n)','if out==nil{out=make([]byte,n)}else if int64(len(out))!=n{return nil,s.stats(o),ncNumcoreErrRange7}')
s=s[:i]+p+s[j:]
i=s.index('func (b *authZN7Body) ReadAt(')
j=s.index('// ---- planning and encoding',i)
p=s[i:j]
p=one(p,'b.obj.readRangeSession(context.Background(),off,n,q,b.opt)',
        'b.obj.readRangeSession(context.Background(),off,n,q,b.opt,p[:n])')
p=one(p,'b.obj.ReadRange(context.Background(),off,n,b.res,b.opt)',
        'b.obj.readRangeSession(context.Background(),off,n,ncNumcore_newSession(b.res,b.opt.CacheBytes),b.opt,p[:n])')
p=one(p,'copied := copy(p, data)','copied := len(data)')
b.write_text(s[:i]+p+s[j:])
