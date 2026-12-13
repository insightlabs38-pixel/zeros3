import json, statistics, sys
rows=json.load(open(sys.argv[1]))
out={}
for name in sorted({r["Lane"] for r in rows}):
 by={(r["Pair"],r["Arm"]):r for r in rows if r["Lane"]==name}
 assert len(by)==16
 o={}
 for k in ("WallNS","CPUNS"):
  a=[by[i,"before"][k] for i in range(8)]
  b=[by[i,"after"][k] for i in range(8)]
  o[k]={"before_median":statistics.median(a),"after_median":statistics.median(b),
        "paired_ratio":statistics.median(y/x for x,y in zip(a,b)),"wins":sum(y<x for x,y in zip(a,b))}
 out[name]={"bytes":by[0,"before"]["Bytes"],**o}
print(json.dumps(out,indent=2))
