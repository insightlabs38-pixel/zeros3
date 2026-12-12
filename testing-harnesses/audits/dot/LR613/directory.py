"""File-system probe for sparse inventories after retirement; scratch only."""
from pathlib import Path
from tempfile import TemporaryDirectory
from time import process_time_ns, perf_counter_ns
from statistics import median
import hashlib, os, random, sys

def name(i):
    return hashlib.sha256(f"df79-rep-inventory-{i}".encode()).hexdigest()[:32]+".root"

def make(root, count, keep):
    root.mkdir()
    for i in range(count):
        (root/name(i)).touch()
    for i in range(count-1,keep-1,-1):
        (root/name(i)).unlink()
    return root.stat().st_blocks * 512

def timeit(fn):
    b=perf_counter_ns()
    c=process_time_ns()
    answer=fn()
    return answer, (perf_counter_ns()-b,process_time_ns()-c)

def experiment(d, names, answers):
    fd=os.open(d,os.O_RDONLY|os.O_DIRECTORY)
    try:
        by_name=frozenset(names)
        bound=min(4096,len(names)//4)
        def probe():
            found=set()
            for tag in names:
                try:
                    handle=os.open(tag,os.O_RDONLY,dir_fd=fd)
                except FileNotFoundError:
                    continue
                os.close(handle)
                found.add(tag)
            return found
        def listed():
            result=set()
            with os.scandir(d) as it:
                for i,row in enumerate(it,1):
                    if i>bound:
                        return probe()
                    if row.name in by_name and not row.is_dir(follow_symlinks=False):
                        result.add(row.name)
            for tag in result:
                handle=os.open(tag,os.O_RDONLY,dir_fd=fd)
                os.close(handle)
            return result
        by_arm=[[],[]]
        for rep in range(9):
            for step in range(2):
                arm=(rep+step)%2
                response,t=timeit((probe,listed)[arm])
                assert response==answers
                by_arm[arm].append(t)
        for arm,v in enumerate(by_arm):
            print(d.name,len(names),arm,int(median(x[0] for x in v)),int(median(x[1] for x in v)),
                  f"dir_blocks_bytes={d.stat().st_blocks*512}",f"matches={len(answers)}",flush=True)
    finally:
        os.close(fd)

def main(parent):
    with TemporaryDirectory(prefix="lr613-",dir=parent) as temp:
        root=Path(temp)
        for label,count in [("fresh",128),("retired",8192),("dense",512)]:
            keep=count if label=="dense" else 128
            d=root/label
            allocated=make(d,count,keep)
            print("physical_dir_metadata",label,allocated,flush=True)
            for size in [256,4096,32768]:
                present=set(name(i) for i in range(min(keep,size//2)))
                names=list(present)+[name(i) for i in range(32768,32768+size-len(present))]
                # Fix iteration input before seeded permutation.
                names.sort()
                random.Random(613+size).shuffle(names)
                experiment(d,names,present)

if __name__=="__main__":
    main(sys.argv[1])
