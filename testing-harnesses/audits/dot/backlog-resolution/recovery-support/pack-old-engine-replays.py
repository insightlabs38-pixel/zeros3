"""Lossless compression of reproducible, inactive exact engine replay files."""
from pathlib import Path
import hashlib,gzip,json,os,stat,sys,time
root=Path('/tmp/zs-resume/studies')
receipt=Path('/tmp/zs-resume/recovery-support/old-engine-replay-packing.jsonl')
# No active queue dependency is eligible. Explicit pinned older dependency1596
# and all contemporary replay finals remain at their original paths.
eligible=lambda p: p.parent.parent.name.isdecimal() and int(p.parent.parent.name)<2000 and int(p.parent.parent.name)!=1596
def digest(f):
 h=hashlib.sha256();n=0
 while True:
  b=f.read(1<<20)
  if not b:break
  h.update(b);n+=len(b)
 return h.hexdigest(),n
def synced_dir(p):
 fd=os.open(p,os.O_RDONLY)
 try:os.fsync(fd)
 finally:os.close(fd)
def pack(p):
 out=p.with_suffix('.go.gz');tmp=p.with_suffix('.go.gz.tmp')
 if out.exists():return
 st=p.stat()
 with p.open('rb') as f:sha,n=digest(f)
 with tmp.open('xb') as f:
  with gzip.GzipFile(filename='',mode='wb',fileobj=f,mtime=0,compresslevel=3) as z,p.open('rb') as src:
   while b:=src.read(1<<20):z.write(b)
  f.flush();os.fsync(f.fileno())
 with gzip.open(tmp,'rb') as f:other=digest(f)
 if other!=(sha,n):raise RuntimeError('gzip verification failed: '+str(p))
 os.replace(tmp,out);synced_dir(p.parent)
 # Publish reversible local record before removing redundant uncompressed copy.
 row=dict(path=str(p),compressed=str(out),sha256=sha,bytes=n,compressed_bytes=out.stat().st_size,mode=stat.S_IMODE(st.st_mode))
 with receipt.open('a') as f:f.write(json.dumps(row)+'\n');f.flush();os.fsync(f.fileno())
 synced_dir(receipt.parent)
 p.unlink();synced_dir(p.parent)
 with gzip.open(out,'rb') as f:assert digest(f)==(sha,n)
 return n-out.stat().st_size
if __name__=='__main__':
 if len(sys.argv)>1 and sys.argv[1]=='restore':
  target=Path(sys.argv[2]);rows=[json.loads(s) for s in receipt.read_text().splitlines()]
  row=next(x for x in reversed(rows) if x['path']==str(target))
  if target.exists():
   with target.open('rb') as f:assert digest(f)==(row['sha256'],row['bytes'])
   print('already exact',target);sys.exit(0)
  tmp=target.with_suffix('.go.restore')
  with gzip.open(row['compressed'],'rb') as f,tmp.open('xb') as o:
   while b:=f.read(1<<20):o.write(b)
   o.flush();os.fsync(o.fileno())
  with tmp.open('rb') as f:assert digest(f)==(row['sha256'],row['bytes'])
  tmp.chmod(row['mode']);os.replace(tmp,target);synced_dir(target.parent);print('restored',target);sys.exit(0)
 limit=int(sys.argv[1]) if len(sys.argv)>1 else 20
 cand=sorted((p for p in root.glob('*/final/zeros3.go') if eligible(p)),key=lambda p:int(p.parent.parent.name))[:limit]
 total=0
 for p in cand:total+=pack(p) or 0
 print('packed',len(cand),'verified byte savings',total)
