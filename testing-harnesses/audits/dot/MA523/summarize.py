#!/usr/bin/env python3
import re
import sys
from collections import defaultdict
from pathlib import Path
from statistics import median

path=Path(sys.argv[1])
variants=["base","native","partial","alias"]
all_runs=[]
all_ids=[]
for name in variants:
    idx=0; ids=defaultdict(dict); p=defaultdict(dict)
    stats=defaultdict(lambda:defaultdict(list))
    for ln in (path/f"{name}.bench.log").read_text().splitlines():
        if ln=="PASS": idx+=1
        if " MA517 " not in ln: continue
        r=dict(re.findall(r"(\w+)=(\S+)",ln))
        if "digest" in r:
            ids[idx][r["corpus"]]=(r["digest"],r["bytes"],r["frames"])
        if "physical" in r:
            p[idx][r["physical"]]=(r["readAts"],r["readBytes"])
        if "cell" in r:
            seq=stats[idx][r["cell"],r["mode"]]
            assert len(seq)==int(r["repeat"]) and int(r["scans"])==48
            seq.append(tuple(int(r[k]) for k in ("cpu_ns","wall_ns","alloc_B","allocs")))
    assert idx==2 and ids[0]==ids[1] and p[0]==p[1]
    assert set(stats[0])==set(stats[1]) and len(stats[0])==6
    assert all(len(seq)==4 for x in stats.values() for seq in x.values())
    all_runs.append(stats);all_ids.append((ids[0],p[0]))
assert all(x==all_ids[0] for x in all_ids)
print("corpus\tmode\tmetric\tbase\tnative\tnativePair0\tnativePair1\tpartialPair0\tpartialPair1\taliasPair0\taliasPair1")
for a,b in sorted(all_runs[0][0]):
    for i,k in enumerate(("cpu_ns","wall_ns","alloc_B","allocs")):
        cells=[[tuple(x[i] for x in r[j][a,b]) for j in (0,1)] for r in all_runs]
        base=[median(x) for x in cells[0]]
        ratios=[f"{median(v)/base[j]:.6f}" for alt in cells[1:] for j,v in enumerate(alt)]
        print(a,b,k,median(cells[0][0]+cells[0][1]),median(cells[1][0]+cells[1][1]),*ratios,sep="\t")
