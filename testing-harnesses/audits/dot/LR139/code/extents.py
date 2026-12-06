"""Offline representation and exact copy experiment on generated V4 files."""
import os, pathlib, sys, hashlib, json, tempfile, shutil, time, fcntl, struct, errno, statistics

src=pathlib.Path(sys.argv[1]).resolve()
scratch=pathlib.Path(sys.argv[2]).resolve()
scratch.mkdir(exist_ok=True)
BLOCK=4096
FICLONERANGE=0x4020940D
def pages(path):
    blob=path.read_bytes()
    seen={}
    for row in path.with_suffix(".tsv").read_text().splitlines():
        lane,offset,length,sha=row.split("\t")
        n,o=int(length),int(offset)
        if hashlib.sha256(blob[o:o+n]).hexdigest()!=sha:raise ValueError("invalid source page evidence")
        key=(lane,n,sha)
        if key in seen:raise ValueError("ambiguous duplicate")
        seen[key]=o
    return blob,seen
def merged_ranges(a,b):
    runs=[]
    picks=sorted((new, a[key], key[1]) for key,new in b.items() if key in a)
    for new,old,n in picks:
        if runs and new==runs[-1][0]+runs[-1][2] and old==runs[-1][1]+runs[-1][2]:
            x,y,n0=runs[-1]
            runs[-1]=(x,y,n0+n)
        else:runs.append((new,old,n))
    return runs
def alignment(runs):
    out=[]
    for new,old,n in runs:
        if (new-old)%BLOCK:continue
        prefix=(-new)%BLOCK
        body=max(0,(n-prefix)//BLOCK*BLOCK)
        if body:out.append((new+prefix,old+prefix,body))
    return out
def emit(dstfd,expect,start,end):
    o=start
    while o<end:
        n=os.pwrite(dstfd,expect[o:min(end,o+(256<<10))],o)
        if n<1:raise RuntimeError("short write")
        o+=n
def copythrough(source,result,expect,runs,usecopy):
    moves=0
    user_bytes=0
    at=0
    if usecopy:
        for new,old,n in runs:
            emit(result,expect,at,new)
            user_bytes+=new-at
            copied=0
            while copied<n:
                k=os.copy_file_range(source,result,n-copied,offset_src=old+copied,offset_dst=new+copied)
                if k<1:raise RuntimeError("short copy")
                copied+=k
            moves+=n
            at=new+n
    emit(result,expect,at,len(expect))
    user_bytes+=len(expect)-at
    os.ftruncate(result,len(expect))
    os.fsync(result)
    return moves,user_bytes
for trace in sorted(src.iterdir()):
    if not trace.is_dir():continue
    states=sorted(trace.glob("*.v4"))
    if len(states)!=5:raise ValueError("incomplete checkpoint states")
    for prior,nextp in zip(states,states[1:]):
        old,a=pages(prior)
        expect,b=pages(nextp)
        runs=merged_ranges(a,b)
        joint=alignment(runs)
        for new,oldoff,n in runs:
            if expect[new:new+n]!=old[oldoff:oldoff+n]:raise ValueError("reuse data mismatch")
        clone_status="no-suitable-aligned-range"
        with prior.open("rb") as parent:
            if joint:
                new,off,n=joint[0]
                with tempfile.TemporaryFile(dir=scratch) as probe:
                    try:
                        fcntl.ioctl(probe.fileno(),FICLONERANGE,struct.pack("qQQQ",parent.fileno(),off,n,new))
                    except OSError as e:clone_status=f"{e.errno}:{errno.errorcode.get(e.errno,'unknown')}"
                    else:
                        if os.pread(probe.fileno(),n,new)!=expect[new:new+n]:raise ValueError("clone output differs")
                        clone_status="exact"
            measured={"full":[],"copy":[]}
            counts={}
            for sample in range(6):
                for mode in (("full","copy") if sample%2==0 else ("copy","full")):
                    with tempfile.TemporaryFile(dir=scratch) as dest:
                        t=time.monotonic_ns()
                        try:kernel,written=copythrough(parent.fileno(),dest.fileno(),expect,runs,mode=="copy")
                        except OSError as e:
                            if mode!="copy":raise
                            counts[mode]={"errno":e.errno};continue
                        elapsed=time.monotonic_ns()-t
                        if os.pread(dest.fileno(),len(expect)+1,0)!=expect:raise ValueError("reconstructed bytes differ")
                        physical=os.fstat(dest.fileno()).st_blocks*512
                        measured[mode].append(elapsed)
                        counts[mode]={"kernel_copy_B":kernel,"user_write_B":written,"allocated_B":physical}
            print(json.dumps(dict(trace=trace.name,to=nextp.stem,whole_B=len(expect),
                pages_B=sum(k[1] for k in b),candidate_B=sum(r[2] for r in runs),
                aligned_B=sum(r[2] for r in joint),runs=len(runs),clone_status=clone_status,
                sha256=hashlib.sha256(expect).hexdigest(),counts=counts,
                med_ns={m:statistics.median(x) if x else None for m,x in measured.items()},
                exact_samples={m:len(x) for m,x in measured.items()})),flush=True)
