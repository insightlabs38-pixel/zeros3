#!/usr/bin/env python3
import csv,re,sys
w=csv.writer(sys.stdout)
columns="grouped pieces rep detail mode loads alloc cpu wall".split()
w.writerow(columns)
n=0
for line in open(sys.argv[1]):
    if "MA2163 row " not in line:
        continue
    info=dict(re.findall(r"(\w+)=(-?\w+)",line))
    w.writerow([info[k] for k in columns])
    n+=1
assert n==280
