#!/usr/bin/env python3
"""Evaluate a completely new family without changing either trained model."""
import json
import statistics as S
import sys

def model_predict(row,name,params):
    if name=="stock":
        return row["stock_estimate_ns"]
    if name=="token":
        return params[0]*row["tokens"]
    x=[1.0,row["tokens"]/1000,row["output_B"]/1024,row["program_B"]/1024]
    return sum(a*b for a,b in zip(x,params))

hold=[json.loads(l[6:])for l in open(sys.argv[1])if l.startswith("LR241 ")]
fit={r["model"]:r["coeffs"] for l in open(sys.argv[2]) if (r:=json.loads(l))["set"]=="train"}
assert hold and all(x["family"]=="curl" for x in hold)
for name in ("stock","token","token-byte-program"):
    y=[r["median_checked_ns"] for r in hold]
    p=[model_predict(r,name,fit[name]) for r in hold]
    e=sorted(abs(a-b)/a for a,b in zip(y,p))
    print(json.dumps(dict(model=name,n=len(y),frozen_coeffs=fit[name],error_p50_pct=100*S.median(e),error_p95_pct=e[len(e)*95//100]*100,ratio=sum(p)/sum(y),max_actual=max(y),max_predicted=max(p)),sort_keys=True))
