#!/usr/bin/env python3
"""Owned Linux file-per-object layout replay. Warm metadata only."""
import hashlib, json, os, random, statistics, sys, tempfile, time
from pathlib import Path
SIZES=(512,8192,24576)
ARMS=(("flat",0),("s16",1),("s256",2),("alias",0))
WIDTH=16384+8
def make_path(base,name,digits):
    return (base/name[:digits] if digits else base)/name
def census(root):
    found=[]
    with os.scandir(root) as it:
        for ent in it:
            if ent.is_dir(follow_symlinks=False):
                with os.scandir(ent.path) as sub:
                    found.extend((x.name,x.stat(follow_symlinks=False).st_blocks) for x in sub)
            else:
                found.append((ent.name,ent.stat(follow_symlinks=False).st_blocks))
    return found
def probe(base,n,tag,digits,samples,names):
    root=base/tag
    root.mkdir()
    data={}
    for i,name in enumerate(names):
        ident=hashlib.sha256(str(i).encode()).digest()
        chunk=(ident*513)[:WIDTH]
        data[name]=chunk
        p=make_path(root,name,digits)
        if digits: p.parent.mkdir(exist_ok=True)
        p.write_bytes(chunk)
    expected=set(names)
    dirs=[root]+([x for x in root.iterdir()] if digits else [])
    bytesdirs=sum(x.stat().st_blocks*512 for x in dirs)
    order=random.Random(317+n).sample(names,min(n,2048))
    raw=[]
    for rep in range(samples):
        a=time.perf_counter_ns()
        rec=census(root)
        b=time.perf_counter_ns()
        assert len(rec)==n and set(name for name,_ in rec)==expected
        charge=sum(x[1] for x in rec)*512
        c=time.perf_counter_ns()
        h=hashlib.sha256()
        for name in order:
            fd=os.open(make_path(root,name,digits),os.O_RDONLY)
            try: chunk=os.pread(fd,WIDTH,0)
            finally: os.close(fd)
            h.update(chunk)
        d=time.perf_counter_ns()
        assert h.digest()==hashlib.sha256(b"".join(data[i] for i in order)).digest()
        raw.append((b-a,d-c))
    result=dict(n=n,arm=tag,dirs=len(dirs),dir_bytes=bytesdirs,data_bytes=charge,read_n=len(order),samples=raw,digest=h.hexdigest())
    return result
def main():
    reverse=int(sys.argv[1])
    for n in SIZES:
        names=[hashlib.sha256(f"objects/range-fixture-{i}".encode()).hexdigest()[:32]+".rpc" for i in range(n)]
        expect=None
        for tag,digits in ARMS[::(1 if not reverse else -1)]:
            with tempfile.TemporaryDirectory(prefix="owned-dir-layout-") as tmp:
                row=probe(Path(tmp),n,tag,digits,5,names)
            key=(row["data_bytes"],row["digest"])
            if expect is None: expect=key
            assert key==expect
            print(json.dumps(row),flush=True)
if __name__=="__main__": main()
