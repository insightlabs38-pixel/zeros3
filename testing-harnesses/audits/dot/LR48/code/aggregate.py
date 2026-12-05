#!/usr/bin/env python3
import pathlib, re, statistics, sys
root=pathlib.Path(sys.argv[1])
rows=[x.split("\t") for x in root.joinpath("replay-final.txt").read_text().splitlines() if x.startswith(("br\t","lz4\t","frame\t"))]
for k in ["br","lz4", "frame"]:
    group=[r for r in rows if r[0]==k]
    print(k,len(group),sum(int(r[4]) for r in group),sum(int(r[5]) for r in group))
    if k=="br":
        print("hits",sum(r[-1]=="hit" for r in group),"short",sum(int(r[3])<65536 for r in group),"positive_changes",sum(r[-1]=="hit" and r[4]!=r[5] for r in group))
    if k=="lz4":
        for r in group:
            if r[4]!=r[5]: print("lz4_recipe_price",*r[1:])
for log in ["bench.txt","bench-lz4.txt"]:
    by={}
    for line in root.joinpath(log).read_text().splitlines():
        m=re.match(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op(?:\s+[\d.]+ candidates/op)?\s+(\d+) B/op\s+(\d+) allocs/op",line)
        if m: by.setdefault(m[1],[]).append([float(m[2]),int(m[3]),int(m[4])])
    for k,v in by.items(): print(k,*[statistics.median(a) for a in zip(*v)])
for line in root.joinpath("extended.txt").read_text().splitlines():
    f=line.split("\t")
    if f[0].startswith("checker.") or f[0].startswith("machine."):
        name,wire,body,n,st,rec,idx,q,sel,pre,full,blocks,back=f
        print("range",name,"original",wire,"baseline_recipe",st,"trial_recipe_and_flat_index_lower_bound",int(rec)+int(idx),"select_over_stream",round(int(sel)/int(pre),4),"ranges",q,"max_back",back)
