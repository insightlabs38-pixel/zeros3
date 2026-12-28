"""Lossless packing of explicitly inactive, generated source replay copies.
No user files, active native dependency, or original evidence is touched.
Restore exact bytes before reusing any packed source path.
"""
import pathlib,hashlib,gzip,os,json,subprocess
base=pathlib.Path('/workspace/scratch/59970b1bf780')
names=['zs-2514-src','zs-2518-src','zs-2519-src','zs-2521-src','zs-2527-src','zs-2536-src','zs-2538-src','zs-2541-src']
def digest(p):
 h=hashlib.sha256()
 with open(p,'rb') as f:
  while b:=f.read(1<<20):h.update(b)
 return h.hexdigest()
rows=[]
for name in names:
 p=base/name/'zeros3.go';dst=p.with_suffix('.go.gz')
 if not p.is_file():continue
 original=digest(p);blob=subprocess.check_output(['git','hash-object',str(p)],text=True).strip();n=p.stat().st_size
 tmp=dst.with_suffix('.tmp')
 with open(p,'rb') as src,open(tmp,'wb') as raw:
  with gzip.GzipFile(filename='',mode='wb',fileobj=raw,mtime=0,compresslevel=6) as out:
   while b:=src.read(1<<20):out.write(b)
  raw.flush();os.fsync(raw.fileno())
 h=hashlib.sha256();total=0
 with gzip.open(tmp,'rb') as src:
  while b:=src.read(1<<20):h.update(b);total+=len(b)
 assert h.hexdigest()==original and total==n
 os.replace(tmp,dst)
 rows.append(dict(source=str(p),packed=str(dst),sha256=original,git_blob=blob,bytes=n,packed_bytes=dst.stat().st_size,packed_sha256=digest(dst)))
 # Only the generated duplicate is removed after byte-complete verification.
 p.unlink()
receipt=pathlib.Path('/tmp/zs-resume/recovery-support/packed-sources-20261228.json')
receipt.write_text(json.dumps(rows,indent=2)+'\n')
print('packed',len(rows),'exact source copies, bytes saved',sum(r['bytes']-r['packed_bytes']for r in rows))
