"""Independent exact ordered HDF5 raw/shuffle/deflate/Fletcher32 physical pipelines."""
import pathlib,sys,json,hashlib,zlib,struct,math
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
def fletcher(b):
 a=c=0
 for i in range(0,len(b),2):
  w=(b[i]<<8)|(b[i+1] if i+1<len(b) else 0);a+=w;c+=a;a=(a&65535)+(a>>16);c=(c&65535)+(c>>16)
 a=(a&65535)+(a>>16);c=(c&65535)+(c>>16);return struct.pack('<I',(c<<16)|a)
def unshuffle(b,k):
 n=len(b)//k;p=bytearray(len(b))
 for j in range(k):p[j:n*k:k]=b[j*n:(j+1)*n]
 p[n*k:]=b[n*k:];return bytes(p)
def shuffle(b,k):
 n=len(b)//k;return b''.join(b[j:n*k:k] for j in range(k))+b[n*k:]
rows=[]
for q in json.load(open('studies/4484/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];chunks=[]
 for c in q['chunks']:
  z=b[c['offset']:c['offset']+c['wireBytes']];assert sha(z)==c['wireSHA'];active=[f for j,f in enumerate(q['filters']) if not c['mask']&(1<<j)]
  if any(f['id'] not in (1,2,3) for f in active):chunks.append(dict(coordinates=c['coordinates'],held=True));continue
  v=z;trace=[];odd=0
  for f in reversed(active):
   k=f['id']
   if k==3:assert len(v)>=5 and fletcher(v[:-4])==v[-4:];odd+=len(v[:-4])%2;v=v[:-4]
   elif k==1:
    d=zlib.decompressobj();v=d.decompress(v)+d.flush();assert d.eof and not d.unused_data and not d.unconsumed_tail
   elif k==2:v=unshuffle(v,f['params'][0])
   trace.append(dict(id=k,bytes=len(v),sha=sha(v)))
  assert len(v)==c['rawBytes'] and sha(v)==c['rawSHA'];raw=v
  for f in active:
   k=f['id']
   if k==1:v=zlib.compress(v,f['params'][0])
   elif k==2:v=shuffle(v,f['params'][0])
   elif k==3:v+=fletcher(v)
  chunks.append(dict(coordinates=c['coordinates'],held=False,canonicalExact=v==z,rawSHA=sha(raw),trace=trace,oddFletcher=odd,originalBytes=len(z),forwardBytes=len(v)))
 rows.append(dict(file=q['file'],chunks=chunks))
allc=[c for r in rows for c in r['chunks']];print(json.dumps(dict(rows=rows,qualified=sum(not c['held'] for c in allc),held=sum(c['held'] for c in allc),canonicalExact=sum(c.get('canonicalExact',False) for c in allc),oddFletcher=sum(c.get('oddFletcher',0) for c in allc),wireBytes=sum(c.get('originalBytes',0) for c in allc)),separators=(',',':')))
