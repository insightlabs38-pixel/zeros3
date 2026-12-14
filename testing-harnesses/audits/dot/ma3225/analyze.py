import json,re,statistics,sys

rows={}
for line in open(sys.argv[1]):
    if "MA3225 delay_ns=" not in line:
        continue
    d={k:int(v) for k,v in re.findall(r"(\w+)=(\d+)",line)}
    pos=d["delay_ns"],d["rep"],d["arm"]
    assert pos not in rows and d["signed"]==60 and d["expired"]==128
    assert d["width"]==[1,4,16,1][d["arm"]]
    rows[pos]=d
assert len(rows)==32
metrics=("expiry_elapsed_ns","put_client_p95_ns","put_scheduled_p95_ns")
out={}
for delay in (0,1200000):
    result={}
    for m in metrics:
        stock,four,sixteen,aa=([rows[delay,j,a][m] for j in range(4)] for a in range(4))
        vals=(stock,four,sixteen,aa)
        result[m]=dict(medians=[statistics.median(x) for x in vals],
                       ratios=[statistics.median(y/x for x,y in zip(stock,mode)) for mode in (four,sixteen,aa)],
                       wins=[sum(y<min(x,z) for x,y,z in zip(stock,mode,aa)) for mode in (four,sixteen)])
    out[delay]=result
print(json.dumps(out,indent=2,sort_keys=True))
