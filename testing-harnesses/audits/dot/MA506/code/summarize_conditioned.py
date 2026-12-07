#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def parse(p):
    source=[{},{}]
    offset=[{},{}]
    rows=[defaultdict(list),defaultdict(list)]
    i=0
    for ln in p.read_text().splitlines():
        if ln=="PASS":
            i+=1
            continue
        if "MA506" not in ln:continue
        k=dict(re.findall(r"(\w+)=(\S+)",ln))
        if not k:continue
        if "root" in k:
            source[i][k["name"]]=tuple(k[m] for m in ("input","root","recipe","affected_pages"))
        if "offsets" in k:
            offset[i][k["name"],k["span"],k["modeled"]]=(k["offsets"],k["points"])
        if "reads" in k:
            cell=rows[i][k["file"],k["span"],k["modeled"]]
            assert len(cell)==int(k["repeat"]) and int(k["reads"])==192
            cell.append(tuple(int(k[f]) for f in ("cpu_ns_op","wall_ns_op","alloc_B_op","allocs_op","gc")))
    assert i==2 and source[0]==source[1] and offset[0]==offset[1] and len(source[0])>=3
    assert rows[0].keys()==rows[1].keys()==offset[0].keys()
    assert all(len(r)==3 for block in rows for r in block.values())
    return rows,source[0],offset[0]

path=Path(sys.argv[1]); (a,a_src,a_offsets)=parse(path/'base.bench.log')
print("variant\tfile\tbytes\tcontains_modeled\tmetric\tbase_median\tvar_median\tpaired1_ratio\tpaired2_ratio")
for label in ('extent','alias'):
    b,s,o=parse(path/f'{label}.bench.log')
    assert s==a_src and o==a_offsets
    for key in sorted(a[0]):
        for i,metric in enumerate(("cpu_ns_op","wall_ns_op","alloc_B_op","allocs_op","gc")):
            x=[[v[i] for v in proc[key]] for proc in a]
            y=[[v[i] for v in proc[key]] for proc in b]
            ratios=[median(y[k])/median(x[k]) if median(x[k]) else 1.0 if not median(y[k]) else float('inf') for k in (0,1)]
            print(label,*key,metric,median(x[0]+x[1]),median(y[0]+y[1]),*(round(x,6) for x in ratios),sep='\t')
print(f"{6*len(a_offsets)*3*192} physically checked measurements",file=sys.stderr)
