#!/usr/bin/env python3
import sys
from pathlib import Path
from statistics import median
from collections import defaultdict

traces=defaultdict(lambda:defaultdict(lambda:defaultdict(dict)))
for line in Path(sys.argv[1]).read_text().splitlines():
    if "LR716 row " not in line:
        continue
    v=dict(x.split("=",1) for x in line.split("LR716 row ",1)[1].split())
    key=v["source"],v["kind"],int(v["total"])
    rep,mode,seq=(int(v[k]) for k in ("rep","mode","seq"))
    assert int(v["requests"])==48 and seq not in traces[key][rep][mode]
    assert int(v["slice_cache_bytes"])<=int(v["budget"])
    traces[key][rep][mode][seq]=v
assert len(traces)==12
def ratio(a,b):
    return f"{median(x/y for x,y in zip(a,b)):.3f}" if all(b) else f"abs {median(a):g}/{median(b):g}"
for cell, rr in sorted(traces.items()):
    assert set(rr)=={0,1,2}
    for wave_by_mode in rr.values():
        assert set(wave_by_mode)=={0,1,2}
        assert all(set(v)=={0,1,2,3,4} for v in wave_by_mode.values())
    print(*cell)
    for begin,end in ((0,1),(1,2),(2,5),(0,5)):
        for m in (0,1):
            fields=("gets","demand","bytes","cpu","wall","slice_hits")
            stat={}
            for f in fields:
                def values(mode):
                    return [sum(int(rr[i][mode][w][f]) for w in range(begin,end)) for i in range(3)]
                stat[f]= ("/".join(ratio(values(m),values(k)) for k in (0,2))
                          if f!="slice_hits" else f"{median(values(m)):g}")
            high=max(int(rr[i][m][w]["slice_cache_bytes"]) for i in range(3) for w in range(begin,end))
            print(f" waves {begin}..{end-1} arm={m} peak_charge={high} "
                  +" ".join(f"{f}:{v}" for f,v in stat.items()))
