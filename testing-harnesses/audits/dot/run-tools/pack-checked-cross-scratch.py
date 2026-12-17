#!/usr/bin/env python3
"""Archive only checked scratch cross-builds of named closed stages."""
from pathlib import Path
import argparse
import gzip
import hashlib
import os
import re
import shutil
import stat
import tempfile

CLOSED=("ma4996","ma5000","ma5002","ma5032","ma5038")
ARCH=("amd64","arm64")

def digest(p,compressed=False):
    with (gzip.open(p,"rb") if compressed else p.open("rb")) as src:
        return hashlib.file_digest(src,"sha256").hexdigest()

def sync(p):
    fd=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(fd)
    finally:os.close(fd)

def pins(stage,arch):
    d=Path(stage)
    out=d/"tmp"/f"build-{arch}"
    if not out.is_symlink():return None
    proof=d/"accepted-phases.json"
    assert not d.is_symlink() and not proof.is_symlink() and proof.stat().st_size>0
    assert (d/"run.exit").read_text().strip()=="0"
    target=Path(os.readlink(out))
    assert re.fullmatch(r"/tmp/zeros3-checked-cross-result\.[A-Za-z0-9]{6}/build-"+arch,str(target)),target
    if not target.parent.exists():return None  # older cloud scratch may be gone
    assert target.parent.is_dir() and not target.parent.is_symlink() and target.parent.stat().st_uid==os.getuid()
    logs=d/"raw"
    sha=(logs/f"linux-{arch}.log.linux-{arch}-artifact.sha256").read_text().strip()
    summary=[h for h,p in (ln.split() for ln in (logs/"build-patches.sha256").read_text().splitlines())
             if p==f"../tmp/build-{arch}"]
    assert summary==[sha] and re.fullmatch(r"[a-f0-9]{64}",sha),stage
    return out,target,sha

def check_raw(target,sha):
    info=target.lstat()
    assert stat.S_ISREG(info.st_mode) and info.st_uid==os.getuid() and info.st_nlink==1
    assert 16<<20 <= info.st_size <= 65<<20 and info.st_mode&0o111,target
    assert digest(target)==sha,target
    return info.st_size

def checked_z(p,sha):
    assert not p.is_symlink() and p.is_file() and digest(p,True)==sha,p

def preserve(out,target,sha):
    a=target.with_name(target.name+".gz")
    linked=out.with_name(out.name+".gz")
    if linked.is_symlink():
        assert Path(os.readlink(linked))==a
    else:
        assert not linked.exists()
    if not target.exists():
        assert linked.is_symlink()
        checked_z(a,sha)
        return 0
    n=check_raw(target,sha)
    if a.exists():
        checked_z(a,sha)
    else:
        if shutil.disk_usage(target.parent).free<90<<20:return 0
        fd,name=tempfile.mkstemp(dir=target.parent,prefix=".cross-verified.")
        t=Path(name)
        try:
            with os.fdopen(fd,"wb") as f:
                with gzip.GzipFile(filename="",fileobj=f,mode="wb",mtime=0,compresslevel=1) as z,target.open("rb") as src:
                    shutil.copyfileobj(src,z,262144)
                f.flush();os.fsync(f.fileno())
            checked_z(t,sha)
            os.link(t,a);sync(target.parent)
        finally:
            t.unlink(missing_ok=True)
    if not linked.is_symlink():
        linked.symlink_to(a)
        sync(linked.parent)
    assert check_raw(target,sha)==n
    checked_z(a,sha)
    target.unlink()
    sync(target.parent)
    gain=n-a.stat().st_size
    assert gain>0
    print(f"{out}: exact archived cross output {sha}; {gain} scratch bytes recovered")
    return gain

def restore(out,target,sha):
    a=Path(os.readlink(out.with_name(out.name+".gz")))
    assert a==target.with_name(target.name+".gz")
    checked_z(a,sha)
    if not target.exists():
        fd,name=tempfile.mkstemp(dir=target.parent,prefix=".cross-restored.")
        t=Path(name)
        try:
            with os.fdopen(fd,"wb") as f,gzip.open(a,"rb") as z:
                shutil.copyfileobj(z,f,262144)
                f.flush();os.fsync(f.fileno())
            assert digest(t)==sha
            os.chmod(t,0o755);os.link(t,target)
        finally:
            t.unlink(missing_ok=True)
        sync(target.parent)
    check_raw(target,sha)

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("--min-free",type=int,default=620<<20)
p.add_argument("--restore",choices=CLOSED)
p.add_argument("--arch",choices=ARCH)
x=p.parse_args()
if x.restore:
    assert x.arch
    restore(*pins(x.restore,x.arch))
else:
    assert not x.arch and x.min_free>=0
    for stage in CLOSED:
        for arch in ARCH:
            if shutil.disk_usage("/tmp").free>=x.min_free:break
            p=pins(stage,arch)
            if p:preserve(*p)
