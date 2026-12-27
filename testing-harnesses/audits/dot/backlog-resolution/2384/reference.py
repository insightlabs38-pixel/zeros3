import sys,pathlib,json,hashlib,gzip,tarfile,io,random,collections
w=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2])
def sha(x):return hashlib.sha256(x).hexdigest()
def period(x):
 limit=min(256,len(x)//2)
 # Search candidate repeats of the prefix. Any true period guarantees the
 # first eight bytes occur at the period offset (even for overlapping periods).
 p=x.find(x[:8],1,limit+8)
 while p>=1 and p<=limit:
  if x[p:]==x[:-p]:return p
  p=x.find(x[:8],p+1,limit+8)
 return 0
def check(b):
 result={};r=random.Random(2384)
 for wid in (256,1024,4096,16384):
  for shift in (0,wid//2):
   n=max(0,(len(b)-shift)//wid);counts=collections.Counter();good=[];bad=[]
   for i in range(n):
    x=b[shift+i*wid:shift+(i+1)*wid];p=period(x)
    if p:counts[p]+=1;good.append(i)
    else:bad.append(i)
   for i in r.sample(good,min(12,len(good)))+r.sample(bad,min(12,len(bad))):
    x=b[shift+i*wid:shift+(i+1)*wid];assert period(x)==next((p for p in range(1,min(256,len(x)//2)+1) if x[p:]==x[:-p]),0)
   result[f'{wid}/{shift}']=dict(eligible=sum(counts.values()),windows=n,periods=dict(counts),fraction=round(sum(counts.values())/max(1,n),8))
 return dict(bytes=len(b),sha256=sha(b),panels=result)
files=[('go-source',pathlib.Path('/tmp/zs-base231/zeros3.go')),('go-compiler-ELF',root/'zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile'),('loop-APK',root/'zs-study2023-inputs/loop-2.3.2-release.apk'),('loop-DEX',root/'zs-study2023-inputs/v2.3.2-classes.dex'),('django-events',w/'studies/2329/large-events.jsonl'),('fashion-gzip',root/'zs-fashion2350/t10k-images-idx3-ubyte.gz'),('sparse-tar-gzip',root/'zs-sparse2358/extr1b.tar.gz'),('exporter-fixture',root/'zs-prom2373/e2e-output.txt')]
results=[]
def add(name,kind,b):r=check(b);r.update(name=name,kind=kind);results.append(r)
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
for p in (7,71,127,256):
 unit=bytes(range(p));b=(unit*(65536//p+1))[:65536];add('synthetic-period-'+str(p),'synthetic',b)
 assert period(b[:1024])==p
 b=bytearray(b);b[1023]^=1;assert period(bytes(b[:1024]))==0
add('synthetic-single-tail-deviation','synthetic',bytes(b))
print(json.dumps(results,sort_keys=True,indent=2))
