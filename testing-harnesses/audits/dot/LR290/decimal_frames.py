#!/usr/bin/env python3
"""Exact seekable numeric-stream proxy; not DeXOR or a Parquet encoder."""
import csv, hashlib, json, math, pathlib, statistics, struct, sys, zlib
from collections import Counter
U = struct.Struct('<Q')
D = struct.Struct('<d')
HEAD = struct.Struct('<BHI')         # mode, record count, encoded payload bytes
CRC = struct.Struct('<I')
NVAR = (128, 512)
SCALES = (100, 1_000_000)
ROOT=pathlib.Path(sys.argv[1])

def as_u(x):
    return U.unpack(D.pack(x))[0]

def as_f(x):
    return D.unpack(U.pack(x))[0]

def transpose(s):
    return b''.join(s[i::8] for i in range(8))

def untranspose(s):
    v=len(s)//8
    return bytes(s[j*v+i] for i in range(v) for j in range(8))

def varint(n):
    a=bytearray()
    while n>=128:
        a.append((n&127)|128)
        n >>= 7
    a.append(n)
    return a

def takevar(s,i):
    a=0
    for j in range(64):
        assert i<len(s) and j<63
        x=s[i];i+=1
        a|=(x&127)<<(7*j)
        if x<128:return a,i
    raise ValueError('varint')

def dpack(t,scale):
    flags=bytearray((len(t)+7)//8)
    q, exc, prev, covered = bytearray(), bytearray(), 0, 0
    for i,u in enumerate(t):
        x=as_f(u)
        if math.isfinite(x) and abs(x) <= (1 << 53)/scale:
            a=round(x*scale)
            if abs(a) <= (1<<53) and as_u(a/scale)==u:
                j=a-prev;prev=a
                q.extend(varint(2*j if j>=0 else -2*j-1))
                covered+=1
                continue
        flags[i//8] |= 1<<(i%8)
        exc.extend(U.pack(u))
    return bytes(flags+q+exc),covered

def xorpack(t):
    y=[];prev=0
    for u in t:
        y.append(u^prev);prev=u
    return struct.pack(f'<{len(y)}Q',*y)

def wire(mode,data,n,raw):
    return HEAD.pack(mode,n,len(data))+data+CRC.pack(zlib.crc32(raw))

def decode(b):
    mode,n,length=HEAD.unpack_from(b)
    assert len(b)==HEAD.size+length+CRC.size and 0<n<=max(NVAR)
    p=zlib.decompress(b[HEAD.size:HEAD.size+length])
    if mode==0:out=p
    elif mode==1:out=untranspose(p)
    elif mode==2:
        acc=0;out=bytearray()
        for (u,) in U.iter_unpack(untranspose(p)):
            acc^=u;out.extend(U.pack(acc))
    else:
        scale=SCALES[mode-3];k=(n+7)//8;r=0;prev=0;enc=[]
        for i in range(n):
            if (p[i//8]>>(i%8))&1:
                enc.append(None);r+=1
            else:
                q,k=takevar(p,k)
                prev += q//2 if q%2==0 else -(q+1)//2
                enc.append(as_u(prev/scale))
        assert len(p)-k==r*8
        ex=(u for (u,) in U.iter_unpack(p[k:]))
        out=b''.join(U.pack(next(ex) if u is None else u) for u in enc)
    assert len(out)==8*n and zlib.crc32(out)==CRC.unpack_from(b,len(b)-CRC.size)[0]
    return out

def marker(path):
    print(json.dumps({'input':path.name,'sha256':hashlib.sha256(path.read_bytes()).hexdigest(),'bytes':path.stat().st_size}),file=sys.stderr)

def arrays():
    p=ROOT/'Hourly-train.csv';marker(p)
    with p.open() as f:
        for row in list(csv.reader(f))[1:]:
            who,*amount=row
            v=[as_u(float(x)) for x in amount if x.strip() not in ('','NA')]
            if len(v)>=128:
                yield ('M4-hourly-holdout' if int(who[1:])%5==0 else 'M4-hourly-discovery'),v
    p=ROOT/'co2_mm_mlo.csv'
    if p.is_file() and p.stat().st_size>0:
        marker(p)
        with p.open() as f:
            rows=list(csv.DictReader(l for l in f if not l.startswith('#')))
        for k in ('average','deseasonalized'):
            v=[as_u(float(r[k])) for r in rows if 0<float(r[k])<1500]
            yield 'NOAA-MLO-'+k,v
    # Unsigned bit patterns: no decimal coercion may merge signed zero,
    # infinity, NaN payloads or nondecimal subnormal values.
    raw=[0,1,1<<63,0x7ff0000000000000,0x7ff0000000000001,0x7ff80000000000a1,0xfff0000000000000]
    yield 'IEEE-corner-control',(raw+[as_u(i/100) for i in range(-400,500)])*2

acc={}
for family,t in arrays():
    for width in NVAR:
        v=acc.setdefault((family,width),{'series':0,'vals':0,'frames':0,'exact':0,'size':Counter(),'chosen':Counter(),'s64_decodeB':[],'cover':Counter()})
        v['series']+=1
        v['vals']+=len(t)
        nframes=(len(t)+width-1)//width
        lens=[]
        for i in range(nframes):
            g=t[i*width:(i+1)*width];n=len(g)
            raw=struct.pack(f'<{n}Q',*g)
            opts=[raw,transpose(raw),transpose(xorpack(g))]
            for j,d in enumerate(SCALES,3):
                payload,covered=dpack(g,d);opts.append(payload);v['cover'][j]+=covered
            ws=[wire(mode,zlib.compress(o,6),n,raw) for mode,o in enumerate(opts)]
            for j,b in enumerate(ws):
                assert decode(b)==raw,(family,width,i,j)
                v['size'][j]+=len(b)+8 # u64 frame offset in on-disk index
                v['exact']+=n
            bx=min(range(3),key=lambda j:len(ws[j]))
            cx=min(range(5),key=lambda j:len(ws[j]))
            v['size']['base']+=len(ws[bx])+8
            v['size']['chosen']+=len(ws[cx])+8
            v['chosen'][cx]+=1
            v['frames']+=1
            lens.append(n)
        for q in range(0,max(0,len(t)-64+1),37):
            i=q//width;j=(q+63)//width
            assert j<len(lens)
            v['s64_decodeB'].append(sum(lens[i:j+1])*8)
print('family\tframeItems\tseries\tvalues\tframes\texactValues\tbaseBytes\tselectBytes\tzlibRawBytes\tdecimal2Bytes\tdecimal6Bytes\tdecimal2Coverage\tdecimal6Coverage\tselectedDecimalFrames\tmean64RangeDecodeBytes')
for (family,w),v in sorted(acc.items()):
    size,cover=v['size'],v['cover']
    print(family,w,v['series'],v['vals'],v['frames'],v['exact'],size['base'],size['chosen'],size[0],size[3],size[4],round(cover[3]/v['vals'],6),round(cover[4]/v['vals'],6),v['chosen'][3]+v['chosen'][4],round(statistics.mean(v['s64_decodeB']),2),sep='\t')
