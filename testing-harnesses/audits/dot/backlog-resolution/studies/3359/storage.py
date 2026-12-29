import pathlib,sys,struct,hashlib,json,numpy as np,zstandard as zz,time
root=pathlib.Path(sys.argv[1]);m=json.load(open('studies/3358/out/source.json'));z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);dec=zz.ZstdDecompressor()
def uv(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return b
def rd(b,p):
 v=0;s=0
 while True:
  x=b[p];p+=1;v|=(x&127)<<s
  if x<128:return v,p
  s+=7;assert s<64
def load(f):
 b=(root/f['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==f['sha'];n,d,w=struct.unpack_from('<III',b);at=12;rows=[]
 for i in range(n):
  k=struct.unpack_from('<I',b,at)[0];at+=4;r=[]
  for j in range(k):c=struct.unpack_from('<I',b,at)[0];at+=4;v=b[at:at+w];at+=w;r.append((c,v))
  assert all(a[0]<v[0]for a,v in zip(r,r[1:]));rows.append(r)
 assert at==len(b);return rows,d,w
def shuffle(v,w):return np.frombuffer(v,dtype='u1').reshape(-1,w).T.copy().tobytes()
def unshuffle(v,w):return np.frombuffer(v,dtype='u1').reshape(w,-1).T.copy().tobytes()
def framed(coords,values,w):
 raw=struct.pack('<II',len(coords),len(values)//w)+coords+values;sh=struct.pack('<II',len(coords),len(values)//w)+coords+shuffle(values,w);a=z.compress(raw);b=z.compress(sh)
 assert dec.decompress(a)==raw;v=dec.decompress(b);assert v[:8+len(coords)]==raw[:8+len(coords)] and unshuffle(v[8+len(coords):],w)==values
 return len(a),len(b)
results=[]
for o in m:
 src,d,w=load(o['files'][0]);qs,qd,qw=load(o['files'][1]);assert d==qd and w==qw;n=len(src);normraw=bytearray();prev=-1
 for row,r in enumerate(src):
  if not r:continue
  vals=[float(struct.unpack('<f' if w==4 else '<d',x)[0]).as_integer_ratio()for _,x in r];e=min(-(v.bit_length()-1)for _,v in vals);a=sum((n<<( -(v.bit_length()-1)-e))**2 for n,v in vals);e*=2
  if a==0:continue
  t=(a&-a).bit_length()-1;a>>=t;e+=t;mag=a.to_bytes((a.bit_length()+7)//8,'big');normraw+=uv(row-prev)+uv((e<<1) if e>=0 else ((-e<<1)-1))+uv(len(mag))+mag;prev=row
 nw=z.compress(normraw);assert dec.decompress(nw)==normraw;rowmodels=[]
 for block in (32,128):
  cost=[0,0,0,0]
  for i in range(0,n,block):
   part=src[i:i+block];dense=np.zeros((len(part),d),dtype='<u'+str(w));coords=bytearray();values=bytearray()
   for j,r in enumerate(part):
    coords+=uv(len(r));prev=-1
    for c,v in r:coords+=uv(c-prev);prev=c;values+=v;dense[j,c]=int.from_bytes(v,'little')
   raw=dense.tobytes();z0=z.compress(raw);z1=z.compress(shuffle(raw,w));assert dec.decompress(z0)==raw and unshuffle(dec.decompress(z1),w)==raw
   a,b=framed(coords,values,w);cost[0]+=len(z0)+112;cost[1]+=len(z1)+112;cost[2]+=a+112;cost[3]+=b+112
  rowmodels.append(dict(block=block,dense=cost[0],dense_shuffle=cost[1],csr=cost[2],csr_shuffle=cost[3]))
 posts=[[]for _ in range(d)]
 for i,r in enumerate(src):
  for c,v in r:posts[c].append((i,v))
 colmodels=[]
 for span in (8,32,128):
  frames=[];tot=[0,0];recon=[[]for _ in src]
  for c in range(0,d,span):
   coord=bytearray();values=bytearray()
   for j in range(c,min(c+span,d)):
    post=posts[j];coord+=uv(len(post));prev=-1
    for i,v in post:coord+=uv(i-prev);prev=i;values+=v
   a,b=framed(coord,values,w);frames.append((a,b));tot[0]+=a+112;tot[1]+=b+112
   p=0;vi=0
   for j in range(c,min(c+span,d)):
    cnt,p=rd(coord,p);prev=-1
    for k in range(cnt):
     delta,p=rd(coord,p);prev+=delta;recon[prev].append((j,bytes(values[vi:vi+w])));vi+=w
   assert p==len(coord) and vi==len(values)
  assert recon==src
  for nq in (1,8,32):
   needed={c//span for r in qs[:nq]for c,v in r};reads=[sum(frames[i][j]for i in needed)for j in (0,1)];meta=len(frames)*112+256;colmodels.append(dict(span=span,nq=nq,raw_stored=tot[0]+len(nw)+256,shuffle_stored=tot[1]+len(nw)+256,raw_cold=reads[0]+meta+len(nw),shuffle_cold=reads[1]+meta+len(nw),raw_retained_query=reads[0],shuffle_retained_query=reads[1],groups_read=len(needed),groups_total=len(frames)))
 results.append(dict(corpus=o['corpus'],mode=o['mode'],rows=n,dimensions=d,raw_dense=n*d*w,exact_norm_frame=len(nw),row_models=rowmodels,col_models=colmodels))
print(json.dumps(results,indent=2))
