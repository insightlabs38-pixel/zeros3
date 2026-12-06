#!/usr/bin/env python3
"""Replay actual worker-service samples, with explicit synthetic arrival/tail lanes."""
from collections import defaultdict
from credits84 import BUF, Job, pct, simulate, units
from statistics import median
import argparse
import csv
import random
import sys

def samples(lines):
    result=defaultdict(list)
    for line in lines:
        if not line.startswith("STAGE84\t"):
            continue
        _,asset,width,stage,n,ns=line.strip().split("\t")
        if int(n)==BUF:
            result[stage].append(max(1,int(ns)//1000))
    assert result["hash"] and result["write"]
    return result

def workload(kind, seed, service):
    rng=random.Random(seed)
    jobs=[]
    for i in range(16):
        short=i%4<2
        count=(1+i%3) if short else (48+16*(i%4))
        arrival=(i//4)*1100+rng.randrange(250)
        if kind!="mixed":
            arrival=(6500 if short else 0)+(i//4)*350+rng.randrange(200)
        stages=[]
        for n in range(count):
            h=rng.choice(service["hash"])
            d=rng.choice(service["write"])
            if kind=="staggered-tail" and (n+7*i)%29==0:
                d*=25
            stages.append((h,d))
        jobs.append(Job(arrival,stages,250))
    return jobs

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("stage_log")
    args=ap.parse_args()
    units()
    with open(args.stage_log) as f:
        service=samples(f)
    for stage,data in service.items():
        print(f"{stage}: n={len(data)} p50={median(data)} p90={pct(data,.9)} max={max(data)} us",file=sys.stderr)
    output=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    output.writerow("shape workers seed policy peak wall_us short_p50_us short_worst_us p95_slowdown wall_ratio short_median_ratio".split())
    policies=(("per8",8,128,True),("per4",4,64,True),("shared16",8,16,True),("shared32",8,32,True),("shared48",8,48,True),("greedy16",8,16,False),("shared16-local2",2,16,True))
    for kind in ("mixed","staggered","staggered-tail"):
        for workers in ((2,1),(1,2),(2,2)):
            for seed in (2926,62037,4101,9012,36108):
                jobs=workload(kind,seed,service)
                solo=[simulate([Job(0,j.stages,0)],8,8,workers=workers)[1]+j.final for j in jobs]
                for idx,(tag,l,g,f) in enumerate(policies):
                    peak,wall,times=simulate(jobs,l,g,workers=workers,fair=f)
                    shorts=[t for t,j in zip(times,jobs) if len(j.stages)<=4]
                    short=median(shorts)
                    if idx==0:
                        base,base_short=wall,short
                    output.writerow((kind,f"{workers[0]}+{workers[1]}",seed,tag,peak,wall,short,max(shorts),round(pct([t/s for t,s in zip(times,solo)],.95),4),round(wall/base,4),round(short/base_short,4)))
if __name__=="__main__":
    main()
