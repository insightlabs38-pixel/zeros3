import json,re,sys
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=(\w+)")
rows={}
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2762 arm=" not in ln: continue
 d=dict(rx.findall(ln))
 k=(d["arm"],int(d["pair"]))
 assert k not in rows
 rows[k]=d
assert len(rows)==12
a,b=([rows[x,i] for i in range(6)] for x in ("owner","inventory"))
for d in a+b:
 assert int(d["overlap"])>0 and int(d["retained"])==8256
def stat(k):
 x,y=([int(d[k]) for d in z] for z in (a,b))
 return dict(owner=x,inventory=y,ratio=median([j/i for i,j in zip(x,y)]),
             losses=sum(j>i for i,j in zip(x,y)))
out={k:stat(k) for k in ("overlap","write_p95_ns","write_max_ns","elapsed_ns")}
g=out["write_p95_ns"]
out["fails_publisher_gate"]=g["ratio"]>1.10 and g["losses"]>=5
print(json.dumps(out,indent=2,sort_keys=True))
