#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import argparse
ap=argparse.ArgumentParser()
ap.add_argument("log",type=Path)
ap.add_argument("--expected",type=int,default=6)
args=ap.parse_args()
cells={}
proofs=defaultdict(set)
for line in args.log.read_text().splitlines():
    if line.startswith("VARIANT139 "):
        _,round_,tag=line.split()
    if not line.startswith("EVIDENCE139\t"):
        continue
    _,shape,gc,n,width,raw,charge,t,heap,alloc,pack,body=line.split("\t")
    key=(shape,gc,tag,round_)
    assert key not in cells,key
    cells[key]=(int(t),int(heap),int(alloc))
    proofs[shape].add((n,width,raw,charge,pack,body))
for shape,proof in proofs.items():
    assert len(proof)==1,(shape,proof)
print("shape lane n time_ms_p50 median_paired_time_ratio alloc_bytes_p50 profiled_heap_bytes_p50 match_pack")
for shape in ("compressed","raw","mix","small","authentic"):
    if shape not in proofs:
        assert args.expected==0,shape
        continue
    for tag in ("base","logical","recycle","both"):
        rows=[v for (sh,gc,t,i),v in cells.items() if (sh,gc,t)==(shape,"0",tag)]
        pairs=[(v, cells[sh,gc,"base",i]) for (sh,gc,t,i),v in cells.items()
               if (sh,gc,t)==(shape,"0",tag) and (sh,gc,"base",i) in cells]
        heap=[v[1] for (sh,gc,t,i),v in cells.items() if (sh,gc,t)==(shape,"1",tag)]
        if args.expected:
            assert len(rows)==len(pairs)==len(heap)==args.expected,(shape,tag,len(rows),len(pairs),len(heap))
        if rows and heap and pairs:
            print(shape,tag,len(pairs),round(median(r[0] for r in rows)/1000,3),
                  round(median(a[0]/b[0] for a,b in pairs),3),
                  round(median(r[2] for r in rows)),round(median(heap)),next(iter(proofs[shape]))[-2][:12])
