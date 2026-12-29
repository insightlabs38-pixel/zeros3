import ctypes,os,struct,sys,json,pathlib,select,subprocess
d=pathlib.Path(sys.argv[1]);target=d/'raw.json'
lib=ctypes.CDLL(None,use_errno=True)
fd=lib.inotify_init1(os.O_CLOEXEC)
assert fd>=0
wd=lib.inotify_add_watch(fd,os.fsencode(d),0x8|0x80|0x400)
assert wd>=0
# If the file has already closed, valid complete JSON is sufficient; otherwise wait for close event.
def valid():
 try:
  with open(target) as f:return isinstance(json.load(f),list)
 except (OSError,ValueError):return False
if not valid():
 while True:
  if not select.select([fd],[],[],240)[0]:raise RuntimeError('acquisition close timeout')
  b=os.read(fd,65536);off=0;ready=False
  while off<len(b):
   w,m,c,l=struct.unpack_from('iIII',b,off);name=b[off+16:off+16+l].split(b'\0',1)[0];off+=16+l
   if name==b'raw.json' and m&(0x8|0x80):ready=True
  if ready:break
assert valid()
os.close(fd)
# A copied, verified acquisition is a temporary derived research input only.
dest=pathlib.Path(sys.argv[2]);dest.write_bytes(target.read_bytes())
