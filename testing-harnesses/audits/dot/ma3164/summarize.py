#!/usr/bin/env python3
import json,re,statistics,sys
rows={}
for line in open(sys.argv[1]):
    if "MA3164_LANE " not in line:continue
    r={k:int(v) for k,v in re.findall(r"(\w+)=([0-9]+)",line)}
    key=(r["round"],r["arm"])
    assert key not in rows
    rows[key]=r
rounds=len(rows)//3
assert rounds in (6,7) and len(rows)==rounds*3
assert len({x["bytes"] for x in rows.values()})==1
out={}
for k in ("cpu","wall","allocated"):
    def ratio(a,b):
        return [rows[i,a][k]/rows[i,b][k] for i in range(rounds)]
    def stat(a,b):
        v=ratio(a,b)
        return {"median":statistics.median(v),"lower_pairs":sum(x<1 for x in v),"all_ratios":v}
    out[k]={"candidate_vs_stock":stat(1,0),"same_path":stat(2,0),"candidate_vs_same_path":stat(1,2)}
print(json.dumps({"rounds":rounds,"pack_bytes":rows[0,0]["bytes"],"ratios":out},indent=2))
