"""Test whether read warmth alone changes allocation of byte-exact automatic copies."""
from experiment import *
def test(directory):
 p=directory/'source';fd=os.open(p,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600);os.ftruncate(fd,N)
 os.posix_fallocate(fd,M,unit);os.pwrite(fd,b'\0'*unit,3*M);os.pwrite(fd,sample,5*M);os.fsync(fd);os.close(fd)
 results=[]
 for stage in ('cold','warm'):
  if stage=='warm':observe(p,'read-unwritten',True)
  src=observe(p,'source-'+stage);dst=directory/('copy-'+stage)
  subprocess.run(['cp','--reflink=never','--sparse=auto',str(p),str(dst)],check=True,capture_output=True)
  # Never warm source before the first copy; independent bytes check after both.
  results.append(dict(source=src,dest=observe(dst,'copy-'+stage)))
 expected=digest(p);assert all(digest(directory/('copy-'+stage))==expected for stage in ('cold','warm'))
 return dict(expected=expected,results=results)
if __name__=='__main__':
 out={}
 for kind,base in [('workspace',sys.argv[1]),('tmpfs','/tmp')]:
  with tempfile.TemporaryDirectory(prefix='zs-sparse-coldwarm3917-',dir=base)as d:out[kind]=test(pathlib.Path(d))
 print(json.dumps(out,sort_keys=True,separators=(',',':')))
