#!/usr/bin/env python3
import json
import statistics
import sys

j=json.load(open(sys.argv[1]))
assert j["exact_copies"]==42 and j["short_exits"]==4
report={}
for size in sorted({r["Size"] for r in j["receipts"]}):
    d={(r["Round"],r["Arm"]):r for r in j["receipts"] if r["Size"]==size}
    assert len(d)==21
    assert all(r["Bytes"]==size and r["Blocks"]==size for r in d.values())
    assert len({tuple(r["Proof"]) for r in d.values()})==1
    stats={}
    for metric in ("CPU","Wall","GoBytes","Blocks"):
        base=[d[i,0][metric] for i in range(7)]
        assert all(t>0 for t in base)
        stats[metric]={
            "stock":statistics.median(base),
            "candidate":statistics.median(d[i,1][metric] for i in range(7)),
            "reference":statistics.median(d[i,2][metric] for i in range(7)),
            "candidate_ratio":statistics.median(d[i,1][metric]/base[i] for i in range(7)),
            "same_path_ratio":statistics.median(d[i,2][metric]/base[i] for i in range(7)),
            "candidate_lower_pairs":sum(d[i,1][metric]<base[i] for i in range(7))}
    report[size]=stats
print(json.dumps(report,indent=2))
