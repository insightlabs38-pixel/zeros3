import collections
import re
import statistics
import sys
obs=collections.defaultdict(dict)
fields=("held","actual","actual_peak","charged_peak","budget_misses","window_alloc","heap_alloc","cpu","wall","bytes","gets")
for l in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",l))
    if "actual_peak" not in x:continue
    k=int(x["fixture"]),int(x["pair"]);m=int(x["mode"])
    assert m not in obs[k]
    obs[k][m]=x
assert len(obs)==12 and all(len(v)==3 for v in obs.values())
for fixture in sorted({k[0] for k in obs}):
    for mode in (1,2):
        for field in fields:
            a=[int(obs[fixture,i][0][field]) for i in range(4)]
            b=[int(obs[fixture,i][mode][field]) for i in range(4)]
            delta=[y-x for x,y in zip(a,b)]
            print(fixture,mode,field,statistics.median(a),statistics.median(b),(min(delta),max(delta)),sum(y<x for x,y in zip(a,b)))
