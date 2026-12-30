import pathlib,struct,sys,json,csv,hashlib,math,numpy as np,zstandard as zz,random
csv.field_size_limit(512*1024)
sha=lambda b:hashlib.sha256(b).hexdigest()
z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);dec=zz.ZstdDecompressor()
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
def packed(a,w):
 if not w:return b''
 v=0;n=0;o=bytearray()
 for x in a:
  assert 0<=x<1<<w;v|=x<<n;n+=w
  while n>=8:o.append(v&255);v>>=8;n-=8
 if n:o.append(v)
 return bytes(o)
def unpacked(b,n,w):
 if not w:return [0]*n
 v=0;bits=0;at=0;out=[]
 for _ in range(n):
  while bits<w:v|=b[at]<<bits;at+=1;bits+=8
  out.append(v&((1<<w)-1));v>>=w;bits-=w
 assert at==len(b) and v==0
 return out
def encode_row(c,dim,mode):
 n=len(c);out=bytearray(uv(n))
 if not n:return out
 if mode=='fixed':return out+struct.pack('<'+'I'*n,*c)
 d=[c[0]]+[c[i]-c[i-1]-1 for i in range(1,n)]
 if mode=='varint':
  for x in d:out+=uv(x)
 elif mode=='for':
  w=max(d).bit_length();out.append(w);out+=packed(d,w)
 else:
  w=max(0,(dim//n).bit_length()-1);out.append(w);out+=packed([x&((1<<w)-1)for x in c],w);hi=bytearray(((c[-1]>>w)+n+7)//8)
  for i,x in enumerate(c):j=(x>>w)+i;hi[j//8]|=1<<(j%8)
  out+=uv(len(hi))+hi
 return out
def decode_rows(p,nrows,dim,mode):
 out=[];at=0
 for _ in range(nrows):
  n,at=rd(p,at)
  if not n:out.append([]);continue
  if mode=='fixed':c=list(struct.unpack_from('<'+'I'*n,p,at));at+=4*n
  elif mode=='varint':
   d=[]
   for i in range(n):x,at=rd(p,at);d.append(x)
   c=[d[0]]
   for x in d[1:]:c.append(c[-1]+x+1)
  elif mode=='for':
   w=p[at];at+=1;k=(n*w+7)//8;d=unpacked(p[at:at+k],n,w);at+=k;c=[d[0]]
   for x in d[1:]:c.append(c[-1]+x+1)
  else:
   w=p[at];at+=1;k=(n*w+7)//8;lo=unpacked(p[at:at+k],n,w);at+=k;hn,at=rd(p,at);high=p[at:at+hn];at+=hn;hi=[8*i+j for i,b in enumerate(high)for j in range(8)if b&(1<<j)];assert len(hi)==n;c=[((v-i)<<w)|lo[i] for i,v in enumerate(hi)]
  assert all(0<=v<dim for v in c) and all(x<y for x,y in zip(c,c[1:]));out.append(c)
 assert at==len(p);return out
def load_file(p,expect):
 b=p.read_bytes();assert sha(b)==expect;n,d,w=struct.unpack_from('<III',b);at=12;rows=[]
 for i in range(n):
  k=struct.unpack_from('<I',b,at)[0];at+=4;cs=[];vs=bytearray()
  for j in range(k):c=struct.unpack_from('<I',b,at)[0];at+=4;cs.append(c);vs+=b[at:at+w];at+=w
  rows.append((cs,bytes(vs)))
 assert at==len(b);return d,w,rows
def load_pg(path):
 rows=[];dim=0
 for x in csv.DictReader(open(path)):
  b=bytes.fromhex(x['wire']);d,n,_=struct.unpack_from('>III',b);assert not dim or d==dim;dim=d;c=list(struct.unpack_from('>'+str(n)+'I',b,12));v=np.frombuffer(b[12+4*n:],dtype='>u4').astype('<u4').tobytes();rows.append((c,v))
 return dim,4,rows
def compare(name,dim,w,rows):
 n=len(rows);res=[];raw_total=sum(len(c)*4+len(v)for c,v in rows)
 for block in (16,64,128):
  for mode in ('fixed','varint','for','ef'):
   metrics={k:[] for k in ('rawvalues','shufflevalues')};coord_raw=0
   for i in range(0,n,block):
    rs=rows[i:i+block];c=b''.join(encode_row(a,dim,mode)for a,v in rs);vals=b''.join(v for a,v in rs);decoded=decode_rows(c,len(rs),dim,mode);assert decoded==[a for a,v in rs];coord_raw+=len(c)
    for sh,k in [(False,'rawvalues'),(True,'shufflevalues')]:
     v=np.frombuffer(vals,dtype='u1').reshape(-1,w).T.copy().tobytes() if sh else vals
     wire=z.compress(struct.pack('<II',len(c),len(v))+c+v);raw=dec.decompress(wire);cn,vn=struct.unpack_from('<II',raw);assert cn==len(c) and vn==len(v) and raw[8:8+cn]==c
     got=raw[8+cn:];got=np.frombuffer(got,dtype='u1').reshape(w,-1).T.copy().tobytes() if sh else got;assert got==vals
     metrics[k].append(len(wire))
   # Prospectively deterministic heldout single and batch row selection.
   rng=random.Random(1509);queries=[rng.randrange(n)for _ in range(32)];meta=256+112*len(metrics['rawvalues'])
   for k,frames in metrics.items():
    res.append(dict(block=block,mode=mode,values=k,coordinateRaw=coord_raw,stored=sum(frames)+meta,meanSingleCold=meta+sum(frames[x//block]for x in queries)/32,selected32Cold=meta+sum(frames[x]for x in {q//block for q in queries})))
 return dict(name=name,dimension=dim,width=w,rows=n,nnz=sum(len(c)for c,v in rows),rawValuesAndCoords=raw_total,models=res)
base=pathlib.Path(sys.argv[1]);pg=pathlib.Path(sys.argv[2]);pg2=pathlib.Path(sys.argv[3]);out=[]
for o in json.load(open('studies/3358/out/source.json')):
 f=o['files'][0];out.append(compare(o['corpus']+'-'+o['mode'],*load_file(base/f['file'],f['sha'])))
for name in ('kos','nips'):out.append(compare('pg-real-'+name,*load_pg(pg/name/'oracle.csv')))
for name in ('a','b','c'):out.append(compare('pg-mutation-'+name,*load_pg(pg2/name/'oracle.csv')))
print(json.dumps(out,separators=(',',':')))
