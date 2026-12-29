"""Produce separate cold/warm byte-identical ext4 files without reading cold data."""
import sys,pathlib,json,os,hashlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3917'))
from experiment import *
directory=pathlib.Path(sys.argv[1]);expected=bytearray(N);expected[5*M:5*M+unit]=sample;expected=hashlib.sha256(expected).hexdigest()
cases=[]
for mode in ('cold','warm','explicit'):
 p=directory/(mode+'.bin');fd=os.open(p,os.O_CREAT|os.O_EXCL|os.O_RDWR,0o600);os.ftruncate(fd,N)
 os.posix_fallocate(fd,M,unit);os.pwrite(fd,b'\0'*unit,3*M);os.pwrite(fd,sample,5*M);os.fsync(fd);os.close(fd)
 state=observe(p,mode,mode=='warm');assert isinstance(state['extents'],list)
 cases.append(dict(mode=mode,size=N,sha=expected,state=state))
print(json.dumps(cases,sort_keys=True,separators=(',',':')))
