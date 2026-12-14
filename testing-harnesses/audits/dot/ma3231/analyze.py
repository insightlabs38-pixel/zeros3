import json,re,statistics,sys
rows={}
for line in open(sys.argv[1]):
    if "MA3231 delay_ns=" not in line:
        continue
    d={k:int(v) for k,v in re.findall(r"(\w+)=(\d+)",line)}
    key=d["delay_ns"],d["rep"],d["arm"]
    assert key not in rows and d["signed"]==60 and d["expired"]==128
    assert d["width"]==[1,16,1][d["arm"]]
    rows[key]=d
assert len(rows)==24
out={}
for delay in (0,1200000):
    out[delay]={}
    for key in ("expiry_elapsed_ns","put_client_p95_ns","put_scheduled_p95_ns"):
        stock,candidate,aa=([rows[delay,j,x][key] for j in range(4)] for x in range(3))
        out[delay][key]=dict(medians_ns=[statistics.median(a) for a in (stock,candidate,aa)],
                            candidate_matches=[y/x for x,y in zip(stock,candidate)],
                            duplicate_matches=[z/x for x,z in zip(stock,aa)],
                            beats_both=sum(y<min(x,z) for x,y,z in zip(stock,candidate,aa)))
print(json.dumps(out,indent=2,sort_keys=True))
