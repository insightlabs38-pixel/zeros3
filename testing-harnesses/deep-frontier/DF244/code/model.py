# row layout model: bytes per row and leaf/compressed sizes for candidate layouts, real rows, python only
import sys,json,struct,zlib,lzma,csv,datetime,xml.etree.ElementTree as ET
import pyarrow.parquet as pq
S='data/'
def uv(x):
    o=bytearray()
    while x>=128: o.append(x&127|128); x>>=7
    o.append(x); return bytes(o)
def zz(x): return uv((x<<1)^(x>>63)) if x>=0 else uv(((-x)<<1)-1)
def fl8(v): return struct.pack('<d',v)
def flc(v):
    if v==v and abs(v)!=float('inf') and not(v==0 and struct.pack('<d',v)[7]):
        for e in range(23):
            x=v*10.0**e
            if abs(x)>=1e15: break
            m=round(x)
            if m/10.0**e==v: return bytes([e])+zz(m)
    return b'\xff'+fl8(v)
def enc(t,v,f):
    if t=='i' or t=='t': return zz(v)
    if t=='b': return b'\1' if v else b'\0'
    if t=='f': return f(v)
    b=v.encode() if isinstance(v,str) else v
    return uv(len(b))+b
def load(w):
    if w=='taxi':
        t=pq.read_table(S+'taxi/yellow_2024-01.parquet').slice(0,40000)
        ty=[]
        for f in t.schema:
            s=str(f.type); ty.append((f.name,'t' if 'timestamp' in s else 'i' if 'int' in s else 'f' if 'double' in s else 's'))
        rows=[]
        for r in t.to_pylist():
            rows.append([None if r[n] is None else int((r[n]-datetime.datetime(1970,1,1)).total_seconds()*1e6) if k=='t' else r[n] for n,k in ty])
        return ty,rows
    if w=='posts':
        ty=[('Id','i'),('PostTypeId','i'),('ParentId','i'),('AcceptedAnswerId','i'),('CreationDate','t'),('Score','i'),('ViewCount','i'),('OwnerUserId','i'),('OwnerDisplayName','s'),('LastEditorUserId','i'),('LastEditDate','t'),('LastActivityDate','t'),('ClosedDate','t'),('Title','s'),('Tags','s'),('AnswerCount','i'),('CommentCount','i'),('ContentLicense','s'),('Body','s')]
        rows=[]
        for d in ('beer',):
            for e in ET.parse(S+f'se/{d}/Posts.xml').getroot():
                a=e.attrib
                rows.append([None if n not in a else int(a[n]) if k=='i' else int(datetime.datetime.fromisoformat(a[n]+'+00:00').timestamp()*1e6) if k=='t' else a[n] for n,k in ty])
        return ty,rows
    if w=='covid':
        rd=csv.reader(open(S+'owid/covid.csv')); h=next(rd)
        raw=[r for _,r in zip(range(40000),rd)]
        ty=[(n,'s' if i<4 or n=='tests_units' else 'f') for i,n in enumerate(h)]
        return ty,[[None if x=='' else float(x) if k=='f' else x for (n,k),x in zip(ty,r)] for r in raw]
def js(ty,r): return json.dumps({n:v for (n,k),v in zip(ty,r) if v is not None},separators=(',',':'),ensure_ascii=False).encode()
def tlv(ty,r,f):
    o=b'\1';p=-1
    for i,((n,k),v) in enumerate(zip(ty,r)):
        if v is None: continue
        o+=uv(i-p); p=i
        o+=enc(k,v,f)
    return o
def bits(ty,r,f):
    b=bytearray((len(ty)+7)//8)
    for i,v in enumerate(r):
        if v is not None: b[i//8]|=1<<(i%8)
    return b'\1'+bytes(b)+b''.join(enc(k,v,f) for (n,k),v in zip(ty,r) if v is not None)
def dirr(ty,r,f): # bits + u16 end offset per present value of variable length
    x=bits(ty,r,f); return x+b''.join(struct.pack('<H',0) for (n,k),v in zip(ty,r) if v is not None and k in 'sb')
def leaves(vals,n=4096):
    cur=[];c=0
    for v in vals:
        cur.append(v); c+=len(v)+8
        if c>=n: yield cur; cur=[];c=0
    if cur: yield cur
def comp(blobs):
    b=b''.join(blobs); z=sum(len(zlib.compress(b[i:i+65536],6)) for i in range(0,len(b),65536)); x=len(lzma.compress(b,preset=6)); return z,x
for w in sys.argv[1:]:
    ty,rows=load(w); N=len(rows)
    print(f'== {w}: {N} rows, {len(ty)} fields, {sum(v is not None for r in rows for v in r)/N:.1f} present')
    big=w=='posts'
    if big: # spill model: bodies apart
        print('  rows over 1 KiB with body inline:',sum(len(bits(ty,r,flc))>1024 for r in rows), ' body bytes',sum(len(r[-1].encode()) for r in rows))
        rows=[r[:-1]+[None] for r in rows]
    for name,fn in [('json',lambda r:js(ty,r)),('tlv-f8',lambda r:tlv(ty,r,fl8)),('tlv-fc',lambda r:tlv(ty,r,flc)),('bits-f8',lambda r:bits(ty,r,fl8)),('bits-fc',lambda r:bits(ty,r,flc)),('dir-fc',lambda r:dirr(ty,r,flc))]:
        v=[fn(r) for r in rows]; z,x=comp(v); print(f'  {name:8s} raw {sum(map(len,v))/N:7.1f} B/row  deflate64K {z/N:6.1f}  lzma {x/N:6.1f}')
    # pax: leaves of the same row sets, transposed
    for name,f in (('pax-f8',fl8),('pax-fc',flc)):
        out=[];i=0
        for l in leaves([bits(ty,r,f) for r in rows]):
            g=rows[i:i+len(l)];i+=len(l); o=bytearray()
            for j,(n,k) in enumerate(ty):
                o+=bytes(sum((g[a+b][j] is not None)<<b for b in range(min(8,len(g)-a))) for a in range(0,len(g),8))
                o+=b''.join(enc(k,r[j],f) for r in g if r[j] is not None)
            out.append(bytes(o))
        z,x=comp(out); print(f'  {name:8s} raw {sum(map(len,out))/N:7.1f} B/row  deflate64K {z/N:6.1f}  lzma {x/N:6.1f}')
