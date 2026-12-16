#!/usr/bin/env python3
"""Conditional stock-window geometry, separate from signed runtime receipts."""
from pathlib import Path
import json
from statistics import median

root=Path(__file__).resolve().parent.parent
m=json.loads((root/"ma4196/manifest.json").read_text())
print("family target_bytes header requested first_split_at_suffix_eligible suffix_B_median max suffix_total cap128_eligible cap128_B")
for family in ("pythia","olmo"):
    entries=[d for d in m if d["family"]==family]
    step=sorted({d["step"] for d in entries})[1]
    cursor=0
    bounds=[]
    schema={}
    for d in entries:
        if d["step"]!=step:
            continue
        shape=d["shape"]
        width={"F32":4,"F16":2,"BF16":2}[d["dtype"]]
        assert width*shape[0]*shape[1]==d["count"]
        schema[d["role"]]=dict(dtype=d["dtype"],shape=shape,data_offsets=[cursor,cursor+d["count"]])
        bounds.append((cursor,cursor+d["count"],width*65536))
        cursor+=d["count"]
    assert len(bounds)==3
    header=8+len(json.dumps(schema,sort_keys=True,separators=(",",":")).encode())
    length=cursor+header
    assert length in (5943532,6291692)
    window=512<<10
    tails=[]
    for j in range(32):
        off=(j*109881+header-3)%(length-window+1)
        cut=off+(256<<10)-header
        for start,end,w in bounds:
            dx=cut-start
            if start<cut<end and dx%w:
                tails.append(min(end,start+(dx//w+1)*w)-cut)
                break
    keep=[n for n in tails if n<=128<<10]
    print(family,length,header,32,len(tails),round(median(tails)),max(tails),sum(tails),len(keep),sum(keep))
