#!/usr/bin/env python3
"""Lossless solid archives for explicitly listed old, reproducible test panels."""
import argparse
import hashlib
import json
import os
import shutil
import stat
import subprocess
import tarfile
import tempfile
from pathlib import Path

names = [f"{stage}/tmp/test-{lane}" for stage in ('lr908','lr912','lr915') for lane in ('stock','direct')]
root=Path("run-tools")
archive=root/"closed-lr908-912-915.test.tar.zst"
record=root/"closed-lr908-912-915.test.archive.json"

def check_path(path):
    assert not path.is_symlink() and path.is_file(),path
    assert not path.parent.is_symlink(),path
    return path

def fingerprints(path):
    path=check_path(path)
    with path.open("rb") as spec:
        h=hashlib.file_digest(spec,"sha256").hexdigest()
    v=path.stat()
    return {"sha256":h,"size":v.st_size,"mode":stat.S_IMODE(v.st_mode)}

def pipecheck(path, expected, restore=False):
    check_path(path)
    p=subprocess.Popen(["zstd","-q","-d","--long=27","-c",str(path)],stdout=subprocess.PIPE)
    got=[]
    try:
        with tarfile.open(fileobj=p.stdout,mode="r|") as t:
            for m in t:
                i=len(got)
                assert i<len(names) and m.name==names[i] and m.isreg(),m.name
                row=expected[m.name]
                assert m.size==row["size"] and (m.mode & 0o777)==row["mode"],m.name
                file=Path(m.name)
                src=t.extractfile(m)
                if restore and not file.exists():
                    assert not file.is_symlink() and not file.parent.is_symlink()
                    assert shutil.disk_usage(file.parent).free>=m.size+(4<<20)
                    h=hashlib.sha256()
                    fd,tmp=tempfile.mkstemp(prefix=".checked-lr-restore-",dir=file.parent)
                    try:
                        with os.fdopen(fd,"wb") as out:
                            for b in iter(lambda:src.read(256<<10),b""):
                                out.write(b);h.update(b)
                            out.flush();os.fsync(out.fileno())
                        assert h.hexdigest()==row["sha256"]
                        os.chmod(tmp,row["mode"])
                        os.link(tmp,file)
                    finally:
                        Path(tmp).unlink(missing_ok=True)
                else:
                    assert hashlib.file_digest(src,"sha256").hexdigest()==row["sha256"],m.name
                    if restore:
                        assert fingerprints(file)==row,file
                got.append(m.name)
        assert got==names
    finally:
        p.stdout.close()
        if p.wait()!=0:
            raise RuntimeError("zstd verification failed")

def fsync_dir(path):
    fd=os.open(path,os.O_RDONLY|os.O_DIRECTORY)
    try: os.fsync(fd)
    finally: os.close(fd)

def put_blob(staged,path):
    tmp=path.with_name(path.name+".part")
    try:
        with staged.open("rb") as a,tmp.open("xb") as b:
            shutil.copyfileobj(a,b)
            b.flush();os.fsync(b.fileno())
        assert fingerprints(staged)["sha256"]==fingerprints(tmp)["sha256"]
        os.link(tmp,path)
        fsync_dir(path.parent)
    finally:
        tmp.unlink(missing_ok=True)

def main():
    global names,archive,record
    parser=argparse.ArgumentParser()
    parser.add_argument("--set",choices=("history-lr","history-ma","history-ma2498","history-ma2526"),default="history-lr")
    choices=parser.add_mutually_exclusive_group()
    choices.add_argument("--restore",action="store_true")
    choices.add_argument("--verify",action="store_true")
    args=parser.parse_args()
    if args.set=="history-ma":
        names=["ma2498/tmp/zeros3.test","ma2526/tmp/baseline.test","ma2526/tmp/candidate.test"]
        archive=root/"closed-ma2498-2526.test.tar.zst"
        record=root/"closed-ma2498-2526.test.archive.json"
    if args.set in ("history-ma2498", "history-ma2526"):
        stage=args.set.removeprefix("history-")
        names=([f"{stage}/tmp/zeros3.test"] if stage=="ma2498" else
               [f"{stage}/tmp/{arm}.test" for arm in ("baseline","candidate")])
        archive=root/f"closed-{stage}.test.tar.zst"
        record=root/f"closed-{stage}.test.archive.json"
    for name in names:
        d=Path(name).parent.parent
        assert check_path(d/"run.exit").read_text().strip()=="0"
    if not (archive.exists() and record.exists()):
        assert not (archive.exists() or record.exists() or args.restore or args.verify), "incomplete existing archive; preserve all originals"
        expected={name:fingerprints(Path(name)) for name in names}
        assert all(4<<20<=row["size"]<=75<<20 and row["mode"]&0o100 for row in expected.values())
        with tempfile.TemporaryDirectory(prefix="closed-lr-artifacts.",dir="/tmp") as loc:
            base=Path(loc)
            a=base/"data.zst"
            feed=subprocess.Popen(["tar","--format=ustar","-cf","-",*names],stdout=subprocess.PIPE)
            try:
                r=subprocess.run(["nice","-n","19","zstd","-1","-q","--long=27","-T1","-o",str(a)],stdin=feed.stdout)
            finally:
                feed.stdout.close()
                first=feed.wait()
            assert first==0 and r.returncode==0
            pipecheck(a,expected)
            assert shutil.disk_usage(archive.parent).free>a.stat().st_size+(24<<20), "not enough ext4 room; originals remain"
            doc=base/"receipt.json"
            doc.write_text(json.dumps({"archive":fingerprints(a),"originals":expected},indent=2)+"\n")
            put_blob(a,archive)
            pipecheck(archive,expected)
            put_blob(doc,record)
    data=json.loads(check_path(record).read_text())
    assert fingerprints(archive)["sha256"]==data["archive"]["sha256"]
    assert set(data["originals"])==set(names)
    pipecheck(archive,data["originals"],args.restore)
    if args.verify:
        print(f"Verified all {len(names)} archived executables without writing any originals.")
    elif not args.restore:
        freed=0
        for name,match in data["originals"].items():
            f=Path(name)
            if f.exists():
                assert fingerprints(f)==match,name
                f.unlink()
                freed+=match["size"]
        print(f"Preserved {len(names)} old test executables in {archive.stat().st_size} verified bytes; released {freed} original bytes.")
    else:
        print(f"Restored {len(names)} exact executable paths.")
if __name__=="__main__":
    main()
