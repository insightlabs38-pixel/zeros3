"""Test page-cache residency on a fresh fixture only."""
import ctypes,mmap,os,tempfile,sys
from pathlib import Path
libc=ctypes.CDLL(None,use_errno=True)
libc.mincore.argtypes=(ctypes.c_void_p,ctypes.c_size_t,ctypes.c_void_p)
def count(f):
 n=os.fstat(f.fileno()).st_size
 pages=(n+mmap.PAGESIZE-1)//mmap.PAGESIZE
 with mmap.mmap(f.fileno(),n,access=mmap.ACCESS_COPY) as b:
  v=(ctypes.c_ubyte*pages)()
  ptr=ctypes.addressof(ctypes.c_ubyte.from_buffer(b))
  if libc.mincore(ptr,n,v)!=0:
   raise OSError(ctypes.get_errno(),"mincore")
  return sum(x&1 for x in v),pages
def storage():
 for x in Path('/proc/self/io').read_text().splitlines():
  if x.startswith('read_bytes:'):return int(x.split()[1])
 raise RuntimeError('missing process storage reads')
with tempfile.TemporaryFile(dir=sys.argv[1]) as f:
 n=4<<20
 f.write((b"ordinary storage fixture."*((n//25)+1))[:n])
 f.flush()
 os.fsync(f.fileno())
 for i in range(7):
  initial,pages=count(f)
  os.posix_fadvise(f.fileno(),0,0,os.POSIX_FADV_DONTNEED)
  after,_=count(f)
  before_dev=storage()
  b=os.pread(f.fileno(),n,0)
  if len(b)!=n:raise RuntimeError('short calibration read')
  device=storage()-before_dev
  final,_=count(f)
  print(f"MA1654 calibration pair={i} pages={pages} warm={initial} advised={after} after_read={final} process_read_bytes={device}")
