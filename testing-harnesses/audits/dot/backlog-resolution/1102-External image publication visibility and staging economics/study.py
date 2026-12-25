import gzip,hashlib,os,pathlib,shutil,subprocess,sys,tempfile,time
ROOT=pathlib.Path(sys.argv[1]); SRC=ROOT/'ext94/exact-image-cache'; BLOCK=4096; SIZE=96<<20; ZERO=bytes(BLOCK)
expected={pathlib.Path(n).name:h for h,n in (l.split() for l in (SRC/'verified-source-sha256.txt').read_text().splitlines())}
def digest(p):
 h=hashlib.sha256()
 with open(p,'rb') as f:
  while b:=f.read(1<<20):h.update(b)
 return h.hexdigest()
def verified(p,n):
 assert p.stat().st_size==SIZE and digest(p)==expected[n+'.ext4'],(p,n)
def syncdir(p):
 fd=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def materialize(n,p):
 t=time.perf_counter();written=0
 with gzip.open(SRC/(n+'.ext4.gz'),'rb') as src,open(p,'xb') as out:
  for off in range(0,SIZE,1<<20):
   data=src.read(1<<20);assert len(data)==1<<20
   for j in range(0,len(data),BLOCK):
    b=data[j:j+BLOCK]
    if b!=ZERO:out.seek(off+j);out.write(b);written+=len(b)
  assert src.read(1)==b'';out.truncate(SIZE);out.flush();os.fsync(out.fileno())
 return written,time.perf_counter()-t

def stage(base,target,old,st,cut):
 t=time.perf_counter();p=subprocess.run(['cp','--reflink=always','--sparse=always','--',str(old),str(st)],capture_output=True,text=True)
 mode='reflink' if p.returncode==0 else 'sparse-copy'
 if p.returncode:
  st.unlink(missing_ok=True)
  subprocess.run(['cp','--reflink=never','--sparse=always','--',str(old),str(st)],check=True)
 clone_sec=time.perf_counter()-t
 if cut=='copy':os._exit(21)
 t=time.perf_counter();written=0
 with gzip.open(SRC/(base+'.ext4.gz'),'rb') as a,gzip.open(SRC/(target+'.ext4.gz'),'rb') as b,open(st,'r+b',buffering=0) as o:
  for off in range(0,SIZE,1<<20):
   x,y=a.read(1<<20),b.read(1<<20);assert len(x)==len(y)==1<<20
   if x!=y:
    for j in range(0,len(x),BLOCK):
     d=y[j:j+BLOCK]
     if x[j:j+BLOCK]!=d:
      assert os.pwrite(o.fileno(),d,off+j)==BLOCK;written+=BLOCK
      if cut=='first-edit':os._exit(22)
  assert a.read(1)==b.read(1)==b'';os.fsync(o.fileno())
 update_sec=time.perf_counter()-t
 t=time.perf_counter();verified(st,target);hash_sec=time.perf_counter()-t
 if cut=='verified-stage':os._exit(23)
 t=time.perf_counter();os.replace(st,old)
 if cut=='rename':os._exit(24)
 syncdir(old.parent);pub_sec=time.perf_counter()-t
 print('STAGE',base,target,mode,'clone_ms',round(clone_sec*1000,3),'edit_scan_sync_ms',round(update_sec*1000,3),'changed_bytes',written,'verify_ms',round(hash_sec*1000,3),'pub_ms',round(pub_sec*1000,3),'physical',old.stat().st_blocks*512,flush=True)

if len(sys.argv)>2:
 _,_,_,base,target,old,st,cut=sys.argv;stage(base,target,pathlib.Path(old),pathlib.Path(st),cut);sys.exit(0)
with tempfile.TemporaryDirectory(prefix='imageatomic1102-',dir=ROOT) as tmp:
 tmp=pathlib.Path(tmp);old=tmp/'published.raw';st=tmp/'private.raw'
 for base,target in [('imageA','a1'),('a1','a2'),('a3','imageB')]:
  old.unlink(missing_ok=True);print('BASE',base,materialize(base,old),flush=True);verified(old,base);syncdir(tmp)
  full=tmp/'full.raw';n,sec=materialize(target,full);verified(full,target);print('FULL',target,n,round(sec*1000,3),'physical',full.stat().st_blocks*512,flush=True);full.unlink()
  with open(old,'rb') as previous:
   stage(base,target,old,st,'none');verified(old,target)
   h=hashlib.file_digest(previous,'sha256').hexdigest();assert h==expected[base+'.ext4']
  old.unlink()
 old=tmp/'published.raw';st=tmp/'private.raw'
 for cut,exitcode in [('copy',21),('first-edit',22),('verified-stage',23),('rename',24)]:
  old.unlink(missing_ok=True);st.unlink(missing_ok=True);materialize('imageA',old);verified(old,'imageA');syncdir(tmp)
  p=subprocess.run([sys.executable,__file__,str(ROOT),'child','imageA','a1',str(old),str(st),cut]);assert p.returncode==exitcode,p.returncode
  want='a1' if cut=='rename' else 'imageA';verified(old,want)
  if cut=='verified-stage':verified(st,'a1')
  print('CUT',cut,'exit',exitcode,'visible',want,'stage_exists',st.exists(),flush=True)
print('PASS: all file identities and process visibility; no simulated power loss')
