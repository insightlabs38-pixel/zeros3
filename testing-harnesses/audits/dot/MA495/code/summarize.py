#!/usr/bin/env python3
"""Require identical producer dispositions and native identities per process."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def rows(path):
    series=[]
    current=defaultdict(list)
    sources={}
    exclusion={}
    for ln in path.read_text().splitlines():
        if ln.startswith("ok"):
            assert len(sources)+len(exclusion)==7
            assert all(len(x)==4 for x in current.values())
            assert set(current)=={(f,m) for f in sources for m in ("ordinary","noGC")}
            series.append((current,sources,exclusion))
            current,sources,exclusion=defaultdict(list),{},{}
        elif "MA495 input=" in ln or "MA495 excluded " in ln or "MA495 file=" in ln:
            r=dict(re.findall(r"(\w+)=(\S+)",ln))
            name=r["file"]
            if "excluded" in ln:
                exclusion[name]=ln.split(" MA495 excluded ",1)[1]
            elif "rep" in r:
                sources[name]=tuple(r[k] for k in ("input","rep","recipe","bytes"))
            else:
                item=current[name,r["mode"]]
                assert len(item)==int(r["repeat"]) and r["reads"]=="72"
                item.append(tuple(int(r[k]) for k in ("cpu_ns_op","allocation_B_op","gc","wall_ns_op","allocs_op")))
    assert len(series)==2
    return series

base,memo=map(rows,map(Path,sys.argv[1:]))
assert base[0][1:]==base[1][1:]==memo[0][1:]==memo[1][1:]
print("file\tmode\tmetric\tbase_median\tmemo_median\tpair1_ratio\tpair2_ratio")
for case in sorted(base[0][0]):
    for ix,name in enumerate(("cpu_ns_op","allocation_B_op","gc","wall_ns_op","allocs_op")):
        a=[[v[ix] for v in b[0][case]] for b in base]
        c=[[v[ix] for v in b[0][case]] for b in memo]
        ratio=lambda i:float(median(c[i])/median(a[i])) if median(a[i]) else 1.0 if median(c[i])==0 else float("inf")
        print(*case,name,median(a[0]+a[1]),median(c[0]+c[1]),round(ratio(0),6),round(ratio(1),6),sep="\t")
