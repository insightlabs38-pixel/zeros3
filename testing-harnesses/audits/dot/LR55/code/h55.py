"""Bounded metadata assay: exact original header bytes, not a production format."""
import argparse, collections, ctypes as C, pathlib, os, random, statistics, struct, time, zlib
import zstandard as Z

U16=struct.Struct('<H'); U32=struct.Struct('<I'); U64=struct.Struct('<Q')
HEADER=struct.Struct('<4sIIII')
RAW,Z3,Z9,DICT,FRONT,SHARED,FSST,ADAPT,EXTERNAL,PG8,PG32,PG128,FSSTPOINT,RAWPOINT,DICTZ,FRONTZ,HOT=range(17)
PAGED={PG8:8,PG32:32,PG128:128,HOT:8}
NAMES=['raw','zstd3','zstd9','whole-dict','front8','shared-dict','fsst','adaptive','trained-zstd3','paged8','paged32','paged128','fsst-point','raw-point','dict-zstd','front-zstd','hot-inline']
CODES=(RAW,Z3,Z9,DICT,FRONT,SHARED,FSST,ADAPT,PG8,PG32,PG128,FSSTPOINT,RAWPOINT,DICTZ,FRONTZ,HOT)
zc={m:Z.ZstdCompressor(level=m) for m in (3,9)}
zd=Z.ZstdDecompressor()
MAX=16<<20

def v(n):
    out=bytearray()
    while n>=128: out.append(128|(n&127)); n>>=7
    out.append(n)
    return bytes(out)

def uv(b,i):
    x,j=0,i
    while i<len(b) and i-j<5:
        t=b[i];i+=1;x|=(t&127)<<((i-j-1)*7)
        if t<128:return x,i
    raise ValueError('length')

def seq(p):
    b=p.read_bytes()
    n=U32.unpack_from(b)[0];p=4;out=[]
    for _ in range(n):
        k=U32.unpack_from(b,p)[0];p+=4
        if not k or p+k>len(b):raise ValueError('original length')
        out.append(b[p:p+k]);p+=k
    assert p==len(b)
    return out

def strs(xs):
    return b''.join(v(len(x))+x for x in xs)

def readstr(b,p):
    k,p=uv(b,p)
    if p+k>len(b): raise ValueError('string ends early')
    return b[p:p+k],p+k

def arr(b,n,p=0):
    out=[]
    for _ in range(n):
        a,p=readstr(b,p);out.append(a)
    return out,p

def s_at(b,j,p=0):
    while j>0:
        k,p=uv(b,p);p+=k;j-=1
    return readstr(b,p)[0]

def bw(n):return (n-1).bit_length() if n>0 else 0

def pbits(xs,w):
    acc,k=0,0; out=bytearray()
    for x in xs:
        acc|=x<<k;k+=w
        while k>=8:
            out.append(acc&255);acc>>=8;k-=8
    if k:out.append(acc&255)
    return bytes(out)

def frombits(b,w,j):
    off=j*w;k=off&7;i=off>>3
    return (int.from_bytes(b[i:i+(w+k+7)//8],'little')>>k)&((1<<w)-1)

def prefix(a,b):
    i=0
    for x,y in zip(a,b):
        if x!=y: break
        i+=1
    return i

def table(xs,front=False):
    dd=list(dict.fromkeys(xs))
    if front:dd.sort()
    ids={q:i for i,q in enumerate(dd)}
    ref=pbits((ids[q] for q in xs),bw(len(dd)))
    if not front:
        return v(len(dd))+strs(dd)+ref
    offsets=[];data=bytearray()
    for i,q in enumerate(dd):
        if i%8==0:
            offsets.append(len(data));data+=v(len(q))+q
        else:
            p=prefix(dd[i-1],q)
            data+=v(p)+v(len(q)-p)+q[p:]
    return v(len(dd))+v(len(data))+b''.join(U32.pack(x) for x in offsets)+data+ref

def front_value(b,d,data,k):
    group,ind=divmod(k,8)
    at=data+U32.unpack_from(b,d+4*group)[0]
    q,at=readstr(b,at)
    for _ in range(ind):
        pref,at=uv(b,at);suf,at=readstr(b,at)
        if pref>len(q): raise ValueError('front prefix')
        q=q[:pref]+suf
    return q

class Fs:
    def __init__(self,path):
        self.lib=C.CDLL(str(path.resolve()))
        self.lib.h55_encode.argtypes=[C.c_size_t,C.POINTER(C.c_size_t),C.POINTER(C.c_char_p),C.c_void_p,C.POINTER(C.c_size_t),C.c_void_p,C.c_size_t,C.POINTER(C.c_uint32)]
        self.lib.h55_encode.restype=C.c_int
        self.lib.h55_open.argtypes=[C.c_char_p,C.c_size_t];self.lib.h55_open.restype=C.c_void_p
        self.lib.h55_close.argtypes=[C.c_void_p];self.lib.h55_close.restype=None
        self.lib.h55_get.argtypes=[C.c_void_p,C.c_size_t,C.c_char_p,C.c_size_t,C.c_void_p];self.lib.h55_get.restype=C.c_size_t
    def encode(self,xs):
        n=len(xs);a=(C.c_char_p*n)(*xs);l=(C.c_size_t*n)(*(len(x) for x in xs))
        offsets=(C.c_uint32*(n+1))()
        h=C.create_string_buffer(2080);hl=C.c_size_t()
        m=sum(len(x) for x in xs)*2+32
        b=C.create_string_buffer(m)
        if not self.lib.h55_encode(n,l,a,h,C.byref(hl),b,m,offsets): raise ValueError('native FSST encoder')
        raw=b.raw[:offsets[n]]
        return h.raw[:hl.value],[raw[offsets[i]:offsets[i+1]] for i in range(n)]
    def get(self,dec,src):
        cap=8*len(src)
        out=C.create_string_buffer(cap)
        k=self.lib.h55_get(dec,len(src),src,cap,out)
        if k>cap:raise ValueError('native FSST output')
        return out.raw[:k]

def crc(b):return b+U32.pack(zlib.crc32(b))

def uncrc(b):
    if len(b)<4 or U32.unpack_from(b,len(b)-4)[0]!=zlib.crc32(b[:-4]):
        raise ValueError('CRC32')
    return b[:-4]

def pack(x,m):
    s=strs(x)
    if m==RAW:return s
    if m==Z3:return zc[3].compress(s)
    if m==Z9:return zc[9].compress(s)
    if m in (DICT,FRONT):return table(x,m==FRONT)
    if m in (DICTZ,FRONTZ):return zc[3].compress(table(x,m==FRONTZ))
    raise ValueError(m)

def pgdict(values,k):
    d=sorted(set(values));ids={x:i for i,x in enumerate(d)};g=PAGED[k]
    frames=[]
    for j in range(0,len(d),g):
        src=strs(d[j:j+g]);z=zc[3].compress(src)
        frames.append(crc(bytes([0])+src if len(src)<=len(z) else bytes([1])+z))
    nd=len(frames)
    off=[16+4*(nd+1)+4]
    for q in frames:off.append(off[-1]+len(q))
    index=b''.join(U32.pack(x) for x in off)
    header=struct.pack('<IIII',len(d),g,nd,zlib.crc32(index))
    return header+index+b'\0\0\0\0'+b''.join(frames),d,ids

def tiny_refs(ids,w):
    if not ids:return b''
    if all(i==ids[0] for i in ids):return b'\1'+v(ids[0])
    raw=pbits(ids,w);z=zc[3].compress(raw)
    return (b'\2'+z) if len(z)<len(raw) else (b'\0'+raw)

def make(path,src,g,m,fs=None,trained=None):
    a=b'';aux=None;idx={}
    if m==SHARED:
        distinct=list(dict.fromkeys(src));idx={x:i for i,x in enumerate(distinct)}
        a=v(len(distinct))+strs(distinct)
    if m in (FSST,FSSTPOINT):
        if fs is None:raise ValueError('FSST requested')
        a,aux=fs.encode(src)
    if m==EXTERNAL:
        a=trained
        codec=Z.ZstdCompressor(level=3,dict_data=Z.ZstdCompressionDict(a))
    if m in PAGED:
        inventory=src if m!=HOT else [x for x,n in collections.Counter(src).items() if n>=3]
        if inventory:a,distinct,idx=pgdict(inventory,m)
    if a and m not in PAGED:a=crc(a)
    counts=collections.Counter();frames=[]
    for j in range(0,len(src),g):
        x=src[j:j+g]
        if m==ADAPT:
            k,b=min(((k,pack(x,k)) for k in (RAW,Z3,DICT,FRONT)),key=lambda q:len(q[1]))
        elif m==SHARED:
            k,b=m,pbits((idx[q] for q in x),bw(len(distinct)))
        elif m==FSST:
            k,b=m,strs(aux[j:j+g])
        elif m in (FSSTPOINT,RAWPOINT):
            k=m;ds=[crc(q) for q in (aux[j:j+g] if m==FSSTPOINT else x)]
            d=[1+4*(len(ds)+1)+4]
            for q in ds:d.append(d[-1]+len(q))
            frame=crc(bytes([k])+b''.join(U32.pack(i) for i in d))+b''.join(ds)
            frames.append(frame);counts[NAMES[k]]+=1;continue
        elif m==HOT:
            k,b=Z3,pack(x,Z3)
            if idx:
                buf=b''.join(v(idx[q]+1) if q in idx else b'\0'+v(len(q))+q for q in x)
                z=zc[3].compress(buf)
                small=b'\0'+buf if len(buf)<=len(z) else b'\1'+z
                if len(small)<len(b): k,b=HOT,small
        elif m in PAGED:
            k,b=m,tiny_refs([idx[q] for q in x],bw(len(distinct)))
        elif m==EXTERNAL:
            k,b=m,codec.compress(strs(x))
        else:k,b=m,pack(x,m)
        frames.append(crc(bytes([k])+b));counts[NAMES[k]]+=1
    if m==HOT and not counts[NAMES[HOT]]:a=b""
    n=len(frames)
    off=[HEADER.size+8*(n+1)+len(a)]
    for b in frames: off.append(off[-1]+len(b))
    with path.open('wb') as f:
        f.write(HEADER.pack(b'H55c',len(src),g|(m<<24),n,len(a)))
        f.write(b''.join(U64.pack(x) for x in off));f.write(a)
        for b in frames:f.write(b)
    return counts

class Read:
    def __init__(self,p,fs):
        self.fd=os.open(p,os.O_RDONLY);self.fs=fs;self.count=self.bytes=0
        try:self.catalog();self.prime(self.measure)
        except BaseException:
            os.close(self.fd);raise
    def catalog(self):
        magic,self.n,g_desc,self.num,self.alen=HEADER.unpack(self.pread(HEADER.size,0))
        self.g,self.measure=g_desc&0xffffff,g_desc>>24
        if magic!=b'H55c' or self.measure>=len(NAMES) or not self.g or self.num!=(self.n+self.g-1)//self.g:raise ValueError('catalog')
        d=self.pread(8*(self.num+1),HEADER.size)
        self.off=struct.unpack('<'+'Q'*(self.num+1),d);self.aoff=HEADER.size+len(d)
        if self.off[0]!=self.aoff+self.alen or any(a>=b for a,b in zip(self.off,self.off[1:])) or self.off[-1]!=os.fstat(self.fd).st_size:raise ValueError('offsets')
        self.open_bytes=self.bytes
        self.cache={};self.ro=0;self.paging=None;self.pgcache=collections.OrderedDict()
    def pread(self,n,o):
        if n>MAX or n<0:raise ValueError('file I/O bound')
        b=os.pread(self.fd,n,o);self.count+=1;self.bytes+=len(b)
        if len(b)!=n:raise ValueError('short read')
        return b
    def term(self):
        if self.ro:self.fs.lib.h55_close(self.ro);self.ro=0
        os.close(self.fd)
    def aux_blocks(self,k,shared):
        if shared and k in self.cache:return self.cache[k]
        a=uncrc(self.pread(self.alen,self.aoff))
        if k==SHARED:
            n,p=uv(a,0);r,p=arr(a,n,p)
            if p!=len(a):raise ValueError('shared data size')
        elif k==EXTERNAL:r=Z.ZstdDecompressor(dict_data=Z.ZstdCompressionDict(a))
        else:
            r=self.fs.lib.h55_open(a,len(a))
            if not r:raise ValueError('FSST native decoder')
            if shared:self.ro=r
        if shared:self.cache[k]=r
        return r
    def prime(self,k):
        if k not in PAGED or not self.alen:return
        n,g,z,c=struct.unpack('<IIII',self.pread(16,self.aoff))
        if not n or g!=PAGED[k] or z!=(n+g-1)//g:raise ValueError('page table')
        bb=self.pread(4*(z+1),self.aoff+16)
        if zlib.crc32(bb)!=c:raise ValueError('page table CRC')
        off=struct.unpack('<'+'I'*(z+1),bb)
        if off[0]!=16+len(bb)+4 or off[-1]!=self.alen or any(a>=b for a,b in zip(off,off[1:])):raise ValueError('page table offsets')
        self.paging=(n,g,off)
        self.open_bytes=self.bytes

    def paged_one(self,v0,shared):
        if self.paging is None:raise ValueError('aux index missing')
        n,g,off=self.paging
        if v0>=n:raise ValueError('aux ordinal')
        pg,s=divmod(v0,g)
        r=self.pgcache.get(pg) if shared else None
        if r is None:
            buf=uncrc(self.pread(off[pg+1]-off[pg],self.aoff+off[pg]))
            bb=buf[1:] if buf[0]==0 else zd.decompress(buf[1:],max_output_size=MAX)
            r,a=arr(bb,min(g,n-pg*g))
            if a!=len(bb):raise ValueError('dict payload size')
            if shared:
                self.pgcache[pg]=r
                if len(self.pgcache)>4:self.pgcache.popitem(last=False)
        elif shared:self.pgcache.move_to_end(pg)
        return r[s]

    def paged(self,refs,ids,shared):
        n=self.paging[0];w=bw(n)
        raw=refs[1:] if refs[0] in (0,1) else zd.decompress(refs[1:],max_output_size=MAX)
        lookup=lambda j: uv(raw,0)[0] if refs[0]==1 else frombits(raw,w,j)
        return [self.paged_one(lookup(j),shared) for j in ids]

    def hot_get(self,b,n,one,shared):
        raw=b[1:] if b[0]==0 else zd.decompress(b[1:],max_output_size=MAX)
        at=0;out=[]
        for j in range(n):
            v0,at=uv(raw,at)
            if v0:
                if one is None or j==one:out.append(self.paged_one(v0-1,shared))
            else:
                p,at=readstr(raw,at)
                if one is None or j==one:out.append(p)
            if j==one:return out[0]
        if at!=len(raw):raise ValueError('hot stream')
        return out

    def block(self,i,shared,one=None):
        off=self.off[i];span=self.off[i+1]-off;n=min(self.g,self.n-i*self.g)
        if self.measure in (FSSTPOINT,RAWPOINT):
            nd=1+4*(n+1)+4
            d=uncrc(self.pread(nd,off))
            if d[0]!=self.measure:raise ValueError('point mode')
            v0=struct.unpack_from('<'+'I'*(n+1),d,1)
            if v0[0]!=nd or v0[-1]!=span or any(a>=b for a,b in zip(v0,v0[1:])):raise ValueError('point offsets')
            js=range(n) if one is None else [one]
            ans=[uncrc(self.pread(v0[j+1]-v0[j],off+v0[j])) for j in js]
            if self.measure==FSSTPOINT:
                dec=self.aux_blocks(FSSTPOINT,shared)
                try: ans=[self.fs.get(dec,q) for q in ans]
                finally:
                    if not shared:self.fs.lib.h55_close(dec)
            return ans if one is None else ans[0]
        b=uncrc(self.pread(span,off))
        k,b=b[0],b[1:];n=min(self.g,self.n-i*self.g)
        ids=range(n) if one is None else [one]
        if k in (Z3,Z9,EXTERNAL):
            dec=zd if k!=EXTERNAL else self.aux_blocks(k,shared)
            b=dec.decompress(b,max_output_size=MAX)
        if k in (RAW,Z3,Z9,EXTERNAL):
            return arr(b,n)[0] if one is None else s_at(b,one)
        if k in (DICTZ,FRONTZ):
            b=zd.decompress(b,max_output_size=MAX);k=DICT if k==DICTZ else FRONT
        if k==DICT:
            cnt,p=uv(b,0);d,p=arr(b,cnt,p); packed=b[p:]
            out=[d[frombits(packed,bw(cnt),j)] for j in ids]
        elif k==FRONT:
            cnt,p=uv(b,0);size,p=uv(b,p);data=p+4*((cnt+7)//8);packed=b[data+size:]
            out=[front_value(b,p,data,frombits(packed,bw(cnt),j)) for j in ids]
        elif k==SHARED:
            d=self.aux_blocks(k,shared)
            out=[d[frombits(b,bw(len(d)),j)] for j in ids]
        elif k==HOT:
            return self.hot_get(b,n,one,shared)
        elif k in PAGED:
            out=self.paged(b,ids,shared)
        elif k==FSST:
            dec=self.aux_blocks(k,shared)
            qs=arr(b,n)[0] if one is None else [s_at(b,one)]
            try:out=[self.fs.get(dec,q) for q in qs]
            finally:
                if not shared:self.fs.lib.h55_close(dec)
        else:raise ValueError('codec')
        return out if one is None else out[0]
    def get(self,i,shared):
        p,k=divmod(i,self.g)
        return self.block(p,shared,k)

def run(path,src,gs,codes,fs,dstdir,phase,train=None):
    qset=random.Random(5501)
    points=[qset.randrange(len(src)) for _ in range(48)]
    near=[min(len(src)-1,qset.randrange(len(src)//16+1)) for _ in range(48)]
    profile=[]
    for g0 in gs:
        g=min(len(src),g0); tmp=dstdir/'point.h55'
        for m in codes:
            ta=time.perf_counter_ns()
            co=make(tmp,src,g,m,fs,train); ms=(time.perf_counter_ns()-ta)/1.e6
            r=Read(tmp,fs); assert r.n==len(src) and r.measure==m
            for j in range(r.num):
                if r.block(j,True)!=src[j*g:(j+1)*g]:
                    raise AssertionError((path.name,g,m,j,'all bytes'))
            for workload,qs,shared in [('random-cold',points,False),('random-warm',points,True),('cluster-warm',near,True)]:
                if m in PAGED:r.pgcache.clear()
                r.count=r.bytes=0; ts=[]
                for i in qs:
                    st=time.perf_counter_ns();x=r.get(i,shared);ns=time.perf_counter_ns()-st
                    if x!=src[i]:raise AssertionError((path.name,g,m,i,'point'))
                    ts.append(ns)
                profile.append((path.name,phase,len(src),g0,NAMES[m],workload,tmp.stat().st_size,r.open_bytes,r.alen,
                                r.count/len(qs),r.bytes/len(qs),int(statistics.median(ts)),sorted(ts)[int(len(ts)*.95)-1],
                                round(ms,3),';'.join(f'{k}={o}' for k,o in sorted(co.items()))))
            r.term()
    return profile

def main():
    p=argparse.ArgumentParser();p.add_argument('corpus',type=pathlib.Path);p.add_argument('scratch',type=pathlib.Path);p.add_argument('--fsst',type=pathlib.Path);p.add_argument('--match',default='');p.add_argument('--geometry',default='16,64,256,1024');p.add_argument('--train',action='store_true');p.add_argument('--modes',default='')
    a=p.parse_args();a.scratch.mkdir(exist_ok=True,parents=True)
    fs=Fs(a.fsst) if a.fsst else None
    cases=sorted(a.corpus.glob('*.hseq'))
    print('file\tphase\theaders\tgroup\tmode\tworkload\tstored_B\tdirectory_B\taux_B\treads_avg\tfetched_avg_B\tp50_ns\tp95_ns\tencode_ms\tmodes',flush=True)
    for p in cases:
        if a.match not in p.name:continue
        src=seq(p);gs=[int(x) for x in a.geometry.split(',')]
        codes=[x for x in CODES if (not a.modes or NAMES[x] in a.modes.split(",")) and (fs or x not in (FSST,FSSTPOINT))]
        prof=run(p,src,gs,codes,fs,a.scratch,'full')
        # Whole-object Zstd is a storage-only floor, without random-access claims.
        g3=zc[3].compress(strs(src));g9=zc[9].compress(strs(src))
        print(p.name,'full',len(src),len(src),'whole-zstd3','storage-only',len(g3)+24,0,0,0,0,0,0,0,'',sep='\t')
        print(p.name,'full',len(src),len(src),'whole-zstd9','storage-only',len(g9)+24,0,0,0,0,0,0,0,'',sep='\t')
        if a.train and len(src)>=192:
            r=len(src)//3
            sample=[v(len(x))+x for x in src[:r]]
            size=min(1536,max(256,sum(map(len,sample))//10))
            try: dd=Z.train_dictionary(size,sample,dict_id=55055).as_bytes()
            except Z.ZstdError:dd=None
            if dd:
                prof+=run(p,src[r:],[64,256],[Z3,Z9,EXTERNAL],fs,a.scratch,'heldout',dd)
        for x in prof:print(*x,sep='\t',flush=True)
if __name__=='__main__':main()
