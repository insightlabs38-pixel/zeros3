from collections import defaultdict
from statistics import median
from sys import argv
for fn in argv[1:]:
    panels=defaultdict(lambda:defaultdict(dict))
    for line in open(fn):
        _,r,arm,phase,k,n,count,ing,total,alloc,sha=line.split()
        panels[phase,int(k),int(n)][int(r)][arm]=(int(count),int(ing),int(total),int(alloc),sha)
    for cell,rounds in sorted(panels.items()):
        for r,v in rounds.items():
            assert "base" in v and "candidate" in v
            assert len({x[0] for x in v.values()})==1 and len({x[4] for x in v.values()})==1
        print(cell,len(rounds),{arm:[round(median(v[arm][i]/v["base"][i] for v in rounds.values()),3) for i in (1,2,3)] for arm in ("candidate","aa") if all(arm in v for v in rounds.values())})
