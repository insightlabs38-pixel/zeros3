#!/usr/bin/env python3
from collections import defaultdict
from statistics import median
import sys
x=defaultdict(list)
base={}
for path in sys.argv[1:]:
    panel = path.rsplit("/", 1)[-1].removesuffix(".log")
    for line in open(path):
        s=line.split()
        if not s:
            continue
        if s[0]=="LR112SHAPE":
            _,k,l,m,wire,meta,desc,manifests,payload=s
            base[panel,k,l,m]=int(wire)
        elif s[0]=="LR112PRICE":
            _,k,l,m,method,rep,n,regular,price,wire,e,d,alloc=s
            x[panel,k,l,m,method].append((int(wire),int(e)/1e6,int(d)/1e6))
        elif s[0]=="LR112WHOLE":
            _,k,l,m,rep,regular,wire,e,d=s
            x[panel,k,l,m,"whole-gzip"].append((int(wire),int(e)/1e6,int(d)/1e6))
print("panel\tproject\tlayout\tresidual\tmode\tbaseline_wire\tresult_wire\tencode_ms\tdecode_ms")
for k,v in sorted(x.items()):
    print(*k,base[k[:4]],*(round(median(z),4) for z in zip(*v)),sep="\t")
