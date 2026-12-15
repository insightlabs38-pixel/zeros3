from pathlib import Path
import ctypes,json,mmap,os,tempfile

libc=ctypes.CDLL(None,use_errno=True)
lc=libc.mincore
lc.argtypes=(ctypes.c_void_p,ctypes.c_size_t,ctypes.POINTER(ctypes.c_ubyte))
lc.restype=ctypes.c_int
at=Path(__file__).resolve().parent
size=8<<20
page=os.sysconf('SC_PAGE_SIZE')

def io():
 keys={'rchar','syscr','read_bytes'}
 data=(l.split(':',1) for l in Path('/proc/self/io').read_text().splitlines())
 return {k:int(v) for k,v in data if k in keys}

def resid(fd):
 with mmap.mmap(fd,size,access=mmap.ACCESS_WRITE) as mm:
  addr=ctypes.addressof(ctypes.c_char.from_buffer(mm))
  arr=(ctypes.c_ubyte*(size//page))()
  if lc(addr,size,arr)!=0:
   raise OSError(ctypes.get_errno(),'mincore')
  return sum(bool(v&1) for v in arr)

out={'bytes':size,'page_size':page,'buffered':[]}
with tempfile.TemporaryDirectory(dir=at/'tmp') as td:
 p=Path(td)/'own-control'
 fd=os.open(p,os.O_RDWR|os.O_CREAT|os.O_EXCL,0o600)
 try:
  for _ in range(8):
   b=os.urandom(1<<20)
   n=os.write(fd,b)
   assert n==len(b)
  os.fsync(fd)
  for _ in range(3):
   before_resident=resid(fd)
   os.posix_fadvise(fd,0,0,os.POSIX_FADV_DONTNEED)
   after_hint=resid(fd)
   before=io()
   read=os.pread(fd,size,0)
   after=io()
   assert len(read)==size
   out['buffered'].append({'before_resident':before_resident,'after_hint_resident':after_hint,'after_read_resident':resid(fd),'counters':{k:after[k]-before[k] for k in before}})
 finally:
  os.close(fd)
 try:
  fd=os.open(p,os.O_RDONLY|os.O_DIRECT)
  try:
   with mmap.mmap(-1,size) as buf:
    before=io()
    n=os.preadv(fd,[buf],0)
    after=io()
    out['direct']={'bytes':n,'counters':{k:after[k]-before[k] for k in before}}
  finally:
   os.close(fd)
 except OSError as e:
  out['direct']={'errno':e.errno,'detail':e.strerror}
print(json.dumps(out,indent=2))
