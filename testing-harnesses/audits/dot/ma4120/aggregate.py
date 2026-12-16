from pathlib import Path
from statistics import median
import json
import re
import sys

folder=Path(__file__).resolve().parent
pat=re.compile(r"MA4120 repo=(\S+) section=(\S+) round=(\d+) mode=(\d+) target=(\d+) literals=(\d+) ops=(\d+) copies=(\d+) ns=(\d+) alloc=(\d+) calls=(\d+)")
def read(phase,rounds):
    log=(folder/"raw"/(phase+".log")).read_text()
    assert log.count("MA4120 exact:")==4
    groups={}
    for match in pat.finditer(log):
        repo,sec,*m=match.groups()
        rn,arm,n,lit,ops,copies,ns,b,calls=map(int,m)
        d=groups.setdefault((repo,sec),{})
        assert (rn,arm) not in d
        d[rn,arm]=(n,lit,ops,copies,ns,b,calls)
    assert len(groups)==4
    for d in groups.values():
        assert sorted(d)==[(i,a) for i in range(rounds) for a in range(4)]
        assert len({row[:4] for row in d.values()})==1
    return groups
normal=read("focus",5)
with_race=read("race",1)
assert set(normal)==set(with_race)
out=[]
for (release,section),rows in sorted(normal.items()):
    n,lit,ops,copies=rows[0,0][:4]
    assert (n,lit,ops,copies)==with_race[release,section][0,0][:4]
    evidence=[]
    for arm in range(4):
        mode=[rows[rr,arm] for rr in range(5)]
        evidence.append(dict(arm=arm,active=(arm==1 or arm>=2 and ops*(1<<20)>=n*(8192 if arm==2 else 32768)),
                    median_ns=median(row[4] for row in mode),
                    median_alloc=median(row[5] for row in mode),
                    median_alloc_calls=median(row[6] for row in mode),
                    paired_elapsed_wins=sum(r[4]<rows[rr,0][4] for rr,r in enumerate(mode))))
    out.append(dict(release=release,section=section,target_bytes=n,literals=lit,
                    ops=ops,copies=copies,modes=evidence))
json.dump(out,sys.stdout,indent=2)
print()
