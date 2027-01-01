"""Actual SuiteSparse pattern and signed-integer domains, lossless codec/geometry ablation."""
import collections,hashlib,io,json,pathlib,struct,sys
import scipy.io as sio,numpy as np,zstandard as zs
def uv(x):
 assert x>=0
 out=bytearray()
 while x>=128:out.append(x&127|128);x>>=7
 out.append(x);return bytes(out)
def readuv(b,i=0):
 val=0;s=0;at=i
 while i<len(b):
  x=b[i];i+=1;val|=(x&127)<<s
  if x<128:
   assert b[at:i]==uv(val);return val,i
  s+=7;assert s<=70
 raise ValueError('truncated')
def zig(x):return x*2 if x>=0 else -2*x-1
def unzig(x):return (x>>1)^-(x&1)
def width(v):
 for w in (1,2,4,8):
  if -(1<<(8*w-1))<=min(v)<=max(v)<(1<<(8*w-1)):return w
 raise OverflowError()
def packvals(v,w):return b''.join(x.to_bytes(w,'little',signed=True) for x in v)
def unpackvals(b,w):assert len(b)%w==0;return [int.from_bytes(b[i:i+w],'little',signed=True) for i in range(0,len(b),w)]
def palette(v):
 pal=sorted(set(v));w=width(pal);bits=(len(pal)-1).bit_length();lookup={x:i for i,x in enumerate(pal)}
 ob=bytearray();acc=0;n=0
 for x in v:
  acc|=lookup[x]<<n;n+=bits
  while n>=8:ob.append(acc&255);acc>>=8;n-=8
 if n:ob.append(acc)
 return bytes([w,bits])+uv(len(pal))+packvals(pal,w)+ob
def unpalette(b,n):
 w,bits=b[:2];k,i=readuv(b,2);pal=unpackvals(b[i:i+k*w],w);p=b[i+k*w:];assert len(p)==(bits*n+7)//8
 out=[];acc=0;avail=0;j=0
 for _ in range(n):
  while avail<bits:acc|=p[j]<<avail;avail+=8;j+=1
  x=acc&((1<<bits)-1);acc>>=bits;avail-=bits;assert x<k;out.append(pal[x])
 assert acc==0 and j==len(p)
 return out
def shuffle(b,w):return b''.join(b[i::w] for i in range(w))
def unshuffle(b,w):
 assert len(b)%w==0;n=len(b)//w
 return bytes(b[j*n+i] for i in range(n) for j in range(w))
z=zs.ZstdCompressor(level=3);d=zs.ZstdDecompressor()
def frame(coords,payload,mode,w=0):
 h=bytes([mode,w])+uv(len(coords))+coords
 b=h+payload;best=z.compress(b);shuffled=False
 if w:
  q=z.compress(h+shuffle(payload,w))
  if len(q)<len(best):best=q;shuffled=True
 raw=d.decompress(best);assert raw[:len(h)]==h
 dec=raw[len(h):];dec=unshuffle(dec,w) if shuffled else dec
 assert dec==payload
 # extra byte encodes the selected shuffle state
 return len(b)+1,len(best)+1
def digest(m,n,field,rows):
 h=hashlib.sha256(b'ZeroS3 typed sparse MM reference v1\0'+field.encode()+b'\0'+struct.pack('<QQ',m,n))
 for r,c,x in rows:h.update(struct.pack('<QQq',r,c,x))
 return h.hexdigest()
for p in sorted(pathlib.Path(sys.argv[1]).glob('*.mtx')):
 raw=p.read_bytes();it=iter(raw.decode('ascii').splitlines());hdr=next(it).lower().split();field,sym=hdr[3:];assert field in ('pattern','integer')
 lines=(l.split() for l in it if l and not l.lstrip().startswith('%'));m,n,count=map(int,next(lines));stored=[]
 for a in lines:
  r,c=int(a[0])-1,int(a[1])-1;v=1 if field=='pattern' else int(a[2]);assert 0<=r<m and 0<=c<n
  if sym!='general':assert r>=c
  stored.append((r,c,v))
 assert len(stored)==count
 rows=sorted(stored+[(c,r,v if sym=='symmetric' else -v) for r,c,v in stored if r!=c and sym!='general'])
 assert len({(r,c) for r,c,_ in rows})==len(rows)
 a=sio.mmread(io.BytesIO(raw)).tocoo();idx=np.lexsort((a.col,a.row));got=[(int(r),int(c),int(v)) for r,c,v in zip(a.row[idx],a.col[idx],a.data[idx])]
 assert rows==got and a.shape==(m,n)
 vals=[v for _,_,v in rows];print(json.dumps(dict(kind='identity',name=p.name,field=field,symmetry=sym,shape=[m,n],stored=count,expanded=len(rows),min=min(vals),max=max(vals),cardinality=len(set(vals)),sourceSHA=digest(m,n,field,rows),wireSHA=hashlib.sha256(raw).hexdigest(),exact=True),sort_keys=True),flush=True)
 for span in (8,64,512):
  groups=collections.defaultdict(list)
  for r,c,v in rows:groups[r//span].append((r,c,v))
  totals=collections.Counter();selected=collections.Counter();modes=collections.Counter();sample={(i*7919%m)//span for i in range(32)}
  for g,rr in groups.items():
   by=collections.defaultdict(list)
   for r,c,v in rr:by[r].append((c,v))
   coords=bytearray();prev=-1;v=[]
   for r,entries in by.items():
    coords+=uv(r%span+1 if prev<0 else r-prev)+uv(len(entries));prev=r;last=-1
    for c,x in entries:coords+=uv(c-last);last=c;v.append(x)
   if field=='pattern':
    arms={'structural':frame(coords,b'',0),'u8-one':frame(coords,b'\1'*len(v),1,1),'f32-one':frame(coords,struct.pack('<f',1.0)*len(v),2,4)}
   else:
    w=width(v);f64=packvals(v,8);fx=packvals(v,w);zz=b''.join(uv(zig(x)) for x in v);pal=palette(v)
    check=[];i=0
    while i<len(zz):x,i=readuv(zz,i);check.append(unzig(x))
    assert check==v and unpackvals(f64,8)==v and unpackvals(fx,w)==v and unpalette(pal,len(v))==v
    arms={'fixed64':frame(coords,f64,3,8),'minwidth':frame(coords,fx,4,w),'zigzag':frame(coords,zz,5),'palette':frame(coords,pal,6)}
    best=min(arms,key=lambda k:(arms[k][1],k));arms['adaptive']=arms[best];modes[best]+=1
   for arm,(rb,wb) in arms.items():
    totals[arm+'_raw']+=rb;totals[arm+'_wire']+=wb
    if g in sample:selected[arm]+=wb
  print(json.dumps(dict(kind='geometry',name=p.name,field=field,span=span,groups=len(groups),entries=len(rows),totals=totals,selected=selected,chosen=modes),sort_keys=True),flush=True)
# Exact signed64 endpoint controls separate from genuine integer data.
v=[-(1<<63),-1,0,1,(1<<63)-1]*13
assert unpalette(palette(v),len(v))==v and unpackvals(packvals(v,8),8)==v
print(json.dumps(dict(kind='signed-endpoints',count=len(v),exact=True),sort_keys=True))
