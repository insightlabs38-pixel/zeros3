from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:])
s=src.read_text()
def one(p,a,b):
    assert p.count(a)==1,(a,p.count(a))
    return p.replace(a,b)
def part(a,b,fn):
    global s
    i=s.index(a);j=s.index(b,i+len(a));s=s[:i]+fn(s[i:j])+s[j:]
part('func (s *ncNumcore_session) source(', 'type ncNumcore_countingRaw struct',lambda p:one(p,'ncNumcore_countingRaw{ncNumcoreRawSource{st.Raw, st.Lay}, s}','ncNumcore_countingRaw{ncNumcoreRawSource{st.Raw, st.Lay}, s, id}'))
part('type ncNumcore_countingRaw struct','func (s *ncNumcore_session) imatrix',lambda p:one(one(p,'s   *ncNumcore_session','s   *ncNumcore_session\n auditID ncNumcoreID'),'return c.raw.ReadTensor(ctx, ti, off, dst)','''err:=c.raw.ReadTensor(ctx, ti, off, dst)
    if err==nil{ma4212Record(ma4212Event{c.auditID,c.raw.L.T[ti].Off+off,int64(len(dst)),false})}
    return err'''))
part('func (b *authZN7Body) ReadAt(', '// ---- planning and encoding',lambda p:one(one(p,
'data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)',
'''data, _, err := b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)
        if err==nil{ma4212Record(ma4212Event{b.obj.FileSHA,off,n,true})}'''),
'data, _, err := b.obj.ReadRange(context.Background(), lo, min(int64(authZN7ReadChunk), b.rec.Size-lo), b.res, b.opt)',
'''readN:=min(int64(authZN7ReadChunk),b.rec.Size-lo)
            data, _, err := b.obj.ReadRange(context.Background(), lo, readN, b.res, b.opt)
            if err==nil{ma4212Record(ma4212Event{b.obj.FileSHA,lo,readN,true})}'''))
out.write_text(s)
