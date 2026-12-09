"""Native filesystem probes only on empty temporary directories we own."""
import ctypes,errno,os,signal,subprocess,sys,tempfile
from pathlib import Path
R=2<<20
lib=ctypes.CDLL(None,use_errno=True)
lib.linkat.argtypes=(ctypes.c_int,ctypes.c_char_p,ctypes.c_int,ctypes.c_char_p,ctypes.c_int)
def link(fd,dirfd):
 if lib.linkat(fd,b"",dirfd,b"reserve",0x1000)==0:return "empty-path"
 err=ctypes.get_errno()
 if err not in (errno.ENOENT,errno.EPERM,errno.EACCES):raise OSError(err,os.strerror(err))
 if lib.linkat(-100,f"/proc/self/fd/{fd}".encode(),dirfd,b"reserve",0x400)==0:return "proc-fd"
 err=ctypes.get_errno();raise OSError(err,os.strerror(err))
def writer(p,mode,cut):
 d=os.open(p,os.O_DIRECTORY); f=-1
 try:
  if mode=="named":f=os.open("reserve.tmp",os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600,dir_fd=d)
  else:f=os.open(p,os.O_TMPFILE|os.O_WRONLY,0o600)
  def boundary(name):
   if name==cut:
    print(f"cut={name} blocks={os.fstat(f).st_blocks*512}",flush=True)
    os.kill(os.getpid(),signal.SIGKILL)
  if mode=="allocate":os.posix_fallocate(f,0,R)
  else:
   for _ in range(32):
    if os.write(f,bytes(65536))!=65536:raise OSError("short write")
  boundary("data")
  os.fsync(f);boundary("file-sync")
  if mode=="named":os.rename("reserve.tmp","reserve",src_dir_fd=d,dst_dir_fd=d);method="rename"
  else:method=link(f,d)
  boundary("publication")
  os.fsync(d);boundary("directory-sync")
  return method
 finally:
  if f>=0:os.close(f)
  os.close(d)
def blocks(p):
 if not p.exists():return 0
 st=p.stat()
 assert st.st_size==R
 with p.open("rb") as f:
  assert f.read(4096)==bytes(4096)
  f.seek(R-4096)
  assert f.read()==bytes(4096)
 return st.st_blocks*512
def main():
 for mode in ("named","anonymous","allocate"):
  with tempfile.TemporaryDirectory() as td:
   p=Path(td)
   try:method=writer(p,mode,"")
   except OSError as e:
    if mode=="named":raise
    print("unsupported",mode,e.errno,e);continue
   assert blocks(p/"reserve")==R
   print("normal",mode,method,R)
  for cut in ("data","file-sync","publication","directory-sync"):
   with tempfile.TemporaryDirectory() as td:
    p=Path(td)
    r=subprocess.run([sys.executable,__file__,"child",td,mode,cut],capture_output=True,timeout=15,check=False)
    assert r.returncode==-9 and f"cut={cut} blocks={R}".encode() in r.stdout,(r.returncode,r.stdout,r.stderr)
    stage=blocks(p/"reserve.tmp");final=blocks(p/"reserve")
    published=cut in ("publication","directory-sync")
    assert final==(R if published else 0)
    assert stage==(R if mode=="named" and not published else 0)
    print("kill",mode,cut,stage,final)
  if mode!="named":
   with tempfile.TemporaryDirectory() as td:
    p=Path(td);q=p/"reserve";q.write_bytes(b"incumbent")
    try:writer(p,mode,"")
    except OSError as e:assert e.errno==errno.EEXIST
    else:raise AssertionError("replaced an existing reserve")
    assert q.read_bytes()==b"incumbent";print("conflict",mode,"unchanged")
if __name__=="__main__":
 if sys.argv[1:2]==["child"]:writer(Path(sys.argv[2]),sys.argv[3],sys.argv[4])
 else:main()
