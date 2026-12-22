import os,sys,zlib,collections,lzma
root=sys.argv[1]; tot=collections.Counter(); 
def dz(b): return len(zlib.compress(b,1)[2:-4]) if b else 0
def dz6(b): return len(zlib.compress(b,6)[2:-4]) if b else 0
def uv(x):
    o=bytearray()
    while x>127: o.append(x&127|128); x>>=7
    o.append(x); return o
def zz(x): return uv((x<<1)^(x>>63) if x<0 else x<<1)
class R:
    def __init__(s,b): s.b=b; s.p=0
    def u(s):
        x=sh=0
        while True:
            c=s.b[s.p]; s.p+=1; x|=(c&127)<<sh; sh+=7
            if c<128: return x
    def i(s): u=s.u(); return (u>>1)^-(u&1)
    def raw(s,n): r=s.b[s.p:s.p+n]; s.p+=n; return r
for f in os.listdir(root):
    if f[0]!='P': continue
    b=open(os.path.join(root,f),'rb').read(); raw=zlib.decompress(b[41:-4],-15); r=R(raw); tot['file']+=len(b); tot['raw']+=len(raw); tot['z6']+=dz6(raw); tot['xz']+=len(lzma.compress(raw))
    out=[]; cols=collections.defaultdict(bytearray); shas=bytearray()
    for _ in range(r.u()):
        r.raw(r.u()); r.u(); r.raw(3); shas+=r.raw(32); n=r.u(); shas+=r.raw(32*n); r.raw(1); n=r.u(); r.raw(32*n)
        n=r.u(); tot['pieces']+=n
        for _ in range(n): shas+=r.raw(32); cols['pl']+=zz(r.i()); cols['pp']+=zz(r.i())
        for _ in range(r.u()): cols['h']+=uv(r.u())
        n=r.u(); tot['units']+=n
        for _ in range(n):
            for k in 'abc': cols['u'+k]+=zz(r.i())
            cols['ud']+=uv(r.u())
        for w in 'cd':
            n=r.u(); tot[w+'n']+=n; pb=-1; ln=0
            ends={}
            for _ in range(n):
                g=r.i(); l=r.i(); o=r.i(); ba=r.u()
                cols[w+'gap']+=zz(g); cols[w+'len']+=zz(l); cols[w+'off']+=zz(o); cols[w+'b']+=uv(ba)
                cols[w+'nz']+=b'' if o==0 else b'\1'
        for _ in range(r.u()): cols['dn']+=zz(r.i())
    assert r.p==len(raw)
    tot['shas']+=len(shas)
    for k,v in cols.items():
        tot['col1 '+k]+=dz(v); tot['col1']+=dz(v); tot['col6']+=dz6(v); tot['x '+k]+=len(v)
for k,v in tot.most_common(): print(k,v)
