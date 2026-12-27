import pathlib,json,hashlib,re,math,fcntl,struct,tempfile,os,errno,shutil
p=pathlib.Path(__file__).parent
root=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2b2515')
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(source).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
# Exact owner protGeom at DF235 constants: 4096 page, 16KiB slice, 64 fixed metadata.
def geom(size,k,m):
 c=(math.ceil(size/k)+4095)//4096*4096
 sizes=[max(0,min(c,size-j*c)) for j in range(k)]+[c]*m
 return sizes
def meta(sizes,k,m,j,local):
 n=sum(math.ceil(x/16384) for x in sizes) if local else math.ceil(sizes[j]/16384)
 return 64+32*(k+m+n+1)
sizes=sorted({int(x) for x in re.findall('size=(\\d+) local=',(p.parent/'2511/out/panel.txt').read_text())})
assert sizes==[526888,2106624,8422872]
res=[]
for n in sizes:
 for k,local in [(4,False),(1 if n==sizes[0] else 4,True)]:
  a,b=geom(n,k,1),geom(n,k,2);js=[k] if local else list(range(k+1))
  offsets=[dict(col=j,len=a[j],old=meta(a,k,1,j,local),new=meta(b,k,2,j,local)) for j in js]
  assert all(x['len']==b[x['col']] for x in offsets)
  for x in offsets:x['sameModulo4KiB']=x['old']%4096==x['new']%4096
  res.append(dict(size=n,k=k,local=local,offsets=offsets))
# Local supported ABI test on disposable exact source-derived files. No data/control outside own scratch.
# FICLONERANGE struct is int64 fd, uint64 source offset,len,dest offset.
ioctl=0x4020940d
trials=[]
with tempfile.TemporaryDirectory(dir=root) as td:
 td=pathlib.Path(td);a=td/'src';z=td/'dst';a.write_bytes(source[:2<<20])
 for label,so,do,n in [('aligned',0,0,1<<20),('same-modulo-unaligned',320,320,1<<20),('shifted-native-like',320,352,1<<20)]:
  with a.open('rb') as inp,z.open('wb+') as out:
   out.truncate(2<<20);out.flush()
   try:
    fcntl.ioctl(out.fileno(),ioctl,struct.pack('qQQQ',inp.fileno(),so,n,do));out.flush();os.fsync(out.fileno());out.seek(do);ok=out.read(n)==source[so:so+n];assert ok
    status='success'
   except OSError as e:status=errno.errorcode.get(e.errno,str(e.errno))
   trials.append(dict(label=label,sourceOffset=so,destOffset=do,length=n,result=status))
print(json.dumps(dict(geometry=res,actualCloneTrials=trials),indent=2))
