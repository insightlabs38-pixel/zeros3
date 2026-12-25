import os,ctypes,pathlib,time,hashlib,tempfile,statistics,json,errno,sys
# Ordinary owned temporary-directory publication; no remote access or privilege changes.
libc=ctypes.CDLL(None,use_errno=True)
libc.linkat.argtypes=[ctypes.c_int,ctypes.c_char_p,ctypes.c_int,ctypes.c_char_p,ctypes.c_int]
libc.linkat.restype=ctypes.c_int
AT_EMPTY_PATH=0x1000
raw=pathlib.Path(sys.argv[1]).read_bytes()
def run(root,size,reps):
 with tempfile.TemporaryDirectory(prefix='stage872-',dir=root) as td:
  d=os.open(td,os.O_RDONLY|os.O_DIRECTORY)
  payload=raw[:size];expected=hashlib.sha256(payload).digest()
  assert len(payload)==size
  # First probe the documented native unnamed creation/link method on a single empty file.
  if not hasattr(os,'O_TMPFILE'):return {'root':root,'size':size,'status':'unsupported flag'}
  try:
   f=os.open(td,os.O_TMPFILE|os.O_RDWR,0o600)
   try:
    if libc.linkat(f,b'',d,b'probe',AT_EMPTY_PATH):
     err=ctypes.get_errno();return {'root':root,'size':size,'status':'native link unavailable','errno':err,'reason':os.strerror(err)}
   finally:os.close(f)
   os.unlink('probe',dir_fd=d);os.fsync(d)
  except OSError as e:return {'root':root,'size':size,'status':'native open unavailable','errno':e.errno,'reason':str(e)}
  out=[]
  for rep in range(reps):
   for j in range(2):
    mode=(rep+j)%2;dest=f'published-{rep}-{mode}';temp=f'stage-{rep}-{mode}'
    t=time.monotonic_ns();c=time.process_time_ns()
    if mode==0:f=os.open(temp,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600,dir_fd=d)
    else:f=os.open(td,os.O_TMPFILE|os.O_RDWR,0o600)
    opened=time.monotonic_ns()
    try:
     off=0
     while off<len(payload):off+=os.write(f,payload[off:])
     os.fsync(f);synced=time.monotonic_ns()
     if mode==0:os.rename(temp,dest,src_dir_fd=d,dst_dir_fd=d)
     else:
      if libc.linkat(f,b'',d,dest.encode(),AT_EMPTY_PATH):raise OSError(ctypes.get_errno(),os.strerror(ctypes.get_errno()))
     os.fsync(d);end=time.monotonic_ns();cpu=time.process_time_ns()-c
    finally:os.close(f)
    target=pathlib.Path(td)/dest
    got=target.read_bytes()
    if len(got)!=size or hashlib.sha256(got).digest()!=expected or got!=payload:raise RuntimeError('exact source mismatch')
    os.unlink(dest,dir_fd=d);os.fsync(d)
    out.append({'rep':rep,'mode':mode,'open_ns':opened-t,'data_sync_ns':synced-opened,'publish_dirsync_ns':end-synced,'wall_ns':end-t,'cpu_ns':cpu})
  os.close(d)
  return {'root':root,'size':size,'status':'pass','source_sha256':expected.hex(),'rows':out}
for root in ('/tmp',sys.argv[2]):
 for size in (4096,1<<20,4<<20):
  x=run(root,size,8);print(json.dumps(x),flush=True)
