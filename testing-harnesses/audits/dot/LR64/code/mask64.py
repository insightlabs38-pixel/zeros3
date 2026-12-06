"""Read native CLR1 shape and payload lanes captured under LR63, without parsing CLR."""
from pathlib import Path
import sys,hashlib
src,dst=map(Path,sys.argv[1:])
def get(b,p):
 n=0
 for j in range(10):
  if p==len(b): raise ValueError("short varint")
  c=b[p];p+=1;n|=(c&127)<<(j*7)
  if c<128:return n,p
 raise ValueError("long varint")
def recover(raw,shape,lane):
 m,k=get(shape,0); meta=shape[k:k+m]
 if len(meta)!=m or meta[:4]!=b"CLR1":raise ValueError("metadata")
 size,k=get(meta,6); n,k=get(meta,k)
 if size!=len(raw) or n>16:raise ValueError("size")
 blocks=[];prev=0; exc=0
 for _ in range(n):
  off,k=get(meta,k); length,k=get(meta,k)
  if off<prev or off+length>size:raise ValueError("range")
  blocks.append((off,length));prev=off+length;exc+=length
 if len(meta)-k!=exc or len(lane)+exc!=size:raise ValueError("geometry")
 rid,pid = 0,0
 out=bytearray(size)
 i=k
 for off,n in blocks:
  span=off-rid
  out[rid:off]=lane[pid:pid+span];pid+=span
  if meta[i:i+n]!=raw[off:off+n]:raise ValueError("excised region receipt")
  i+=n;rid=off+n
 out[rid:]=lane[pid:]
 return bytes(out),exc
if __name__=='__main__':
 print('fixture\tbytes\texcised\tchanged\tsha256')
 for p in sorted(src.glob('*.dll')):
  raw=(p/'raw').read_bytes()
  norm,e=recover(raw,(p/'shape').read_bytes(),(p/'lane00').read_bytes())
  q=dst/p.name;q.mkdir(parents=True,exist_ok=True)
  (q/'raw').write_bytes(raw);(q/'mask').write_bytes(norm)
  print(p.name,len(raw),e,sum(a!=b for a,b in zip(raw,norm)),hashlib.sha256(norm).hexdigest(),sep='\t')
