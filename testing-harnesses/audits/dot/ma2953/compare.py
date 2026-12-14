from pathlib import Path
from statistics import median
import re,json
rows={}
for f in sorted(Path("raw").glob("pair-*.log")):
    lines=f.read_text().splitlines()
    assert "PASS" in lines,f
    line,=[l for l in lines if "MA2953 lane=" in l]
    d=dict(re.findall(r"(\w+)=([\w.-]+)",line))
    k=(d["lane"],d["arm"],int(d["pair"]))
    assert k not in rows,k
    rows[k]=d
out={}
for lane in ("all-live","partial"):
    pool=[rows[(lane,a,i)] for a in ("control","portfolio")for i in range(7)]
    o={}
    for k in ("picked","written","report","group","packs"):
        z={x[k]for x in pool}
        assert len(z)==1,(lane,k,z)
        o[k]=z.pop()
    assert int(o["picked"])>0 and int(o["written"])>0 if lane=="partial" else int(o["picked"])==0
    assert sum(int(x["signed"])for x in pool)==72
    m={}
    for k in ("alloc","mallocs","wall","cpu"):
        a,b=([int(rows[(lane,arm,i)][k])for i in range(7)]for arm in ("control","portfolio"))
        m[k]={"paired_median":median(v/u for u,v in zip(a,b)),"better":sum(v<u for u,v in zip(a,b)),"medians":[median(a),median(b)]}
    out[lane]={"exact":o,"metrics":m}
assert len(rows)==28
print(json.dumps({"signed":144,"lanes":out},indent=2))
