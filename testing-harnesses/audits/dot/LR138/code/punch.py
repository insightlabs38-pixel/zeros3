"""Offline reclaim probe; punches copies of experimental pack outputs only."""
import hashlib, json, os, pathlib, shutil, subprocess, sys, tempfile

root=pathlib.Path(sys.argv[1]).resolve()
fixtures=pathlib.Path(sys.argv[2]).resolve()
B=4096
for demo in ("small","mixed"):
    src=fixtures/(demo+"-36")/"journal"/"history"
    segs=sorted(src.glob("seg-*.zjh"))
    if len(segs)!=36:raise ValueError("expected exact 36-segment fixtures")
    src_rows=[(f.stat().st_size,hashlib.sha256(f.read_bytes()).digest()) for f in segs]
    for w in (4,12,64):
        orig=root/demo/f"w-{w}"
        for policy in ("half-contiguous","quarter-spread"):
            with tempfile.TemporaryDirectory(prefix="copied-pack-",dir=root) as name:
                scratch=pathlib.Path(name)
                before=after=logical_dead=punched=0
                all_kept=0
                for g, start in enumerate(range(0,len(segs),w)):
                    source=orig/f"b-{g}"
                    copy=scratch/f"b-{g}"
                    shutil.copyfile(source,copy)
                    before+=copy.stat().st_blocks*512
                    regions=[]
                    at=0
                    with copy.open("rb") as f:
                        for i,(n,digest) in enumerate(src_rows[start:start+w],start):
                            if hashlib.sha256(f.read(n)).digest()!=digest:
                                raise ValueError("unexpected pre-image or native segment order")
                            live=(i>=18) if policy=="half-contiguous" else (i%4==0)
                            regions.append((at,at+n,live,digest))
                            at+=n
                    off=None
                    for i,(start,end,live,_) in enumerate(regions+[(at,at,True,b"")]):
                        if live and off is not None:
                            a=(off+B-1)//B*B
                            b=start//B*B
                            if b>a:
                                subprocess.run(["fallocate","--punch-hole","--keep-size","-o",str(a),"-l",str(b-a),str(copy)],check=True)
                                punched+=b-a
                            off=None
                        if not live:
                            logical_dead+=end-start
                            if off is None:off=start
                    with copy.open("rb") as f:
                        for start,end,live,digest in regions:
                            if not live:continue
                            f.seek(start)
                            if hashlib.sha256(f.read(end-start)).digest()!=digest:
                                raise ValueError("a kept segment changed")
                            all_kept+=1
                    after+=copy.stat().st_blocks*512
                print(json.dumps(dict(source=demo,width=w,policy=policy,before=before,after=after,
                    allocated_reclaimed=before-after,punched=punched,logical_dead=logical_dead,exact_survivors=all_kept)))
