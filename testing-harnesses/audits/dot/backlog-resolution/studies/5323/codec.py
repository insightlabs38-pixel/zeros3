import pathlib,json,struct,gzip,hashlib
import zstandard as zs
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5323/out'
j=json.loads(gzip.decompress((base/'5311/out/oracle.json.gz').read_bytes()))
def uv(x):
 assert x>=0
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def readuv(b,p):
 x=0;s=0;start=p
 while p<len(b) and s<=63:
  v=b[p];p+=1;x|=(v&127)<<s
  if v<128:
   assert uv(x)==b[start:p];return x,p
  s+=7
 raise ValueError('truncated varint')
def encode(r,mode):
 # Exact source fixture and projection identity, not a native root receipt.
 meta={k:r[k] for k in ('family','label','name','rows','dim','sha256','sign_sha256')}
 head=json.dumps(meta,sort_keys=True,separators=(',',':')).encode()
 b=bytearray(b'VDR0'+uv(len(head))+head+uv(j['seed'])+uv(j['directions'])+uv(j['bins']))
 for a,z,e,counts in zip(r['lo'],r['hi'],r['error'],r['counts']):
  b.extend(struct.pack('>ddd',a,z,e))
  if mode=='fixed':
   for c in counts:b.extend(struct.pack('>Q',c))
  elif mode=='varint':
   for c in counts:b.extend(uv(c))
  else:
   i=0
   while i<len(counts):
    if counts[i]:b.extend(uv(counts[i]+1));i+=1
    else:
     end=i+1
     while end<len(counts)and counts[end]==0:end+=1
     b.extend(b'\x00'+uv(end-i));i=end
 b.extend(hashlib.sha256(b).digest());return bytes(b)
def decode(b,mode):
 assert b[:4]==b'VDR0'and hashlib.sha256(b[:-32]).digest()==b[-32:];q=b[:-32];p=4
 n,p=readuv(q,p);meta=json.loads(q[p:p+n]);p+=n;seed,p=readuv(q,p);dirs,p=readuv(q,p);bins,p=readuv(q,p);assert(seed,dirs,bins)==(j['seed'],j['directions'],j['bins'])
 lo=[];hi=[];err=[];allc=[]
 for d in range(dirs):
  a,z,e=struct.unpack('>ddd',q[p:p+24]);p+=24;lo.append(a);hi.append(z);err.append(e);c=[]
  while len(c)<bins:
   if mode=='fixed':c.append(struct.unpack('>Q',q[p:p+8])[0]);p+=8
   elif mode=='varint':v,p=readuv(q,p);c.append(v)
   else:
    v,p=readuv(q,p)
    if v==0:n,p=readuv(q,p);assert n>0 and n<=bins-len(c);c.extend([0]*n)
    else:c.append(v-1)
  assert sum(c)==meta['rows'];allc.append(c)
 assert p==len(q);return dict(meta,lo=lo,hi=hi,error=err,counts=allc)
rows=[]
for r in j['fixtures']:
 for mode in ('json','fixed','varint','zero-run'):
  if mode=='json':body=json.dumps(r,sort_keys=True,separators=(',',':')).encode();raw=body+hashlib.sha256(body).digest();assert json.loads(raw[:-32])==r
  else:raw=encode(r,mode);assert decode(raw,mode)==r
  g=gzip.compress(raw,compresslevel=9,mtime=0);z=zs.ZstdCompressor(level=3).compress(raw);assert gzip.decompress(g)==raw and zs.ZstdDecompressor().decompress(z)==raw
  rows.append({'file':r['name'],'mode':mode,'raw_bytes':len(raw),'gzip_bytes':len(g),'zstd3_bytes':len(z),'sha256':hashlib.sha256(raw).hexdigest()})
(out/'codec.json').write_text(json.dumps(rows,indent=2)+'\n')
for m in ('json','fixed','varint','zero-run'):print(m,{k:sum(x[k] for x in rows if x['mode']==m) for k in ('raw_bytes','gzip_bytes','zstd3_bytes')})
