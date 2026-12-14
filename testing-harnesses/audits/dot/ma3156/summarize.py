#!/usr/bin/env python3
from collections import defaultdict
import json
import re
from statistics import median
import sys

data=defaultdict(dict)
for line in open(sys.argv[1]):
    if "MA3156_LANE " in line:
        row=dict(re.findall(r"(\w+)=([\w-]+)",line))
        data[row["family"]][int(row["round"]),int(row["arm"])]=row
assert set(data)=={"curl","libarchive","plain-control"} and all(len(d)==15 for d in data.values())
out={}
for name,d in data.items():
    metric={}
    for k in ("cpu","wall","alloc"):
        stats=[median(int(d[i,a][k])/int(d[i,0][k]) for i in range(5)) for a in (1,2)]
        metric[k]={"candidate_ratio":stats[0],"same_path_ratio":stats[1],
                   "candidate_lower_pairs":sum(int(d[i,1][k])<int(d[i,0][k]) for i in range(5))}
    out[name]={"object_bytes":int(d[0,0]["size"]),
               "copied_per_read":[int(d[0,a]["copied"])//3 for a in (0,1,2)],
               "direct_per_read":[int(d[0,a]["direct"])//3 for a in (0,1,2)],"ratios":metric}
print(json.dumps(out,indent=2))
