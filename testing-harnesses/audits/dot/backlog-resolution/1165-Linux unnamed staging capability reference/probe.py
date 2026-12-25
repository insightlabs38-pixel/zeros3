"""Owned disposable filesystem staging comparison; no privilege escalation or fallback."""
import ctypes,errno,hashlib,json,os,pathlib,tempfile,time,statistics,sys
root=pathlib.Path(sys.argv[1])
src=root/'exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3'
data=src.read_bytes()[:1<<20]
lib=ctypes.CDLL(None,use_errno=True)
lib.linkat.argtypes=[ctypes.c_int,ctypes.c_char_p,ctypes.c_int,ctypes.c_char_p,ctypes.c_int]
lib.linkat.restype=ctypes.c_int
def event(**kw):print(json.dumps(kw,sort_keys=True),flush=True)
def link_owned(fd,dd,name):
 if lib.linkat(fd,b'',dd,os.fsencode(name),0x1000)!=0:
  e=ctypes.get_errno();raise OSError(e,os.strerror(e))
def writeall(fd,b):
 while b:
  n=os.write(fd,b);assert n>0;b=b[n:]
for parent in (root,pathlib.Path('/tmp')):
 v=os.statvfs(parent);event(parent=str(parent),free=v.f_bavail*v.f_frsize,total=v.f_blocks*v.f_frsize,uid=os.getuid(),has_tmpfile=hasattr(os,'O_TMPFILE'))
 with tempfile.TemporaryDirectory(prefix='zs-owned-stage-',dir=parent) as t:
  d=pathlib.Path(t);dd=os.open(d,os.O_RDONLY|os.O_DIRECTORY)
  try:
   anonymous=False
   if hasattr(os,'O_TMPFILE'):
    try:
     fd=os.open(d,os.O_TMPFILE|os.O_RDWR,0o600)
     try:
      assert os.fstat(fd).st_nlink==0
      writeall(fd,data[:4096]);os.fsync(fd)
      assert list(d.iterdir())==[]
      try:
       link_owned(fd,dd,'probe')
       os.fsync(dd);assert (d/'probe').read_bytes()==data[:4096] and os.fstat(fd).st_nlink==1
       anonymous=True;event(parent=str(parent),phase='owned publication probe',status='passed')
      except OSError as e:event(parent=str(parent),phase='owned publication probe',status='unavailable',errno=e.errno,error=e.strerror)
     finally:os.close(fd)
     if (d/'probe').exists():(d/'probe').unlink();os.fsync(dd)
    except OSError as e:event(parent=str(parent),phase='unnamed open',status='unavailable',errno=e.errno,error=e.strerror)
   for size in (4096,65536,1<<20):
    b=data[:size];digest=hashlib.sha256(b).digest();modes=('named','unnamed') if anonymous else ('named',)
    for rot in range(5):
     for mode in modes[rot%len(modes):]+modes[:rot%len(modes)]:
      cpu,at=time.process_time_ns(),time.perf_counter_ns()
      if mode=='named':
       f=os.open(d/'stage',os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
      else:f=os.open(d,os.O_TMPFILE|os.O_RDWR,0o600)
      try:
       writeall(f,b);os.fsync(f)
       assert not (d/'final').exists()
       if mode=='named':os.rename(d/'stage',d/'final')
       else:link_owned(f,dd,'final')
       os.fsync(dd)
      finally:os.close(f)
      wall,spent=time.perf_counter_ns()-at,time.process_time_ns()-cpu
      assert hashlib.sha256((d/'final').read_bytes()).digest()==digest
      event(parent=str(parent),mode=mode,size=size,rot=rot,wall_ns=wall,cpu_ns=spent,sha256=digest.hex())
      (d/'final').unlink();os.fsync(dd)
   # Abandoned inodes stay invisible and release when closed, not power-loss evidence.
   if anonymous:
    fd=os.open(d,os.O_TMPFILE|os.O_RDWR,0o600)
    writeall(fd,data[:4096]);assert not list(d.iterdir());os.close(fd);assert not list(d.iterdir())
  finally:os.close(dd)
