import ctypes as ct,ctypes.util,gzip,hashlib,json,pathlib,struct,bisect,time,collections
import numpy as np,zstandard as zstd
P=pathlib.Path(__file__).resolve().parents[2]
lib=ct.CDLL(ctypes.util.find_library('lz4'));lib.LZ4_versionString.restype=ct.c_char_p
lib.LZ4_compressBound.argtypes=[ct.c_int];lib.LZ4_compressBound.restype=ct.c_int
lib.LZ4_compress_default.argtypes=[ct.c_void_p,ct.c_void_p,ct.c_int,ct.c_int];lib.LZ4_compress_default.restype=ct.c_int
lib.LZ4_decompress_safe.argtypes=[ct.c_void_p,ct.c_void_p,ct.c_int,ct.c_int];lib.LZ4_decompress_safe.restype=ct.c_int
zc=zstd.ZstdCompressor(level=3,write_checksum=True);zd=zstd.ZstdDecompressor()
def lz4(raw):
 dst=ct.create_string_buffer(lib.LZ4_compressBound(len(raw)));n=lib.LZ4_compress_default(raw,dst,len(raw),len(dst));assert n>0;b=dst.raw[:n]
 restored=ct.create_string_buffer(len(raw));assert lib.LZ4_decompress_safe(b,restored,len(b),len(raw))==len(raw) and restored.raw==raw
 i=out=0;offsets=[]
 def length(v):
  nonlocal i
  if v==15:
   while True:
    x=b[i];i+=1;v+=x
    if x!=255:break
  return v
 while i<len(b):
  tok=b[i];i+=1;n=length(tok>>4);i+=n;out+=n
  if i==len(b):break
  off=struct.unpack_from('<H',b,i)[0];i+=2;assert 1<=off<=out
  n=length(tok&15)+4;out+=n;offsets.append(off)
 assert out==len(raw) and i==len(b)
 return offsets
def pack(seq,widths):
 acc=bits=0;out=bytearray()
 for x,w in zip(seq,widths):
  assert w>=0 and 0<=x<(1<<w);acc|=x<<bits;bits+=w
  while bits>=8:out.append(acc&255);acc>>=8;bits-=8
 if bits:out.append(acc&255)
 return bytes(out)
def unpack(b,widths):
 out=[];acc=bits=i=0
 for w in widths:
  while bits<w:assert i<len(b);acc|=b[i]<<bits;i+=1;bits+=8
  out.append(acc&((1<<w)-1));acc>>=w;bits-=w
 assert i==len(b) and acc==0
 return out
def fixed(v):
 classes=[x.bit_length()-1 for x in v];res=[x-(1<<k)for x,k in zip(v,classes)]
 ids=pack(classes,[4]*len(v));off=pack(res,classes)
 assert [((1<<k)+x)for k,x in zip(unpack(ids,[4]*len(v)),unpack(off,classes))]==v
 z=zc.compress(bytes(classes));q=list(zd.decompress(z));assert [(1<<k)+x for k,x in zip(q,unpack(off,q))]==v
 return {'fixed-id':len(ids)+len(off)+5,'zstd-class':len(z)+len(off)+9}
def fit(v):
 u,w=np.unique(v,return_counts=True);n=len(u);pre=np.r_[0,np.cumsum(w)]
 boundaries={0,n}
 if n<=96:boundaries.update(range(n+1))
 else:
  for q in np.linspace(0,pre[-1],97):boundaries.add(min(n,int(np.searchsorted(pre,q))))
  for z in range(16):boundaries.add(int(np.searchsorted(u,1<<z)))
 B=np.asarray(sorted(boundaries));M=len(B)
 cost=np.full((M,M),np.inf)
 for i in range(M-1):
  j=np.arange(i+1,M);width=np.ceil(np.log2(u[B[j]-1]-u[B[i]]+1)).astype(int);cost[i,j]=(pre[B[j]]-pre[B[i]])*width
 dp=np.full(M,np.inf);dp[0]=0;parents=[];best={}
 for k in range(1,min(32,M-1)+1):
  z=dp[:,None]+cost;parent=np.argmin(z,axis=0);dp=z[parent,np.arange(M)];parents.append(parent)
  if k in (4,8,16,32) or k==M-1:
   p=M-1;segs=[]
   for j in range(k-1,-1,-1):
    a=int(parents[j][p]);segs.append((int(u[B[a]]),int(u[B[p]-1])));p=a
   assert p==0;segs=segs[::-1];best[k]=segs
 return best
def adaptive(v,groups):
 k=len(groups);w=(k-1).bit_length();maxima=[b for a,b in groups]
 ids=[bisect.bisect_left(maxima,x)for x in v];assert all(groups[i][0]<=x<=groups[i][1]for i,x in zip(ids,v))
 widths=[(b-a).bit_length()for a,b in groups];rr=[x-groups[i][0]for i,x in zip(ids,v)]
 header=struct.pack('<IB',len(v),k)+b''.join(struct.pack('<HB',a,z)for (a,_),z in zip(groups,widths));a=pack(ids,[w]*len(v));b=pack(rr,[widths[i]for i in ids])
 q,k0=struct.unpack_from('<IB',header);assert q==len(v) and k0==k;table=[struct.unpack_from('<HB',header,5+3*i)for i in range(k)];ni=unpack(a,[w]*q);nr=unpack(b,[table[i][1]for i in ni]);assert [table[i][0]+v for i,v in zip(ni,nr)]==v
 return len(header)+len(a)+len(b)
def explicit(v):
 recent=[];out=[]
 for x in v:
  if x not in recent:out.append(x)
  else:recent.remove(x)
  recent.insert(0,x);recent=recent[:3]
 return out
man=json.load(open(P/'studies/5383/out/manifest.json'));raw=pathlib.Path('/tmp/zs-frontier5383/pages.bin').read_bytes();assert hashlib.sha256(raw).hexdigest()==man['payload_sha']
pages=[]
for row in man['rows']:
 if row['page']%3==0 or row['family']=='weather-time':pages.append((row['family'],str(row['page']),raw[row['offset']:row['offset']+row['size']]))
for name,path,unzip in [('owner-go',P/'owner259/zeros3.go',False),('pypi-json',P/'fixtures/pypi4979/events.jsonl.gz',True),('go-elf',pathlib.Path('/tmp/zs-go1275/go/bin/go'),False),('tlc-parquet',pathlib.Path('/tmp/zs-tlc5398/yellow_tripdata_2025-01.parquet'),False)]:
 b=gzip.open(path,'rb').read()if unzip else path.read_bytes();n=(len(b)+65535)//65536
 for i in np.unique(np.linspace(0,n-1,min(n,24),dtype=int)):pages.append((name,str(i),b[i*65536:(i+1)*65536]))
results=[]
for family,key,b in pages:
 offsets=lz4(b)
 for mode,v in [('all',offsets),('last3-explicit',explicit(offsets))]:
  if not v:continue
  sizes=fixed(v);start=time.perf_counter_ns()
  for k,groups in fit(v).items():sizes[f'adaptive{k}']=adaptive(v,groups)
  elapsed=time.perf_counter_ns()-start
  results.append(dict(family=family,page=key,source_sha=hashlib.sha256(b).hexdigest(),mode=mode,n=len(v),sizes=sizes,fit_ns=elapsed))
out=dict(lib=lib.LZ4_versionString().decode(),results=results)
(P/'studies/5408/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('actual pages',len(pages),'nonempty arms',len(results),'offsets',sum(r['n']for r in results))
for mode in ('all','last3-explicit'):
 for fam in sorted({r['family']for r in results}):
  q=[x for x in results if x['mode']==mode and x['family']==fam]
  if q:print(mode,fam,len(q),sum(x['n']for x in q),sum(x['sizes']['fixed-id']for x in q),sum(x['sizes']['zstd-class']for x in q),sum(min([v for k,v in x['sizes'].items()if k.startswith('adaptive')]or[x['sizes']['fixed-id']])for x in q))
