"""Compact bound dense-grid reference descriptor, test-only actual VDS catalog."""
from pathlib import Path
import collections,gzip,hashlib,itertools,json,math,random,struct,sys,time
sha=lambda b:hashlib.sha256(b).digest()
src=Path(sys.argv[1]).resolve();out=Path(sys.argv[2]).resolve();out.mkdir(exist_ok=True)
cat=(src/'catalog.json').read_bytes();refs=json.loads(cat)['refs'];meta={k:refs[k] for k in ('.zarray','.zattrs')}
metadata=json.dumps(meta,separators=(',',':'),sort_keys=True).encode()
z=json.loads(refs['.zarray']);grid=[math.ceil(n/k) for n,k in zip(z['shape'],z['chunks'])]
coords=list(itertools.product(*(range(n) for n in grid)));keys=['.'.join(map(str,c)) for c in coords]
names=sorted({refs[k][0] for k in keys});actual={n:(src/n).read_bytes() for n in names}
ids={n:i for i,n in enumerate(names)}
rows=[(ids[refs[k][0]],int(refs[k][1]),int(refs[k][2])) for k in keys]
assert len(rows)==20075 and len(refs)==len(rows)+2 and len(names)==4
for i,off,n in rows:assert n>0 and 0<=off<=len(actual[names[i]])-n
def u(x):
    assert isinstance(x,int) and 0<=x<1<<64
    b=bytearray()
    while x>=128:b.append((x&127)|128);x>>=7
    b.append(x);return bytes(b)
def zz(x):return 2*x if x>=0 else -2*x-1
def unzz(x):return x//2 if x%2==0 else -(x//2)-1
def rec(b,at):
    x=0
    for shift in range(0,70,7):
        assert at<len(b)
        q=b[at];at+=1
        if shift==63:assert q<=1
        x|=(q&127)<<shift
        if q<128:return x,at
    raise ValueError("overlong integer")
def page(rows):
    p=bytearray();prev={}
    for sid,g in itertools.groupby(rows,key=lambda r:r[0]):
        run=list(g);p+=u(sid)+u(len(run))
        for _,off,n in run:
            p+=u(zz(off-prev.get(sid,0)))+u(n);prev[sid]=off
    return bytes(p)
def encode(stride):
    header=bytearray(b'ZVR1')+u(len(metadata))+metadata+u(len(names))
    for n in names:
        k=n.encode();header+=u(len(k))+k+sha(actual[n])+u(len(actual[n]))
    header+=u(len(rows))+u(stride)
    pages=[page(rows[i:i+stride]) for i in range(0,len(rows),stride)]
    header+=u(len(pages));offset=0
    for j,p in enumerate(pages):
        header+=struct.pack('<QII32s',offset,len(p),min(stride,len(rows)-j*stride),sha(p));offset+=len(p)
    return bytes(header)+b''.join(pages)
def header(b):
    assert b[:4]==b'ZVR1';at=4
    n,at=rec(b,at);assert b[at:at+n]==metadata;at+=n
    n,at=rec(b,at);assert n==len(names)
    for wanted in names:
        k,at=rec(b,at);label=b[at:at+k].decode();at+=k
        assert label==wanted and b[at:at+32]==sha(actual[wanted]);at+=32
        size,at=rec(b,at);assert size==len(actual[wanted])
    n,at=rec(b,at);stride,at=rec(b,at);count,at=rec(b,at)
    assert n==len(rows) and count==math.ceil(n/stride)
    directory=[];end=0
    for i in range(count):
        off,sz,k,h=struct.unpack_from('<QII32s',b,at);at+=48
        assert off==end and sz>0 and k==min(stride,n-i*stride)
        directory.append((off,sz,k,h));end+=sz
    assert at+end==len(b)
    return at,stride,directory
def decode_page(b,h,i):
    start,stride,dirs=h;off,n,k,wanted=dirs[i]
    p=b[start+off:start+off+n];assert sha(p)==wanted
    at=0;prev={};out=[]
    while at<len(p):
        sid,at=rec(p,at);count,at=rec(p,at)
        assert sid<len(names) and 0<count<=k-len(out)
        for _ in range(count):
            d,at=rec(p,at);n,at=rec(p,at)
            off=prev.get(sid,0)+unzz(d);prev[sid]=off
            assert n>0 and 0<=off<=len(actual[names[sid]])-n
            out.append((sid,off,n))
    assert at==len(p) and len(out)==k
    return out
rng=random.Random(2808);query=[rng.randrange(len(rows)) for _ in range(1024)]
gold=hashlib.sha256()
for i in query:
    sid,off,n=rows[i];gold.update(actual[names[sid]][off:off+n])
print(json.dumps(dict(catalog_sha=sha(cat).hex(),json_bytes=len(cat),json_gzip_bytes=len(gzip.compress(cat,mtime=0)),grid=grid,sources=len(names),tiles=len(rows),query_sha=gold.hexdigest())))
for stride in (64,256,1024):
    start=time.monotonic_ns();b=encode(stride);enc=time.monotonic_ns()-start
    h=header(b)
    start=time.monotonic_ns()
    decoded=[r for i in range(len(h[2])) for r in decode_page(b,h,i)]
    full=time.monotonic_ns()-start
    assert decoded==rows
    # Reconstruct exact key/source/offset/length mappings and both metadata values.
    rebuilt=dict(meta)
    for k,(sid,off,n) in zip(keys,decoded):rebuilt[k]=[names[sid],off,n]
    assert rebuilt==refs
    for memo in (False,True):
        cache={};used=0;digest=hashlib.sha256();start=time.monotonic_ns()
        for i in query:
            j=i//stride
            if j not in cache:
                p=decode_page(b,h,j);used+=h[2][j][1]
                if memo:cache[j]=p
            else:p=cache[j]
            sid,off,n=p[i%stride];assert (sid,off,n)==rows[i]
            digest.update(actual[names[sid]][off:off+n])
        ns=time.monotonic_ns()-start
        assert digest.digest()==gold.digest()
        print(json.dumps(dict(stride=stride,file_bytes=len(b),gzip_bytes=len(gzip.compress(b,mtime=0)),header_index_bytes=h[0],page_count=len(h[2]),descriptor_sha=sha(b).hex(),encode_ns=enc,full_decode_ns=full,memo=memo,query_ns=ns,query_page_bytes=used,all_exact=True)))
    (out/f"catalog-{stride}.zvr").write_bytes(b)
