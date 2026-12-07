#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys

raw=Path(sys.argv[1]); copies=("base","native","alias")
known=None
groups={}
for copy in copies:
    rows=defaultdict(lambda:defaultdict(list))
    identities=defaultdict(dict)
    i=0
    for ln in (raw/f"{copy}.bench.log").read_text().splitlines():
        if ln=="PASS":i+=1
        if " MA522 " not in ln:continue
        d=dict(re.findall(r"(\w+)=(\S+)",ln))
        if "input" in d:
            identities[i][d["file"]]=tuple(d[x] for x in ("input","rep","recipe"))
        if "cell" in d:
            v=rows[i][d["cell"],int(d["span"])]
            assert int(d["reads"])==72 and int(d["repeat"])==len(v)
            v.append(tuple(int(d[x]) for x in ("cpu_ns_op","wall_ns_op","alloc_B_op")))
    assert i==4 and len(identities[0])==4
    if known is None:known=identities[0]
    assert all(identities[j]==known for j in range(i))
    assert all(rows[j].keys()==rows[0].keys() for j in range(i))
    assert len(rows[0])==12 and all(len(x)==4 for row in rows.values() for x in row.values())
    groups[copy]=rows
print("file\tspan\tmetric\tbase\tnative\tnativePair1\tnativePair2\tnativePair3\tnativePair4\taliasPair1\taliasPair2\taliasPair3\taliasPair4")
for file,span in sorted(groups["base"][0]):
    for j,key in enumerate(("cpu_ns_op","wall_ns_op","alloc_B_op")):
        a=[[median(x[j] for x in groups[c][i][file,span]) for i in range(4)] for c in copies]
        ratios=[f"{v/a[0][i]:.6f}" for b in a[1:] for i,v in enumerate(b)]
        print(file,span,key,median(a[0]),median(a[1]),*ratios,sep="\t")
