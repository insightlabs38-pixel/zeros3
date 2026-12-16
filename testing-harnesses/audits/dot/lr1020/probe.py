"""Check advisory page eviction on self-created files only. Linux, no global drops."""
import ctypes as c
import hashlib,json,mmap,os,random,subprocess,tempfile
from pathlib import Path

page=os.sysconf("SC_PAGE_SIZE")
lib=c.CDLL(None,use_errno=True)
lib.mincore.argtypes=(c.c_void_p,c.c_size_t,c.POINTER(c.c_ubyte))
lib.mincore.restype=c.c_int

def snapshot(mapping,n):
    ptr=c.c_ubyte.from_buffer(mapping)
    vec=(c.c_ubyte*((n+page-1)//page))()
    rc=lib.mincore(c.addressof(ptr),n,vec)
    if rc:
        err=c.get_errno()
        raise OSError(err,os.strerror(err))
    return sum(int(x)&1 for x in vec)

def resident(fd,n):
    with mmap.mmap(fd,n,access=mmap.ACCESS_COPY) as m:
        return snapshot(m,n)

def scoped(root,mode):
    size=4<<20
    raw=random.Random(9206).randbytes(size)
    expected=hashlib.sha256(raw).hexdigest()
    with tempfile.TemporaryDirectory(prefix="lr1020-",dir=root) as tmp:
        p=Path(tmp)/"dedicated-read-fixture"
        with p.open("w+b") as f:
            f.write(raw); f.flush();os.fsync(f.fileno())
            fd=f.fileno()
            assert hashlib.sha256(os.pread(fd,size,0)).hexdigest()==expected
            before=resident(fd,size)
            hint=None
            if mode=="fresh":
                os.posix_fadvise(fd,0,size,os.POSIX_FADV_DONTNEED)
                hint=resident(fd,size)
            elif mode=="already-mapped":
                with mmap.mmap(fd,size,access=mmap.ACCESS_COPY) as mapping:
                    assert sum(mapping[i] for i in range(0,size,page))==sum(raw[::page])
                    os.posix_fadvise(fd,0,size,os.POSIX_FADV_DONTNEED)
                    hint=snapshot(mapping,size)
            elif mode=="no-hint":
                hint=resident(fd,size)
            else:raise AssertionError(mode)
            if mode=="fresh":
                os.posix_fadvise(fd,0,size,os.POSIX_FADV_RANDOM)
            center=size//2
            assert os.pread(fd,page,center)==raw[center:center+page]
            after_range=resident(fd,size)
            assert hashlib.sha256(os.pread(fd,size,0)).hexdigest()==expected
            after_full=resident(fd,size)
        kind=subprocess.check_output(["stat","-f","-c","%T",str(root)],text=True).strip()
        return dict(fs=kind,mode=mode,bytes=size,page_size=page,warm=before,
                    pread_before=hint,after_one_range=after_range,after_whole=after_full,sha256=expected)

if __name__=="__main__":
    for label,path in {"workspace":Path.cwd(),"tmpfs":Path("/tmp")}.items():
        for condition in ("no-hint","fresh","already-mapped"):
            payload=scoped(path,condition)|{"backing":label}
            print(json.dumps(payload,separators=(",",":")))
