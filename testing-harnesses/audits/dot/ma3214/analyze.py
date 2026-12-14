import json,re,statistics,sys
rows={}
for line in open(sys.argv[1]):
    if "MA3214 interval" not in line:continue
    d={k:int(v) for k,v in re.findall(r"(\w+)=(\d+)",line)}
    key=d["interval_ms"],d["rep"],d["arm"]
    assert key not in rows and d["lists"]==24 and d["writes"]==42
    rows[key]=d
assert len(rows)==36
report={}
for gap in [9,3]:
    report[gap]={}
    for k in ("list_client_p95_ns","list_scheduled_p95_ns","put_client_p95_ns","put_scheduled_p95_ns"):
        a,b,c=([rows[gap,j,i][k] for j in range(6)] for i in range(3))
        report[gap][k]={"median_p95_ns":[statistics.median(x) for x in (a,b,c)],
                        "median_matched_ratio_candidate":statistics.median(y/x for x,y in zip(a,b)),
                        "median_matched_ratio_duplicate":statistics.median(y/x for x,y in zip(a,c)),
                        "candidate_beats_both":sum(y<min(x,z) for x,y,z in zip(a,b,c))}
print(json.dumps(report,indent=2,sort_keys=True))
