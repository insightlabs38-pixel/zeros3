#!/usr/bin/env python3
"""Archive exact historical cross-builds from pinned closed batches. Only call under native locks."""
import argparse
import hashlib
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import tarfile
import tempfile

SETS={
    "2305":("zeros3-sealed-2305.xLBmYT",("ma4452","ma4472","ma4480")),
    "2219":("zeros3-sealed-2219.U7j8uY",("ma4422","ma4430")),
    "2208":("zeros3-sealed-2208.OrtEcW",("ma4390","ma4412")),
}
ARCH=("amd64","arm64")
P=A=STAGES=NAMES=None

def digest(p):
    with p.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()

def pinned():
    pins={}
    for m in STAGES:
        d=Path(m)
        assert not d.is_symlink() and (d/"run.exit").read_text().strip()=="0",m
        receipts=dict((file,h) for h,file in
                     (line.split() for line in (d/"raw/build-patches.sha256").read_text().splitlines()))
        for a in ARCH:
            rel=f"../tmp/build-{a}"
            original=P/f"{m}-{a}"
            link=d/"tmp"/f"build-{a}"
            assert link.is_symlink() and Path(os.readlink(link))==original,link
            h=receipts[rel]
            assert re.fullmatch(r"[0-9a-f]{64}",h),h
            pins[original.name]=h
    return pins

def verify(archive,pins,restore=None):
    n=0
    proc=subprocess.Popen(["zstd","-q","-dc","--long=27",str(archive)],stdout=subprocess.PIPE)
    try:
        with tarfile.open(fileobj=proc.stdout,mode="r|") as t:
            for m in t:
                assert n<len(NAMES) and m.name==NAMES[n] and m.isfile()
                assert 28<<20<m.size<38<<20 and m.mode==0o755,m
                src=t.extractfile(m)
                if m.name==restore and not (P/m.name).exists():
                    assert shutil.disk_usage(P).free>m.size+(16<<20)
                    fd,tmp=tempfile.mkstemp(dir=P,prefix=".exact-restore.")
                    try:
                        with os.fdopen(fd,"wb") as dst:
                            shutil.copyfileobj(src,dst)
                            dst.flush();os.fsync(dst.fileno())
                        assert digest(Path(tmp))==pins[m.name]
                        os.chmod(tmp,m.mode);os.link(tmp,P/m.name)
                    finally:
                        Path(tmp).unlink(missing_ok=True)
                else:
                    assert hashlib.file_digest(src,"sha256").hexdigest()==pins[m.name],m.name
                n+=1
        assert n==len(NAMES)
    finally:
        proc.stdout.close()
        assert proc.wait()==0

def sync():
    fd=os.open(P,os.O_RDONLY|os.O_DIRECTORY)
    try:os.fsync(fd)
    finally:os.close(fd)

def main():
    global P,A,STAGES,NAMES
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--set",choices=SETS,default="2305")
    c=p.add_mutually_exclusive_group()
    c.add_argument("--verify",action="store_true")
    c.add_argument("--restore")
    opt=p.parse_args()
    parent,STAGES=SETS[opt.set]
    P=Path("/tmp")/parent
    A=P/"proved-builds.tar.zst"
    NAMES=[f"{m}-{a}" for m in STAGES for a in ARCH]
    assert opt.restore is None or opt.restore in NAMES
    assert P.is_dir() and not P.is_symlink() and P.stat().st_uid==os.getuid()
    pins=pinned()
    def original(name):
        f=P/name
        st=f.lstat()
        assert stat.S_ISREG(st.st_mode) and st.st_uid==os.getuid() and st.st_nlink==1
        assert digest(f)==pins[name],name
        return st.st_size
    if not A.exists():
        assert not (opt.verify or opt.restore)
        assert shutil.disk_usage(P).free>=105<<20
        total=sum(original(name) for name in NAMES)
        with tempfile.TemporaryDirectory(dir=P,prefix=".seal-archive.") as t:
            tmp=Path(t)/"builds.zst"
            feed=subprocess.Popen(["tar","--format=ustar","-cf","-",*NAMES],cwd=P,stdout=subprocess.PIPE)
            try:
                pack=subprocess.run(["nice","-n","19","zstd","-1","-T1","--long=27","-q","-o",str(tmp)],stdin=feed.stdout)
            finally:
                feed.stdout.close()
                assert feed.wait()==0
            assert pack.returncode==0 and tmp.stat().st_size<total
            verify(tmp,pins)
            with tmp.open("rb") as f:os.fsync(f.fileno())
            os.link(tmp,A);sync()
    assert A.is_file() and not A.is_symlink() and A.stat().st_nlink==1
    verify(A,pins,opt.restore)
    if opt.verify or opt.restore:
        if opt.restore:original(opt.restore);sync()
        print(f"verified archived cross-builds SHA256 {digest(A)}")
        return
    existing={n:original(n) for n in NAMES if (P/n).exists()}
    for n in existing:(P/n).unlink()
    sync()
    print(f"archived {len(existing)} exact binaries: {sum(existing.values())} original bytes, {A.stat().st_size} archived bytes; SHA256 {digest(A)}")

if __name__=="__main__":main()
