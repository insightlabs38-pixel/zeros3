import os,pathlib,tempfile,time,hashlib,statistics,json,sys,re
src=pathlib.Path(sys.argv[1]).read_bytes()
root=pathlib.Path(sys.argv[2])
# Python build may omit wrappers for the ordinary Linux UAPI constants.
# Read installed headers; no probing alternate privileged syscall paths.
uapi=pathlib.Path("/usr/include/linux/fs.h").read_text()
flags={}
for name in ("RWF_SYNC","RWF_DSYNC"):
 m=re.search(r"^#define\s+"+name+r"\s+\(\(__kernel_rwf_t\)(0x[0-9a-fA-F]+)\)",uapi,re.M)
 if hasattr(os,name):flags[name]=getattr(os,name)
 elif m:flags[name]=int(m.group(1),16)

def write_all(fd,b,off,mode):
 n=0;calls=0
 while n<len(b):
  if mode=='pwrite+fsync':k=os.pwrite(fd,b[n:],off+n)
  else:k=os.pwritev(fd,[memoryview(b)[n:]],off+n,flags[mode])
  if k<=0:raise OSError("short write")
  n+=k;calls+=1
 if mode=='pwrite+fsync':os.fsync(fd);calls+=1
 return calls
for p in ('/tmp',str(root)):
 for size in (4096,65536,1048576):
  modes=['pwrite+fsync']+[x for x in ('RWF_SYNC','RWF_DSYNC') if x in flags and hasattr(os,'pwritev')]
  out=[]
  for rep in range(6):
   for m in modes[rep%len(modes):]+modes[:rep%len(modes)]:
    with tempfile.TemporaryDirectory(prefix='syncwrite882-',dir=p) as d:
     path=pathlib.Path(d)/'groups';fd=os.open(path,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600)
     dfd=os.open(d,os.O_RDONLY|os.O_DIRECTORY)
     # Existing file and directory durable before the group timings.
     os.fsync(fd);os.fsync(dfd)
     times=[];cpu=[];calls=0;want=bytearray();reason=None
     try:
      for j in range(8):
       at=(j*18743+rep*6931)%(len(src)-size);b=src[at:at+size];off=len(want);want.extend(b)
       t=time.monotonic_ns();c=time.process_time_ns()
       try:calls+=write_all(fd,b,off,m)
       except OSError as e:reason={'errno':e.errno,'error':str(e)};break
       times.append(time.monotonic_ns()-t);cpu.append(time.process_time_ns()-c)
     finally:os.close(fd);os.close(dfd)
     if reason is None:
      got=path.read_bytes()
      if got!=want or hashlib.sha256(got).digest()!=hashlib.sha256(want).digest():raise RuntimeError("exact file replay")
     out.append({'rep':rep,'mode':m,'status':'pass' if reason is None else 'native flag unavailable','error':reason,'groups':len(times),'calls':calls,'wall_ns':times,'cpu_ns':cpu,'bytes':len(want) if reason is None else 0})
  print(json.dumps({'root':p,'size':size,'rows':out}),flush=True)
