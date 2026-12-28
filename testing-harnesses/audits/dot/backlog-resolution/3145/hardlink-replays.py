import pathlib,hashlib,json,os
base=pathlib.Path('/workspace/scratch/59970b1bf780')
pairs=['zs-cog-history3110','zs-tiff-float3097','zs-geotiff3092','zs-parquet-cdc3132','zs-parquet-cdc3136','zs-file-reference3138','zs-geoparquet3118','zs-geodim3122','zs-columnfile3144','zs-tiff-nodata3114']
receipt=pathlib.Path('studies/3145/out/links.jsonl')
def sha(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  while b:=f.read(1024*1024):h.update(b)
 return h.hexdigest()
for name in pairs:
 a,b=base/name,base/(name+'-replay')
 if not a.is_dir() or not b.is_dir():continue
 for src in sorted(a.glob('*')):
  dst=b/src.name
  if not src.is_file() or not dst.is_file() or src.is_symlink() or dst.is_symlink():continue
  x,y=src.stat(),dst.stat()
  if x.st_dev!=y.st_dev or x.st_size!=y.st_size or x.st_size<4096 or x.st_ino==y.st_ino or x.st_mode!=y.st_mode:continue
  d=sha(src)
  if sha(dst)!=d:continue
  temp=dst.with_name(dst.name+'.exact-link');assert not temp.exists()
  os.link(src,temp);assert sha(temp)==d
  with receipt.open('a') as f:
   f.write(json.dumps(dict(source=str(src.relative_to(base)),replay=str(dst.relative_to(base)),sha256=d,bytes=x.st_size,allocated_bytes_avoided=y.st_blocks*512,original_replay_mtime_ns=y.st_mtime_ns,source_mtime_ns=x.st_mtime_ns))+'\n');f.flush();os.fsync(f.fileno())
  os.replace(temp,dst);assert dst.stat().st_ino==src.stat().st_ino and sha(dst)==d
