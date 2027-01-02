# Model of posting layouts (not the engine): bytes of sorted postings, front-coded as map nodes are, and deflated in 4 KiB nodes.
import sys,json,hashlib,zlib
MAXV=200
def enc(v):
    if v is None: return b'\x02'
    if v is True: return b'\x3b'
    if v is False: return b'\x3a'
    if isinstance(v,(int,float)): return b'\x34'+repr(v).encode()[:12]
    if v=={}: return b'\x07'
    if v==[]: return b'\x09'
    b=v.encode()
    return b'\x05'+(b+b'\0' if len(b)<=MAXV else b[:MAXV]+b'\0\xfe'+hashlib.sha256(b).digest()[:16])
def walk(v,path,pos,out):
    if isinstance(v,dict) and v:
        for k,x in v.items(): walk(x,path+'/'+k,pos,out)
    elif isinstance(v,list) and v:
        for i,x in enumerate(v): walk(x,path+'/~*',pos+bytes([0x21,i&255] if i else [0x20]),out)
    else: out.append((path,enc(v),pos))
def uv(n): return 1 if n<128 else 2 if n<16384 else 3
def size(keys):
    keys=sorted(set(keys)); raw=fc=z=0; prev=b''; node=b''; n=0
    for k in keys:
        m=min(len(k),len(prev)); s=0
        if k[:m]==prev[:m]: s=m
        else:
            while k[s]==prev[s]: s+=1
        if n==0: s=0
        e=bytes([s&127,(len(k)-s)&127])+k[s:]+b'\x02\x01'
        raw+=len(k); fc+=uv(s)+uv(len(k)-s)+len(k)-s+2; node+=e; n+=len(k); prev=k
        if n>4096: z+=len(zlib.compress(node,1)); node=b''; n=0
    z+=len(zlib.compress(node,1)) if node else 0
    return len(keys),raw,fc,z
def load(f): return {k['k']:k['v'] for k in map(json.loads,open(f))}
docs=load(sys.argv[1]); src=sum(len(json.dumps(d)) for d in docs.values())
posts=[]
for k,d in docs.items():
    o=[]; walk(d,'',b'',o); kb=k.encode()+b'\0'; posts+=[(p,v,kb,i) for p,v,i in o]
ids={p:i for i,p in enumerate(sorted({p[0] for p in posts}))}
print(sys.argv[1],'docs',len(docs),'json MB',round(src/1e6,1),'paths',len(ids),'postings/doc',round(len(posts)/len(docs),1))
H={p:hashlib.sha256(p.encode()).digest()[:8] for p in ids}
def u(i): return bytes([0x20+(i.bit_length()+7)//8])+i.to_bytes((i.bit_length()+7)//8,'big')
for name,f in {'path spelled, positions':lambda p,v,k,i:p.encode()+b'\0'+v+k+i,'path hash 8, positions':lambda p,v,k,i:H[p]+v+k+i,
  'path number, positions':lambda p,v,k,i:u(ids[p])+v+k+i,'path spelled, document only':lambda p,v,k,i:p.encode()+b'\0'+v+k}.items():
    n,raw,fc,z=size([f(*x) for x in posts]); print(f'{name:30} rows {n:8} raw {raw/1e6:7.1f} front-coded {fc/1e6:6.1f} deflated {z/1e6:6.1f} MB')
