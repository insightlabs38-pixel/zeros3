#!/usr/bin/env python3
import csv,re,sys
w=csv.writer(sys.stdout)
columns="pieces current warm comps rep mode loops alloc cpu wall".split()
w.writerow(columns)
n=0
for line in open(sys.argv[1]):
    if "MA2161 row " not in line:
        continue
    info=dict(re.findall(r"(\w+)=(\w+)",line))
    w.writerow([info[k] for k in columns])
    n+=1
assert n==448
