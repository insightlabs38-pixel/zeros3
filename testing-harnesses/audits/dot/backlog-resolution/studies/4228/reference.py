import pathlib,sys,json,hashlib,struct
import numpy as np,pyarrow as pa
roots=list(map(pathlib.Path,sys.argv[1:3]));fs=json.loads(pathlib.Path('studies/4223/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def z(b):return len(pa.compress(b,'zstd')) if b else 0
def u(n):
 b=[]
 while n>=128:b.append(n&127|128);n>>=7
 b.append(n);return bytes(b)
def coords(a,lo,hi,g):return ((np.clip(a,lo,hi).astype(np.int64)-lo)*(g-1))//np.maximum(hi-lo,1)
def code(c,g):return (c[:,0]*g+c[:,1])*g+c[:,2]
def encode(ids,g):
 bit=bytearray((g*g*g+7)//8)
 for i in ids:bit[int(i)//8]|=1<<(int(i)%8)
 b=bytearray();prev=0
 for i in ids:i=int(i);b+=u(i-prev);prev=i
 sparse=u(len(ids))+bytes(b)
 if len(sparse)<len(bit):return b'\x01'+sparse
 return b'\x00'+bytes(bit)
out=[]
for f in fs:
 root=roots[int(f['derived'])];raw=(root/f['file']).read_bytes();assert sha(raw)==f['sourceSHA'];n,w=f['rows'],f['width'];off=struct.unpack_from('<I',raw,96)[0]
 rows=np.ndarray((n,w),dtype='u1',buffer=raw,offset=off) if n else np.zeros((0,w),dtype='u1')
 xyz=np.ndarray((n,3),dtype='<i4',buffer=raw,offset=off,strides=(w,4)) if n else np.zeros((0,3),dtype='<i4')
 modes=[]
 for width in (128,1024,4096):
  for grid in (4,8,16):
   gs=[];directory=bytearray();maxbytes=0
   for a in range(0,n,width):
    b=min(a+width,n);v=xyz[a:b].astype(np.int64);lo=v.min(axis=0);hi=v.max(axis=0);c=np.unique(code(coords(v,lo,hi,grid),grid))
    d=encode(c,grid);directory+=u(len(d))+d;maxbytes=max(maxbytes,len(d))
    cells=np.stack([c//(grid*grid),(c//grid)%grid,c%grid],axis=1)
    gs.append((a,b,lo,hi,cells))
   qr=[]
   for q in f['queries']:
    lo=np.array(q['min'],dtype=np.int64);hi=np.array(q['max'],dtype=np.int64);old=0;new=0;selected=[];oldg=newg=0
    for a,b,mi,ma,cells in gs:
     if not np.all((mi<=hi)&(ma>=lo)):continue
     old+=b-a;oldg+=1
     x=coords(lo,mi,ma,grid);y=coords(hi,mi,ma,grid)
     if not np.any(np.all((cells>=x)&(cells<=y),axis=1)):continue
     new+=b-a;newg+=1
     v=xyz[a:b];idx=np.flatnonzero(np.all((v>=lo)&(v<=hi),axis=1))+a;selected.extend(idx)
    digest=hashlib.sha256()
    for k in selected:k=int(k);digest.update(struct.pack('<Q',k));digest.update(rows[k].tobytes())
    assert len(selected)==q['outputRows'] and digest.hexdigest()==q['ordinalRowSHA'];assert new<=old
    qr.append(dict(mode=q['mode'],oldBytes=old*w,newBytes=new*w,oldGroups=oldg,newGroups=newg))
   modes.append(dict(width=width,grid=grid,groups=len(gs),additionalRaw=len(directory),additionalZstd=z(directory),maxEntry=maxbytes,queries=qr))
 out.append(dict(file=f['file'],derived=f['derived'],rows=n,rawBytes=n*w,modes=modes))
print(json.dumps(out,separators=(',',':')))
