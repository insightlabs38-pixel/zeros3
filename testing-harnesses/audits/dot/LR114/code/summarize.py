#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
print("panel\tshape\tmode\tms\tallocated_MB\tpage_reads\troot_hits\tdecoded_page_hits\troot_charge_MB\tpage_frag_charge_MB")
for path in sys.argv[1:]:
    x=defaultdict(list)
    for l in open(path):
        s=l.split()
        if s and s[0]=="LR114CAT":
            _,kind,n,r,rep,mode,t,a,read,root,page,rb,pb=s
            x[kind,int(mode)].append((int(t)/1e6,int(a)/1e6,int(read),int(root),int(page),int(rb)/1e6,int(pb)/1e6))
    for k,v in sorted(x.items()):
        print(Path(path).stem,*k,*(round(median(c),4) for c in zip(*v)),sep="\t")
