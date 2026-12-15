from pathlib import Path
import ctypes, json, mmap, os, shutil, sys, tempfile

lc=ctypes.CDLL(None,use_errno=True).mincore
lc.argtypes=(ctypes.c_void_p,ctypes.c_size_t,ctypes.POINTER(ctypes.c_ubyte))
lc.restype=ctypes.c_int
root=Path(__file__).resolve().parent
source=Path(sys.argv[1]) if len(sys.argv)>1 else None
size=source.stat().st_size if source else 8<<20
assert 0<size<=32<<20
page=os.sysconf('SC_PAGE_SIZE')

def io():
 keys={'rchar','syscr','read_bytes'}
 data=(line.split(':',1) for line in Path('/proc/self/io').read_text().splitlines())
 return {k:int(v) for k,v in data if k in keys}

def resident(fd):
 with mmap.mmap(fd,size,access=mmap.ACCESS_WRITE) as mm:
  addr=ctypes.addressof(ctypes.c_char.from_buffer(mm))
  arr=(ctypes.c_ubyte*((size+page-1)//page))()
  if lc(addr,size,arr)!=0:
   raise OSError(ctypes.get_errno(),'mincore')
  return sum(bool(v&1) for v in arr)

out={'bytes':size,'page_size':page,'buffered':[]}
(root/'tmp').mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(dir=root/'tmp') as td:
 p=Path(td)/'owned-control'
 if source:
  shutil.copyfile(source,p)
 fd=os.open(p,os.O_RDWR if source else os.O_RDWR|os.O_CREAT|os.O_EXCL,0o600)
 try:
  if not source:
   for _ in range(8):
    b=os.urandom(1<<20)
    if os.write(fd,b)!=len(b):raise OSError('short control write')
  os.fsync(fd)
  for _ in range(3):
   before_resident=resident(fd)
   os.posix_fadvise(fd,0,0,os.POSIX_FADV_DONTNEED)
   after_hint=resident(fd)
   before=io()
   read=os.pread(fd,size,0)
   after=io()
   assert len(read)==size
   out['buffered'].append({'before_resident':before_resident,'after_hint_resident':after_hint,'after_read_resident':resident(fd),'counters':{k:after[k]-before[k] for k in before}})
 finally:
  os.close(fd)
 if size%page==0:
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
