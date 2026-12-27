import sys,pathlib,hashlib,json,gzip,tarfile,io,random,collections,numpy as np
w=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2])
def sha(b):return hashlib.sha256(b).hexdigest()
def inspect(b):
 a=np.frombuffer(b,dtype=np.uint8);n=len(a);result={};rng=random.Random(2383)
 for width in (64,256,1024,4096):
  k=n//width
  if k==0:continue
  aa=a[:k*width].reshape(k,width);first=np.zeros(k,dtype=np.uint8);by={}
  for p in (1,2,3,4,8,16,32):
   mask=np.all(aa[:,p:]==aa[:,:-p],axis=1)
   by[str(p)]=int(mask.sum());first[(first==0)&mask]=p
  good=np.flatnonzero(first);none=np.flatnonzero(first==0)
  for j in (rng.sample(good.tolist(),min(32,len(good)))+rng.sample(none.tolist(),min(32,len(none)))):
   x=b[j*width:(j+1)*width];want=next((p for p in (1,2,3,4,8,16,32) if x[p:]==x[:-p]),0);assert want==first[j]
  result[str(width)]=dict(windows=k,periodic=int(len(good)),periodic_fraction=round(len(good)/k,7),first_period=dict(collections.Counter(map(int,first[good]))),period_counts=by,complete_bytes=int(len(good))*width,tail=n-k*width)
 # Exact maximal runs and union coverage by all eligible periods, do not claim aligned skip eligibility.
 for threshold in (64,256,1024,4096):
  ranges=[];cross=0;counts={}
  for p in (1,2,3,4,8,16,32):
   if n<=p:continue
   eq=a[p:]==a[:-p];edges=np.flatnonzero(np.diff(np.r_[False,eq,False]))
   rs=[(int(s),int(e+p)) for s,e in zip(edges[::2],edges[1::2]) if e+p-s>=threshold]
   counts[str(p)]=len(rs);cross+=sum(1 for s,e in rs if s//threshold!=(e-1)//threshold);ranges.extend(rs)
  ranges.sort();union=0;lo=hi=0
  for s,e in ranges:
   if s>hi:union+=hi-lo;lo,hi=s,e
   else:hi=max(hi,e)
  union+=hi-lo
  result['maximal_'+str(threshold)]=dict(union_bytes=union,union_fraction=round(union/max(n,1),7),candidate_crossings=cross,by_period=counts)
 return dict(bytes=n,sha256=sha(b),panels=result)
files=[('go-source',pathlib.Path('/tmp/zs-base231/zeros3.go')),('go-compiler-ELF',root/'zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile'),('loop-APK',root/'zs-study2023-inputs/loop-2.3.2-release.apk'),('loop-DEX',root/'zs-study2023-inputs/v2.3.2-classes.dex'),('django-events',w/'studies/2329/large-events.jsonl'),('fashion-gzip',root/'zs-fashion2350/t10k-images-idx3-ubyte.gz'),('sparse-tar-gzip',root/'zs-sparse2358/extr1b.tar.gz'),('exporter-fixture',root/'zs-prom2373/e2e-output.txt')]
results=[]
def add(name,kind,b):r=inspect(b);r.update(name=name,kind=kind);results.append(r)
# For large files use bounded 8MiB independent first and middle samples; do not conflate with whole-file source hashes.
for name,path in files:
 raw=path.read_bytes()
 if len(raw)<=8<<20:add(name,'raw-object',raw)
 else:
  for k,off in [('first',0),('middle',(len(raw)-(8<<20))//2)]:add(name+'-'+k,'raw-object-window',raw[off:off+(8<<20)]);results[-1].update(source_sha256=sha(raw),source_bytes=len(raw),source_offset=off)
 if name=='fashion-gzip':add('fashion-IDX','decoded-container',gzip.decompress(raw))
 if name=='sparse-tar-gzip':
  with tarfile.open(fileobj=io.BytesIO(raw),mode='r:gz') as tf:
   m=[x for x in tf.getmembers() if x.isfile() and x.size>4096]
   for x in [m[0],m[len(m)//2],m[-1]]:add(x.name,'archive-member',tf.extractfile(x).read())
add('uniform-control','synthetic',bytes(65536));add('period7-mixed-control','synthetic',(b'abcdefg'*9362+b'\0'*2))
print(json.dumps(results,sort_keys=True,indent=2))
