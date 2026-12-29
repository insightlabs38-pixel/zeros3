"""Read-only extent observation of own test files; no block-device addressing."""
import errno,fcntl,hashlib,json,os,pathlib,struct,subprocess,sys,tempfile
M=1<<20;N=16*M;unit=1<<18
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()
assert hashlib.sha256(source).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
sample=source[:unit]
def digest(path):
 h=hashlib.sha256()
 with open(path,'rb')as f:
  for b in iter(lambda:f.read(M),b''):h.update(b)
 return h.hexdigest()
def seek(fd):
 out=[];pos=0
 while pos<N:
  try:a=os.lseek(fd,pos,os.SEEK_DATA)
  except OSError as e:
   if e.errno==errno.ENXIO:break
   return dict(error=e.errno)
  b=os.lseek(fd,a,os.SEEK_HOLE);assert pos<=a<b<=N;out.append([a,b]);pos=b
 return out
def fiemap(fd):
 count=128;buf=bytearray(32+56*count)
 struct.pack_into('<QQIIII',buf,0,0,N,1,0,count,0)
 try:fcntl.ioctl(fd,0xc020660b,buf,True)
 except OSError as e:return dict(error=e.errno)
 _,_,flags,n,nmax,_=struct.unpack_from('<QQIIII',buf,0);assert n<=count and nmax==count
 out=[]
 for i in range(n):
  logical,_,length,_,_,ef,_,_,_=struct.unpack_from('<QQQQQIIII',buf,32+i*56)
  # Deliberately omit physical addresses; only logical extent ranges and flags.
  out.append(dict(offset=logical,length=length,flags=ef & ~1,unwritten=bool(ef&0x800)))
 return out
def observe(path,label,read=False):
 fd=os.open(path,os.O_RDONLY)
 try:
  if read:
   for off in (M,3*M,5*M,7*M,9*M):assert len(os.pread(fd,unit,off))==unit
  st=os.fstat(fd);return dict(label=label,allocated=st.st_blocks*512,seek=seek(fd),extents=fiemap(fd))
 finally:os.close(fd)
def run(directory):
 p=directory/'original.bin'
 fd=os.open(p,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600);os.ftruncate(fd,N)
 os.posix_fallocate(fd,M,unit)
 os.pwrite(fd,b'\0'*unit,3*M)
 os.pwrite(fd,sample,5*M)
 os.pwrite(fd,sample,7*M)
 os.fsync(fd);os.close(fd)
 commands=[]
 def op(*args):
  c=subprocess.run(['fallocate',*args,str(p)],capture_output=True,text=True);commands.append(dict(args=list(args),code=c.returncode,stderr=c.stderr.replace(str(p),'FILE').strip()));return c.returncode
 op('--zero-range','--offset',str(9*M),'--length',str(unit))
 op('--punch-hole','--keep-size','--offset',str(7*M+unit//2),'--length',str(unit//2))
 states=[observe(p,'before-read'),observe(p,'after-explicit-read',True)]
 want=bytearray(N);want[5*M:5*M+unit]=sample;want[7*M:7*M+unit]=sample
 if commands[1]['code']==0:want[7*M+unit//2:7*M+unit]=b'\0'*(unit//2)
 expected=hashlib.sha256(want).hexdigest();assert digest(p)==expected
 states.append(observe(p,'after-full-logical-read'))
 for mode in ('always','never','auto'):
  dst=directory/f'copy-{mode}.bin'
  subprocess.run(['cp','--reflink=never',f'--sparse={mode}',str(p),str(dst)],check=True,capture_output=True)
  assert digest(dst)==expected and dst.stat().st_size==N
  states.append(observe(dst,'copy-'+mode))
 return dict(expected=expected,logical=N,commands=commands,states=states)
if __name__=='__main__':
 reports={}
 for kind,base in [('workspace',sys.argv[1]),('tmpfs','/tmp')]:
  with tempfile.TemporaryDirectory(prefix='zs-sparse3917-',dir=base)as d:
   reports[kind]=run(pathlib.Path(d))
 print(json.dumps(reports,sort_keys=True,separators=(',',':')))
