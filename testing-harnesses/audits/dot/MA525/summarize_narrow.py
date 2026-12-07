#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import re
import sys

p=Path(sys.argv[1]);arms=("base","native","alias");receipts={};same=None
for name in arms:
    i=0
    rows=defaultdict(lambda:defaultdict(list)); ids={}
    for l in (p/f"{name}.narrow.log").read_text().splitlines():
        if l=="PASS":i+=1
        if " MA525 " not in l:continue
        x=dict(re.findall(r"(\w+)=(\S+)",l))
        if "input" in x:
            ids[i]=tuple(x[f] for f in ("input","root","recipe"))
        elif "span" in x:
            k=int(x["span"])
            assert int(x["reads"])==(288 if k==65536 else 1536)
            v=rows[i][k]
            assert len(v)==int(x["repeat"])
            v.append(tuple(int(x[f]) for f in ("cpu_ns_op","wall_ns_op","alloc_B_op")))
    assert i==4 and len(ids)==4
    if same is None:same=ids[0]
    assert all(x==same for x in ids.values())
    assert len(rows)==i and all(set(z)=={1024,4096,65536} for z in rows.values())
    assert all(len(x)==6 for z in rows.values() for x in z.values())
    receipts[name]=rows
print("span\tmetric\tbase\tnative\tcpuRelativeToAliasMedian\tcandidateAliasExceeds1.08\tbaseNativeRatios\tbaseAliasRatios")
for size in (1024,4096,65536):
    for j,key in enumerate(("cpu","wall","alloc")):
        q=[[median(x[j] for x in receipts[name][i][size]) for i in range(4)] for name in arms]
        nz=[x/y for x,y in zip(q[1],q[0])]
        az=[x/y for x,y in zip(q[2],q[0])]
        direct=[x/y for x,y in zip(q[1],q[2])]
        print(size,key,median(q[0]),median(q[1]),f"{median(direct):.6f}",sum(v>1.08 for v in direct),",".join(f"{x:.6f}" for x in nz),",".join(f"{x:.6f}" for x in az),sep="\t")
