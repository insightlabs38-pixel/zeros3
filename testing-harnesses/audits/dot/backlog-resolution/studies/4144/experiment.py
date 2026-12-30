"""Exact generic byte-transform research on actual public FASTQ producer data.
No inferred Phred offset, no sequence semantics, no lossy transforms.
"""
import collections, gzip, hashlib, itertools, json, pathlib, re, struct, sys, time, zlib
import zstandard as zstd
root=pathlib.Path(sys.argv[1])
def sha(b): return hashlib.sha256(b).hexdigest()
def uv(x):
    b=bytearray()
    while x>=128:b.append((x&127)|128);x>>=7
    b.append(x);return bytes(b)
def getuv(b,o):
    n=0
    for i in range(10):
        if o>=len(b):raise ValueError('varint')
        v=b[o];o+=1;n|=(v&127)<<(7*i)
        if v<128:return n,o
    raise ValueError('varint')
def lines(b):
    o=0
    for m in re.finditer(rb'\r\n|\r|\n',b):
        yield b[o:m.start()],m.group();o=m.end()
    if o<len(b):yield b[o:],b''
def parse(b):
    src=iter(lines(b))
    for header,he in src:
        if not header.startswith(b'@') or not he:raise ValueError('header')
        seq=[]
        for line,e in src:
            if line.startswith(b'+'):
                plus,pe=line,e;break
            if any(x<33 or x>126 for x in line):raise ValueError('sequence alphabet')
            seq.append((line,e))
        else:raise ValueError('missing plus')
        if not seq or not pe:raise ValueError('sequence or plus boundary')
        # Independently retain separator metadata; mismatch is outside strict lane.
        if plus[1:] and plus[1:]!=header[1:]:raise ValueError('identifier disagreement')
        n=sum(len(x) for x,e in seq);qual=[];q=0
        while q<n or not qual:
            try:line,e=next(src)
            except StopIteration:raise ValueError('quality missing')
            if any(x<33 or x>126 for x in line):raise ValueError('quality alphabet')
            q+=len(line);qual.append((line,e))
            if q>n:raise ValueError('quality length')
        yield header,he,seq,plus,pe,qual
def raw_record(r):
    h,he,s,p,pe,q=r
    return h+he+b''.join(x+e for x,e in s)+p+pe+b''.join(x+e for x,e in q)
ends=[b'',b'\n',b'\r\n',b'\r']
def frame(runs):
    return uv(len(runs))+b''.join(uv(len(x))+bytes([ends.index(e)]) for x,e in runs)
def block(records,mode):
    meta=bytearray(uv(len(records)));headers=bytearray();seq=[];quality=[]
    for h,he,s,p,pe,q in records:
        meta+=uv(len(h))+bytes([ends.index(he)])+uv(len(p))+bytes([ends.index(pe)])+frame(s)+frame(q)
        headers+=h+p;seq.append(b''.join(x for x,e in s));quality.append(b''.join(x for x,e in q))
    S=b''.join(seq);Q=b''.join(quality)
    if mode=='column': streams=[bytes(meta),bytes(headers),S,Q]
    elif mode=='previous-quality':
        buckets=[bytearray() for _ in range(257)]
        for row in quality:
            prev=256
            for v in row:buckets[prev].append(v);prev=v
        directory=b''.join(uv(len(x)) for x in buckets)
        streams=[bytes(meta),bytes(headers),S,directory+b''.join(buckets)]
    elif mode=='base-quality':
        buckets=[bytearray() for _ in range(256)]
        for base,v in zip(S,Q):buckets[base].append(v)
        streams=[bytes(meta),bytes(headers),S,b''.join(uv(len(x)) for x in buckets)+b''.join(buckets)]
    elif mode=='position-quality':
        cols=[bytearray() for _ in range(max(map(len,quality),default=0))]
        for row in quality:
            for i,v in enumerate(row):cols[i].append(v)
        streams=[bytes(meta),bytes(headers),S,b''.join(cols)]
    elif mode=='paired-symbol':
        # Dictionary of exact (sequence byte, quality byte) pairs, no Phred decoding.
        pairs=sorted(set(zip(S,Q)))
        if len(pairs)>256:return None
        d={p:i for i,p in enumerate(pairs)}
        streams=[bytes(meta),bytes(headers),uv(len(pairs))+bytes(itertools.chain.from_iterable(pairs)),bytes(d[p] for p in zip(S,Q))]
    else:raise ValueError(mode)
    return streams
def invert(streams,mode):
    meta,header,s,q=streams;o=0;hpos=0;rec=[];n,o=getuv(meta,o)
    lengths=[]
    for i in range(n):
        h,o=getuv(meta,o);he=ends[meta[o]];o+=1;p,o=getuv(meta,o);pe=ends[meta[o]];o+=1
        def runs():
            nonlocal o
            n,o=getuv(meta,o);r=[]
            for _ in range(n):
                k,o=getuv(meta,o);e=ends[meta[o]];o+=1;r.append((k,e))
            return r
        sr,qr=runs(),runs()
        sl=sum(k for k,e in sr);ql=sum(k for k,e in qr)
        assert sl==ql
        lengths.append(sl);rec.append((header[hpos:hpos+h],he,sr,header[hpos+h:hpos+h+p],pe,qr));hpos+=h+p
    assert o==len(meta) and hpos==len(header)
    if mode=='previous-quality':
        o=0;size=[]
        for _ in range(257):k,o=getuv(q,o);size.append(k)
        buckets=[]
        for k in size:buckets.append(iter(q[o:o+k]));o+=k
        assert o==len(q)
        Q=bytearray()
        for n in lengths:
            prev=256
            for _ in range(n):v=next(buckets[prev]);Q.append(v);prev=v
        assert all(next(x,None) is None for x in buckets);q=bytes(Q)
    elif mode=='base-quality':
        o=0;sizes=[]
        for _ in range(256):k,o=getuv(q,o);sizes.append(k)
        buckets=[]
        for k in sizes:buckets.append(iter(q[o:o+k]));o+=k
        assert o==len(q);q=bytes(next(buckets[v]) for v in s)
        assert all(next(x,None) is None for x in buckets)
    elif mode=='position-quality':
        o=0;columns=[]
        for i in range(max(lengths,default=0)):
            n=sum(x>i for x in lengths);columns.append(iter(q[o:o+n]));o+=n
        assert o==len(q);q=bytes(next(columns[i]) for n in lengths for i in range(n))
    elif mode=='paired-symbol':
        n,o=getuv(s,0);pairs=[s[o+2*i:o+2*i+2] for i in range(n)]
        assert o+2*n==len(s)
        Q=q;s=bytes(pairs[i][0] for i in Q);q=bytes(pairs[i][1] for i in Q)
    so=qo=0;out=bytearray()
    for h,he,sr,p,pe,qr in rec:
        out+=h+he
        for k,e in sr:out+=s[so:so+k]+e;so+=k
        out+=p+pe
        for k,e in qr:out+=q[qo:qo+k]+e;qo+=k
    assert so==len(s) and qo==len(q)
    return bytes(out)
def pack(streams,codec):
    c=(lambda p:zlib.compress(p,6)) if codec=='zlib6' else zstd.ZstdCompressor(level=3).compress
    wire=bytearray(uv(len(streams)))
    for p in streams:
        a=c(p);wire+=uv(len(a))+a
    return bytes(wire)
def unpack(wire,codec):
    d=zlib.decompress if codec=='zlib6' else zstd.ZstdDecompressor().decompress
    n,o=getuv(wire,0);a=[]
    for i in range(n):
        k,o=getuv(wire,o);a.append(d(wire[o:o+k]));o+=k
    assert o==len(wire);return a
out=[]
for row in (pathlib.Path(__file__).with_name('producer-sources.tsv')).read_text().splitlines():
    name,url,gitsha,size=row.split('\t');wire=(root/name).read_bytes();assert len(wire)==int(size)
    b=gzip.decompress(wire) if name.endswith('.gz') else wire
    source=dict(name=name,source_sha=sha(wire),raw_sha=sha(b),source_bytes=len(wire),raw_bytes=len(b))
    try:records=list(parse(b))
    except ValueError as e:out.append(dict(source,status='opaque/refused strict transform',reason=str(e)));continue
    assert b''.join(map(raw_record,records))==b
    modes=['raw','column','previous-quality','position-quality','paired-symbol','base-quality']
    res={};blocks=[];cur=[];used=0
    for rec in records:
        n=len(raw_record(rec))
        if cur and (used+n>2<<20 or len(cur)>=1024):blocks.append(cur);cur=[];used=0
        cur.append(rec);used+=n
    if cur:blocks.append(cur)
    for codec in ['zlib6','zstd3']:
        counts={m:0 for m in modes};fallback={m:0 for m in modes};digests={m:hashlib.sha256() for m in modes}
        for rec in blocks:
            raw=b''.join(map(raw_record,rec))
            for mode in modes:
                streams=[raw] if mode=='raw' else block(rec,mode)
                if streams is None:streams=[raw];fallback[mode]+=1;tag=0
                else:tag=1
                enc=pack(streams,codec)
                # Each independently decodable block charges original digest, stored extent and mode.
                counts[mode]+=len(enc)+32+len(uv(len(raw)))+len(uv(len(enc)))+1
                d=unpack(enc,codec);decoded=d[0] if mode=='raw' or tag==0 else invert(d,mode)
                assert decoded==raw;digests[mode].update(decoded)
        assert all(h.hexdigest()==source['raw_sha'] for h in digests.values())
        res[codec]={'bytes':counts,'raw_fallback_blocks':fallback}
    out.append(dict(source,status='exact',records=len(records),blocks=len(blocks),min_length=min(sum(len(x) for x,e in r[2]) for r in records),max_length=max(sum(len(x) for x,e in r[2]) for r in records),results=res))
print(json.dumps(out,sort_keys=True,indent=2))
