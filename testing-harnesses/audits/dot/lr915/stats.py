from pathlib import Path
from statistics import median
from collections import defaultdict
import re
root=Path(__file__).resolve().parent/"raw"
all_times=defaultdict(dict)
exact=defaultdict(set)
for i in range(4):
    for arm in ("stock","direct"):
        body=(root/f"{i}-{arm}.log").read_text()
        got=set()
        for match in re.finditer(r"LR915 splitter name=(\S+) cpu_ns=(\d+) batches=(\d+)",body):
            name,t,b=match.groups()
            assert name not in got and int(t)>0 and int(b)>0
            got.add(name)
            all_times[name][i,arm]=int(t)/1e6
        for match in re.finditer(r"LR915 exact name=(\S+) bytes=(\d+) round=\d+ arm=\d+ chunks=(\d+) ns=\d+ pipe=(\d+) gated=\d+ physical=(\d+)",body):
            name,*data=match.groups()
            exact[name].add(tuple(map(int,data)))
        assert len(got)==4
for name,rows in sorted(all_times.items()):
    assert len(exact[name])==1 and len(rows)==8
    a=[rows[i,"stock"]for i in range(4)]
    b=[rows[i,"direct"]for i in range(4)]
    print(name,tuple(round(s,3)for s in (median(a),median(b))), "changes",
          [round(100*(y/x-1),2)for x,y in zip(a,b)], "exact",exact[name].pop())
