import re
from collections import defaultdict
from pathlib import Path
from statistics import median
raw=Path(__file__).resolve().parent/"raw"
for shape in ("ext4.raw","squashfs.raw","sqlite-sparse.raw","ext4.gz"):
    results=defaultdict(dict)
    same=set()
    gates=set()
    for p in range(4):
        for a in ("stock","direct"):
            s=(raw/f"{shape}-{p}-{a}.log").read_text()
            put=re.search(r"LR912 exact name=\S+ bytes=(\d+) round=\d+ arm=\d+ chunks=(\d+) ns=(\d+) pipe=(\d+) gated=(\d+) physical=(\d+)",s)
            tm=re.search(r"LR914 usage real=([\d.]+) user=([\d.]+) sys=([\d.]+)",s)
            assert put and tm
            n,c,elapsed,pipe,g,phy=map(int,put.groups())
            wall,user,system=map(float,tm.groups())
            same.add((n,c,pipe,phy))
            if a=="direct":gates.add(g)
            else:assert g==0
            results[p][a]=(elapsed/1e6,1000*(user+system),1000*wall)
    assert len(same)==1
    cols={}
    for i,k in enumerate(("put_wall_ms","process_cpu_ms","process_wall_ms")):
        a=[v["stock"][i] for v in results.values()]
        b=[v["direct"][i] for v in results.values()]
        cols[k]=[round(median(a),2),round(median(b),2),[round(100*(y/x-1),2)for x,y in zip(a,b)]]
    print(shape,cols,"direct_gate_counts",sorted(gates))
