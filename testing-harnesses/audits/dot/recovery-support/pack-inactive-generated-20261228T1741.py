import gzip,hashlib,json,os,pathlib,time
root=pathlib.Path("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216")
names=[f'ma{n}/tmp/build-arm64' for n in (4294,4356,4304,4300,4290,4296,3984,3706,3371,3368,3333,2557)]
def digest(f):
 h=hashlib.sha256();n=0
 for b in iter(lambda:f.read(1<<20),b''):h.update(b);n+=len(b)
 return h.hexdigest(),n
out=[];receipt=pathlib.Path('recovery-support/packed-inactive-generated-20261228T1741.json')
for n in names:
 p=root/n
 if not p.is_file() or p.is_symlink() or time.time()-p.stat().st_mtime<86400*3:continue
 st=p.stat()
 with p.open('rb') as f:
  h=f.read(8)
  if h[:4]!=b'\x7fELF' and h!=b'!<arch>\n':continue
  f.seek(0);sha,size=digest(f)
 dest=p.with_name(p.name+'.gz')
 if dest.exists():continue
 tmp=dest.with_name(dest.name+'.partial')
 with p.open('rb') as f, tmp.open('wb') as raw:
  with gzip.GzipFile(fileobj=raw,mode='wb',mtime=0,filename='',compresslevel=1) as g:
   for b in iter(lambda:f.read(1<<20),b''):g.write(b)
  raw.flush();os.fsync(raw.fileno())
 with gzip.open(tmp,'rb') as g:assert digest(g)==(sha,size)
 assert p.stat().st_size==size and p.stat().st_mtime_ns==st.st_mtime_ns
 os.replace(tmp,dest)
 out.append(dict(path=n,packed=str(dest.relative_to(root)),sha256=sha,bytes=size,packed_bytes=dest.stat().st_size,mode=oct(st.st_mode&0o777),mtime=st.st_mtime))
 receipt.write_text(json.dumps(dict(operation='lossless packing of explicitly inactive local generated compiler archive/ELF executables; restore before use',records=out),indent=2)+'\n')
 p.unlink()
print('packed',len(out),'saved',sum(r['bytes']-r['packed_bytes'] for r in out))
