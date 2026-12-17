#!/usr/bin/env python3
"""Preserve explicitly pinned scratch trees of already closed audits."""
from pathlib import Path
import argparse
import hashlib
import json
import os
import shutil
import stat
import subprocess
import tarfile
import tempfile

parent = Path("/tmp/zs-cross-reader.VQF8za")
root = parent / "go-build2880852467"
archive = parent / "go-build2880852467.tar.zst"
receipt = parent / "go-build2880852467.archive.json"

def sha(path):
    with path.open("rb") as src:
        return hashlib.file_digest(src,"sha256").hexdigest()

def inventory(tree):
    out={}
    assert tree.is_dir() and not tree.is_symlink()
    mode=tree.stat()
    assert mode.st_uid==os.getuid()
    for p in [tree,*sorted(tree.rglob("*"))]:
        s=p.lstat()
        assert s.st_uid==os.getuid() and s.st_dev==mode.st_dev
        name=p.relative_to(parent).as_posix()
        if stat.S_ISDIR(s.st_mode):out[name]=["d",stat.S_IMODE(s.st_mode)]
        else:
            assert stat.S_ISREG(s.st_mode) and s.st_nlink==1,p
            out[name]=["f",stat.S_IMODE(s.st_mode),s.st_size,sha(p)]
    return out

def verify(path, members):
    seen={}
    proc=subprocess.Popen(["zstd","-dcq",str(path)],stdout=subprocess.PIPE)
    try:
        with tarfile.open(fileobj=proc.stdout,mode="r|") as t:
            for m in t:
                assert m.name not in seen and m.name in members,m.name
                if m.isdir():seen[m.name]=["d",m.mode]
                else:
                    assert m.isfile(),m.name
                    seen[m.name]=["f",m.mode,m.size,hashlib.file_digest(t.extractfile(m),"sha256").hexdigest()]
        assert seen==members
    finally:
        proc.stdout.close()
        assert proc.wait()==0

def main():
    global parent,root,archive,receipt
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--verify",action="store_true")
    p.add_argument("--tree",choices=("build","small","vendor"),default="build")
    opt=p.parse_args()
    if opt.tree=="small":
        root=parent/"small"
        archive=parent/"small.tar.zst"
        receipt=parent/"small.archive.json"
    if opt.tree=="vendor":
        work=Path.cwd()
        assert Path("ma4502/run.exit").read_text().strip()=="0"
        wheels=Path("/tmp/zs-vx-wheels")
        assert wheels.is_dir() and not wheels.is_symlink()
        subprocess.run(["sha256sum","-c",str(work/"lr1080/raw/wheels.sha256"),
                        str(work/"lr1080/raw/numpy.sha256")],cwd=wheels,check=True,
                       stdout=subprocess.DEVNULL)
        parent=Path("/tmp")
        root=parent/"zs-vx-vendor"
        archive=parent/"zs-audit-vortex-vendor-closed.tar.zst"
        receipt=parent/"zs-audit-vortex-vendor-closed.archive.json"
        assert parent.is_dir() and not parent.is_symlink()
    else:
        assert Path("ma4474/run.exit").read_text().strip()=="0"
        assert Path("ma4474/raw/race.log.race.sha256").is_file()
        assert parent.is_dir() and not parent.is_symlink() and parent.stat().st_uid==os.getuid()
    if archive.exists() or receipt.exists():
        assert archive.is_file() and not archive.is_symlink()
        assert receipt.is_file() and not receipt.is_symlink()
        prev=json.loads(receipt.read_text())
        assert sha(archive)==prev["archive_sha256"]
        members=prev["members"]
        verify(archive,members)
    else:
        assert not opt.verify
        members=inventory(root)
        sizes=sum(item[2] for item in members.values() if item[0]=="f")
        assert 32<<20 <= sizes <= (360 if opt.tree=="vendor" else 160)<<20
        assert shutil.disk_usage(parent).free>=180<<20
        with tempfile.TemporaryDirectory(dir=parent,prefix=".packed-go-scratch.") as tmp:
            candidate=Path(tmp)/"archive.zst"
            feed=subprocess.Popen(["tar","--format=ustar","-cf","-",root.name],cwd=parent,stdout=subprocess.PIPE)
            try:
                packed=subprocess.run(["nice","-n","19","zstd","-1","-q","-T1","-o",str(candidate)],stdin=feed.stdout)
            finally:
                feed.stdout.close()
                assert feed.wait()==0
            assert packed.returncode==0
            verify(candidate,members)
            record=Path(tmp)/"archive.json"
            record.write_text(json.dumps({"archive_sha256":sha(candidate),"members":members},separators=(",",":"))+"\n")
            for f in (candidate,record):
                with f.open("rb") as data:os.fsync(data.fileno())
            os.link(candidate,archive)
            os.link(record,receipt)
            fd=os.open(parent,os.O_RDONLY | os.O_DIRECTORY)
            try:os.fsync(fd)
            finally:os.close(fd)
        verify(archive,members)
    if not opt.verify and root.exists():
        assert inventory(root)==members
        shutil.rmtree(root)
    size=sum(item[2] for item in members.values() if item[0]=="f")
    print(f"verified {len(members)} entries; {size} original -> {archive.stat().st_size} archived bytes")
if __name__=="__main__":main()
