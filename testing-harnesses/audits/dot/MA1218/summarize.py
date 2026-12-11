"""Run the four crossed comparisons on observed signed whole-phase counters."""
import collections
import re
import statistics
import sys
c=collections.defaultdict(dict)
for l in open(sys.argv[1]):
    v=dict(re.findall(r"(\w+)=([\w-]+)",l))
    if "budget" not in v or "retained" not in v:continue
    k=int(v["budget"])>>10,v["shape"],int(v["repeat"])
    m=int(v["mode"])
    assert m not in c[k]
    c[k][m]=v
assert len(c)==24 and all(len(v)==4 for v in c.values()),len(c)
fields=("bytes","cpu","wall","hits","loads","retained","charged","residents","gets","wire")
for kib,lane in sorted({k[:2] for k in c}):
    print(f"{kib} KiB, {lane}")
    for base,alt in ((0,1),(2,3),(0,2),(1,3)):
        print(f" {base}->{alt} each metric: base median, alt median, paired delta range")
        for f in fields:
            x=[int(c[kib,lane,i][base][f]) for i in range(4)]
            y=[int(c[kib,lane,i][alt][f]) for i in range(4)]
            d=[b-a for a,b in zip(x,y)]
            print(" ",f,statistics.median(x),statistics.median(y),(min(d),max(d)))
