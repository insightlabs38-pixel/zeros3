#!/usr/bin/env python3
"""Summarize mirrored MA492 raw process streams; abort incomplete/mismatched work."""
import collections
import math
from pathlib import Path
import re
import statistics
import sys

def parse(path):
    process=0
    data={}
    inputs={}
    for line in path.read_text().splitlines():
        if line.startswith("ok"):
            assert process in data and len(inputs[process])==5
            process+=1
            continue
        if "MA492 input=" in line:
            k=dict(re.findall(r"(\w+)=(\S+)",line))
            val=(k["input"],k["rep"],k["recipe"],k["bytes"])
            assert k["file"] not in inputs.setdefault(process,{})
            inputs[process][k["file"]]=val
        if "MA492 cols=" in line:
            k=dict(re.findall(r"(\w+)=(\S+)",line))
            key=(int(k["cols"]),k["codec"],k["mode"])
            assert k["reads"]=="96"
            row=data.setdefault(process,collections.defaultdict(list))[key]
            assert int(k["repeat"])==len(row)
            row.append(tuple(int(k[field]) for field in ("cpu_ns_op","wall_ns_op","allocated_B_op","allocs_op","gc")))
    assert process==2
    assert inputs[0]==inputs[1]
    assert {(int(n),c,m) for n,c in [(16,"uncompressed"),(16,"zstd"),(128,"uncompressed"),(128,"zstd"),(561,"uncompressed")] for m in ("ordinary","noGC")} == data[0].keys() == data[1].keys()
    assert all(len(rows)==4 for block in data.values() for rows in block.values())
    return data,inputs[0]

def main(raw,variants):
    baseline,expected=parse(raw/f"{variants[0]}.log")
    print("variant\tcols\tcodec\tmode\tmetric\tbase_median\tvar_median\tmatched_process1_ratio\tmatched_process2_ratio\tgeomean_process_ratios")
    for variant in variants[1:]:
        current,inp=parse(raw/f"{variant}.log")
        assert inp==expected
        for key in sorted(baseline[0]):
            for idx,field in enumerate(("cpu_ns_op","wall_ns_op","allocated_B_op","allocs_op","gc")):
                a=[[row[idx] for row in baseline[p][key]] for p in range(2)]
                b=[[row[idx] for row in current[p][key]] for p in range(2)]
                ma,mb=statistics.median(a[0]+a[1]),statistics.median(b[0]+b[1])
                if ma==mb==0: ratios=[1.0,1.0]
                else: ratios=[statistics.median(b[p])/statistics.median(a[p]) for p in range(2)]
                print(variant,*key,field,ma,mb,*(round(r,6) for r in (*ratios,math.sqrt(ratios[0]*ratios[1]))),sep="\t")

if __name__=="__main__":
    main(Path(sys.argv[1]),sys.argv[2:] or ["base","solo","compact","ptr"])
