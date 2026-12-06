#!/usr/bin/env python3
"""Compare only equal-demand acquisitions; payload equality checked in Go."""
import json
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

d=Path(sys.argv[1])
rows=defaultdict(dict)
qref=None
for p in sorted((d/"acquisitions").glob("*.log")):
    lines=p.read_text().splitlines()
    if not lines or lines[-1]!="PASS":continue
    q=[s for s in lines if s.startswith("Q80\t")]
    if qref is None:qref=q
    assert len(q)==360 and q==qref,p
    x=[s.split("\t")[1:] for s in lines if s.startswith("NATIVE134\t")]
    assert len(x)==1
    mib,pages,n,*vals=map(int,x[0])
    assert n==len(q)
    i=int(p.stem.rsplit("-",1)[1])
    rows[mib,pages][i]=vals
print("budget_mib\tregion_pages\tn\tgets\tget_bytes\tdisk_hits\tdisk_writes\tdisk_evictions\tfiles\topen_fds\tallocated_b\tpaired_get_byte_ratio\tpaired_write_ratio")
for (mib,pages),rr in sorted(rows.items()):
    base=rows.get((mib,0),{})
    if not base or not (rr.keys() & base.keys()):continue
    r=[rr[i] for i in rr]
    ratios=[(rr[i][1]/base[i][1],rr[i][3]/base[i][3]) for i in rr.keys() & base.keys()]
    print(mib,pages,len(r),*(median(col) for col in zip(*r)),*(round(median(col),4) for col in zip(*ratios)),sep="\t")
h=defaultdict(list)
for p in (d/"heldout-receipts").glob("*.jsonl"):
    for l in p.read_text().splitlines():
        x=json.loads(l)
        h[x["Revision"],x["Pass"]].append(x)
if h:
    print("heldout_region\tpass\tn\tuseful\tget_bytes\tgets\tdisk_hits\tdisk_writes\tdisk_evictions")
    for (reg,phase),r in sorted(h.items(),key=lambda p:(int(p[0][0]),p[0][1])):
        print(reg,phase,len(r),*(median([x[k] for x in r]) for k in ("Useful","GetBytes","Gets","DiskHits","DiskWrites","DiskEvictions")),sep="\t")
