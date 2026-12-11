import collections
import re
import statistics
import sys
data=collections.defaultdict(dict)
for l in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",l))
    if "rows" not in x or "cpu" not in x:continue
    k=int(x["rows"]),x["lane"],int(x["pair"])
    m=int(x["mode"])
    assert m not in data[k]
    data[k][m]=tuple(int(x[k]) for k in ("cpu","wall","alloc"))
assert len(data)==84 and all(len(d)==3 for d in data.values())
for n,lane in sorted({k[:2] for k in data}):
    for mode in (1,2):
        rr=[]
        for j in range(2):
            vals=[data[n,lane,i][mode][j] / data[n,lane,i][0][j] for i in range(7) if data[n,lane,i][0][j]]
            rr.append(tuple(round(fn(vals),3) for fn in (min,statistics.median,max)))
        alloc=[data[n,lane,i][mode][2]-data[n,lane,i][0][2] for i in range(7)]
        print(n,lane,mode,"CPU",rr[0],"wall",rr[1],"alloc_delta_B",(min(alloc),max(alloc)))
