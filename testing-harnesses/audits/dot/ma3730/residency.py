"""Read-only test of eviction hints on private copies of one sealed fixture."""
import ctypes as c
from hashlib import sha256
import json
import mmap
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

source=Path(sys.argv[1]).resolve(strict=True)
assert 0<source.stat().st_size<2<<20
size=source.stat().st_size
digest=sha256(source.read_bytes()).hexdigest()
root=Path(sys.argv[2])
root.mkdir(parents=True,exist_ok=True)
page=os.sysconf("SC_PAGE_SIZE")
lib=c.CDLL(None,use_errno=True)
lib.mincore.argtypes=(c.c_void_p,c.c_size_t,c.POINTER(c.c_ubyte))
lib.mincore.restype=c.c_int
def residency(fd):
    with mmap.mmap(fd,size,access=mmap.ACCESS_COPY) as m:
        a=c.addressof(c.c_char.from_buffer(m))
        state=(c.c_ubyte*((size+page-1)//page))()
        if lib.mincore(a,size,state):
            raise OSError(c.get_errno(),"mincore")
        return sum(bool(x&1) for x in state)
def counters():
    return {k:int(v) for k,v in (line.split(":",1) for line in Path("/proc/self/io").read_text().splitlines()) if k in {"read_bytes","syscr","rchar"}}
def hint(fd,who):
    if who=="posix":
        os.posix_fadvise(fd,0,0,os.POSIX_FADV_DONTNEED)
    elif who=="raw":
        if os.uname().machine!="x86_64":
            raise RuntimeError("raw syscall control requires Linux amd64")
        if lib.syscall(c.c_long(221),c.c_long(fd),c.c_long(0),c.c_long(0),c.c_long(4),c.c_long(0),c.c_long(0)):
            raise OSError(c.get_errno(),"fadvise64")
    elif who=="other-process":
        subprocess.run([sys.executable,"-c","import os,sys; fd=os.open(sys.argv[1],os.O_RDONLY); os.posix_fadvise(fd,0,0,os.POSIX_FADV_DONTNEED); os.close(fd)",f"/proc/{os.getpid()}/fd/{fd}"],check=True)
    elif who!="warm":
        raise ValueError(who)
def case(path,ro,h,held):
    shutil.copyfile(source,path)
    with path.open("rb" if ro else "r+b",buffering=0) as f:
        fd=f.fileno()
        os.fsync(fd)
        assert sha256(os.pread(fd,size,0)).hexdigest()==digest
        mm=None
        if held:
            mm=mmap.mmap(fd,size,access=mmap.ACCESS_COPY)
            for i in range(0,size,page):
                _=mm[i]
        pre=residency(fd)
        hint(fd,h)
        after=residency(fd)
        if mm is not None:
            mm.close()
        before=counters()
        have=os.pread(fd,size,0)
        afterIO=counters()
        assert sha256(have).hexdigest()==digest
        return {"ro":ro,"hint":h,"touched_mapping":held,"before":pre,"after":after,"read_bytes":afterIO["read_bytes"]-before["read_bytes"]}
cases=[]
with tempfile.TemporaryDirectory(dir=root) as td:
    n=0
    for r in range(3):
        for ro,h,held in ((True,"warm",False),(True,"posix",False),(False,"posix",False),(True,"raw",False),(True,"other-process",False),(True,"posix",True)):
            cases.append(case(Path(td)/str(n),ro,h,held))
            n+=1
print(json.dumps({"input":digest,"bytes":size,"page_size":page,"cases":cases},indent=2))
