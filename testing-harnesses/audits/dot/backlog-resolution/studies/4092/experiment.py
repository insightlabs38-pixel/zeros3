import pathlib,sys,json,random,hashlib,bisect,collections,statistics,importlib.util,contextlib,io
import numpy as np,zstandard as zstd,zlib
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def main(root,src):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(src))
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4088/out/result.json'));out=[]
 for f in receipt['shared'][0]:
  b=(root/f['path']).read_bytes();assert x.sha(b)==f['sha'];raw=x.restore(b);mode=b[4];n,start=x.readuv(b,5);assert n==len(raw);rng=random.Random(4092);checks=[];exceptions=[]
  if mode==1:
   packedEnd=start+(n+3)//4;ne,p=x.readuv(b,packedEnd);exceptionStart=p;prev=0;restart=[]
   for i in range(ne):
    if i%32==0:restart.append((prev,p,i))
    d,q=x.readuv(b,p);at=prev+d;exceptions.append((at,b[q],p,q+1));prev=at;p=q+1
   assert p==len(b)
   # Index uses actual first exception position to locate the last group that
   # starts no later than request start, with exact previous coordinate.
   index=[(exceptions[i][0],prev,p,i)for prev,p,i in restart]
   points=[v[0]for v in index]
   for sz in (4096,65536):
    sz=min(n,sz);costs=[]
    for i in range(32):
     lo=rng.randrange(n-sz+1)if i>1 else (0 if i==0 else n-sz);hi=lo+sz
     l0=lo//4;h0=(hi+3)//4;q=np.frombuffer(b[start+l0:start+h0],dtype=np.uint8);decoded=np.empty(len(q)*4,dtype=np.uint8);lut=np.frombuffer(b'ACGT',dtype=np.uint8)
     for j in range(4):decoded[j::4]=lut[(q>>(6-2*j))&3]
     got=bytearray(decoded[lo-l0*4:hi-l0*4].tobytes())
     k=bisect.bisect_right(points,lo)-1
     if k<0:k=0
     p0=exceptionStart;prev=0;count=0
     if index:_,prev,p0,count=index[k]
     p=p0
     while count<ne:
      d,q0=x.readuv(b,p);at=prev+d;byte=b[q0];p=q0+1;count+=1;prev=at
      if at>=hi:break
      if at>=lo:got[at-lo]=byte
     assert bytes(got)==raw[lo:hi];costs.append((h0-l0+p-p0,p-p0))
    checks.append({'request':sz,'meanLogical':round(statistics.mean(a for a,b in costs),2),'p95Logical':sorted(a for a,b in costs)[29],'meanException':round(statistics.mean(b for a,b in costs),2),'indexBytes':len(index)*24})
  else:ne=0
  comp={}
  for codec,enc in [('zstd3',lambda b:zstd.ZstdCompressor(level=3).compress(b)),('zstd9',lambda b:zstd.ZstdCompressor(level=9).compress(b)),('deflate6',lambda b:zlib.compress(b,6))]:
   comp[codec]=[len(enc(raw)),len(enc(b))]
  out.append({'record':f['sha'],'rawBytes':n,'packedBytes':len(b),'mode':mode,'exceptions':ne,'ranges':checks,'compressed':comp})
 print(json.dumps({'records':out,'note':'exact logical encoded spans with resident modeled exception restart index; no native physical I/O or compressed chunk amplification claims'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
