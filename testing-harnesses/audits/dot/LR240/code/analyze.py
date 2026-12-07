#!/usr/bin/env python3
"""Independent fixture-level holdout; fit only on the predefined Lua/nginx pair."""
import json
import statistics as S
import sys

def features(x,model):
    if model=="token":
        return [x["tokens"]]
    return [1.0,x["tokens"]/1000,x["output_B"]/1024,x["program_B"]/1024]

def predict(x,coefs,model):
    if model=="stock":
        return x["stock_estimate_ns"]
    return sum(a*b for a,b in zip(features(x,model),coefs))

def nnls(rows,model):
    F=[features(x,model) for x in rows]
    Y=[x["median_checked_ns"] for x in rows]
    b=[0.0]*len(F[0])
    # Coordinate descent, deterministic; all implementations are stdlib.
    for _ in range(300):
        for j in range(len(b)):
            den=sum(x[j]*x[j] for x in F)
            num=sum(x[j]*(y-sum(x[k]*b[k] for k in range(len(b)) if j!=k))
                    for x,y in zip(F,Y))
            b[j]=max(0,num/den) if den else 0
    return b

s=[json.loads(l[6:]) for l in open(sys.argv[1]) if l.startswith("LR240 ")]
train=[x for x in s if x["family"] in ("lua","nginx")]
test=[x for x in s if x["family"]=="zlib"]
assert train and test
for model in ("stock","token","token-byte-program"):
    c=nnls(train,model) if model!="stock" else []
    for name,rows in (("train",train),("holdout",test)):
        y=[x["median_checked_ns"] for x in rows]
        p=[predict(x,c,model) for x in rows]
        rel=sorted(abs(a-b)/a for a,b in zip(y,p))
        print(json.dumps(dict(model=model,set=name,n=len(rows),coeffs=c,
          absolute_error_p50_pct=100*S.median(rel),absolute_error_p95_pct=100*rel[len(rel)*95//100],
          total_ratio=sum(p)/sum(y),max_actual=max(y),max_predicted=max(p)),sort_keys=True))
