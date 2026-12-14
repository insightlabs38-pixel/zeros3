import json,re,statistics,sys
d={}
for l in open(sys.argv[1]):
    m=re.search(r'/r(\d+)-(stock|flat|anchor|reference)\.log:',l)
    assert m
    key=int(m[1]),m[2]
    assert key not in d
    d[key]={k:int(v) for k,v in re.findall(r'\b(live|released|ns|cpu|signed_alloc|open_alloc|charge|gc|pause_ns)=(\d+)\b',l)}
assert len(d)==16
out={}
for k in ("stock","flat","anchor","reference"):
    out[k]={}
    for f in ("live","released","ns","cpu","signed_alloc","open_alloc","charge"):
        vals=[d[i,k][f] for i in range(4)]
        out[k][f]=dict(median=statistics.median(vals),
            ratio_stock=statistics.median(vals[i]/d[i,"stock"][f] for i in range(4)),
            ratio_same_stock=statistics.median(vals[i]/d[i,"reference"][f] for i in range(4)),
            values=vals)
print(json.dumps(out,indent=2))
