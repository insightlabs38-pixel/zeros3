#!/usr/bin/env python3
import json,re,statistics,sys

rows={}
for line in open(sys.argv[1]):
    if "MA3168_LANE" not in line:continue
    fields=dict(re.findall(r"(\w+)=([\w-]+)",line))
    key=tuple(int(fields[k]) for k in ("shape","round","arm"))
    assert key not in rows
    rows[key]=fields
assert len(rows)==75
out={}
for n,name in enumerate(("stable_2","stable_12","stable_40","fast_to_slow","slow_to_fast")):
    a=[[rows[n,j,k] for k in range(3)] for j in range(5)]
    def ratios(j,k):
        return [int(row[j]["ns"])/int(row[k]["ns"]) for row in a]
    out[name]={"candidate_vs_stock":statistics.median(ratios(1,0)),
               "same_path_vs_stock":statistics.median(ratios(2,0)),
               "candidate_vs_same_path":statistics.median(ratios(1,2)),
               "grouped_rounds":sum(row[1]["group"]=="true" for row in a),
               "pilot_us":[int(row[1]["pilot_us"]) for row in a],
               "origin_GETs":[int(row[1]["gets"]) for row in a],
               "peak_group_reserve":max(int(row[1]["reserve"]) for row in a)}
print(json.dumps(out,indent=2))
