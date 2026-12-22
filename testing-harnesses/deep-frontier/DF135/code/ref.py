import sys,struct,zlib,lzma,time
import zstandard as Z, brotli
from multiprocessing import Pool
def load(p):
    b=memoryview(open(p,'rb').read());i=0;o=[]
    while i<len(b):
        kind,mode,kl=b[i],b[i+1],struct.unpack_from('<H',b,i+2)[0];i+=4
        key=bytes(b[i:i+kl]).decode();i+=kl
        st,sp,dl=struct.unpack_from('<III',b,i);i+=12
        i+=dl;pl=struct.unpack_from('<I',b,i)[0];i+=4
        o.append((chr(kind),mode,key,st,bytes(b[i:i+pl])));i+=pl
    return o
filt=[{"id":lzma.FILTER_LZMA2,"preset":9|lzma.PRESET_EXTREME,"lc":3,"lp":0,"pb":2}]
def one(r):
    k,m,key,st,p=r
    n=len(p)
    if n==0:return None
    a=[n,st]
    for f in (lambda:zlib.compress(p,9),lambda:Z.ZstdCompressor(level=3,write_checksum=0).compress(p),lambda:Z.ZstdCompressor(level=19,write_checksum=0).compress(p),lambda:brotli.compress(p,quality=5,lgwin=22),lambda:brotli.compress(p,quality=9,lgwin=22),lambda:brotli.compress(p,quality=11,lgwin=22),lambda:lzma.compress(p,lzma.FORMAT_RAW,filters=filt)):
        z=f();a.append(min(len(z),n))
    fam=key.split('/')[1] if k!='C' else 'chunks-codec%d'%m
    return (k if k=='C' else 'P')+' '+fam,a
if __name__=='__main__':
    rs=load(sys.argv[1]);step=int(sys.argv[2])
    P=[r for r in rs if r[0]!='C'][::step];C=[r for r in rs if r[0]=='C'][::step]
    d={}
    with Pool(4) as p:
        for x in p.imap_unordered(one,P+C,chunksize=8):
            if not x:continue
            for k in (x[0],x[0][:1]+' ALL'):
                a=d.setdefault(k,[0]*9)
                for i,v in enumerate(x[1]):a[i]+=v
    print('%-24s'%'KB',*('%8s'%s for s in 'plain stored zlib9 zstd3 zstd19 br5 br9 br11 lzma'.split()))
    for k in sorted(d):print('%-24s'%k,*('%8d'%(v//1000) for v in d[k]))
