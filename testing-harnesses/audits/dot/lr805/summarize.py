#!/usr/bin/env python3
"""Comparisons cover all equal-open-budget settings, not the best row."""
import csv
from collections import defaultdict
import json
import sys
keys=("d_rewritten","d_final","d_peak","d_roots_packs")
stat=defaultdict(dict)
for row in csv.DictReader(open(sys.argv[1])):
    if row["target"]!=row["head_cap"]:continue
    k='/'.join([row["corpus"],row["mode"],row["lane"]])
    policy=row["policy"]
    a=tuple(int(row[d]) for d in keys)
    obj=stat[k].setdefault(policy,{"strict":0,"ties":0,"rows":0,"worse":0,"primary":None})
    obj["strict"]+=all(v<=0 for v in a) and any(v<0 for v in a)
    obj["ties"]+=not any(a)
    obj["worse"]+=any(v>0 for v in a)
    obj["rows"]+=1
    if row["target"]==row["rewrite_cap"]==str(4<<20):
        obj["primary"]=dict(zip(keys,a))
assert len(stat)==18
assert all(p["rows"]==6 for v in stat.values() for p in v.values())
print(json.dumps(stat,separators=(",",":"),sort_keys=True))
