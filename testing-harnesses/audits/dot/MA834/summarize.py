from pathlib import Path
from statistics import median
import re

p=Path(__file__).parent/"raw"
for f in ("git-ofs","libarchive-ofs","git-ref","libarchive-ref"):
    rows = []
    ids = set()
    for r in range(7):
        pair = []
        for arm in ("base","leaf"):
            data=(p/f"{f}-{r}-{arm}.log").read_text()
            hit=re.findall(r"MA834 fixture=(\S+) rep=([0-9a-f]+) descs=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)",data)
            assert len(hit)==1 and "\nPASS\n" in data
            n,d,c,*vals=hit[0]
            assert n==f
            ids.add((d,c))
            pair.append(list(map(int,vals)))
        rows.append(pair)
    assert len(ids)==1
    for i,key in enumerate(["cpu_us","wall_us","allocated_B","malloc_events"]):
        a,b=[x[0][i] for x in rows],[x[1][i] for x in rows]
        ratio=median(v/u for u,v in zip(a,b))
        print(f"{f:14} {key:13} {median(a):10} {median(b):10} {ratio:.3f} {sum(v<u for u,v in zip(a,b))}/7")
    print("  exact native identity and component count:", *next(iter(ids)))
