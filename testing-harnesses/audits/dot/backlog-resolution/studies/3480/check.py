import pathlib,sys,os,errno,json,hashlib,time,statistics
base=pathlib.Path(sys.argv[1]);d=base/'zs-verity3476';ref=json.load(open(pathlib.Path(__file__).resolve().parent.parent/'3479/out/result.json'));old=json.load(open(pathlib.Path(__file__).resolve().parent.parent/'3476/out/result.json'));rows=[]
def extents(p,bs):
 with p.open('rb')as f:
  size=p.stat().st_size;at=0;out=[]
  while at<size:
   try:lo=os.lseek(f.fileno(),at,os.SEEK_DATA)
   except OSError as e:
    if e.errno==errno.ENXIO:break
    raise
   hi=os.lseek(f.fileno(),lo,os.SEEK_HOLE);start=lo//bs;end=(hi+bs-1)//bs
   if out and start<=out[-1][1]:out[-1]=(out[-1][0],max(end,out[-1][1]))
   else:out.append((start,end))
   at=hi
  return out
def run(p,salt,sparse):
 bs=4096;total=p.stat().st_size//bs;h=lambda b:hashlib.sha256(salt+b).digest();zero=h(bytes(bs));ranges=extents(p,bs)if sparse else [(0,total)];leaves=[];at=0;read=0
 start=time.perf_counter_ns()
 with p.open('rb')as f:
  for lo,hi in ranges:
   if at<lo:leaves.extend([zero]*(lo-at))
   f.seek(lo*bs)
   for _ in range(lo,hi):q=f.read(bs);assert len(q)==bs;leaves.append(h(q));read+=bs
   at=hi
  if at<total:leaves.extend([zero]*(total-at))
 leaf_ns=time.perf_counter_ns()-start;levels=[];n=leaves
 while len(n)>1:
  z=[b''.join(n[i:i+128]).ljust(bs,b'\0')for i in range(0,len(n),128)];levels.append(z);n=[h(b)for b in z]
 return n[0].hex(),hashlib.sha256(b''.join(b for z in reversed(levels)for b in z)).hexdigest(),read,leaf_ns,ranges
cases=[('sparse',base/'zs-erofs3448/sparse3472/source/sparse.bin',x)for x in ref['rows']]+[('dense',base/x['data'],x)for x in old['rows']if x['name']=='compact']
for name,p,m in cases:
 salt=b''if m['salt']=='-'else bytes.fromhex(m['salt']);samples=[[],[]];reads=None
 for j in range(7):
  for k in ((0,1)if j%2==0 else(1,0)):
   root,wire,read,ns,ranges=run(p,salt,k==1);assert root==m['root_hash'] and wire==m['hash_sha'];samples[k].append(ns)
   if k==1:reads=read;kept=ranges
 rows.append(dict(name=name,salt=m['salt'],logical_bytes=p.stat().st_size,full_bytes=p.stat().st_size,selected_bytes=reads,full_leaf_median_ns=statistics.median(samples[0]),sparse_leaf_median_ns=statistics.median(samples[1]),physical_block_ranges=kept,full_samples=samples[0],selected_samples=samples[1]))
print(json.dumps(dict(rows=rows),indent=2))
