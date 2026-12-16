#!/usr/bin/env python3
import re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

def load(path,rounds):
    out=defaultdict(dict)
    for line in Path(path).read_text().splitlines():
        if "MA4252 trial " not in line:
            continue
        d=dict(re.findall(r'(\w+)=("[^"]+"|\S+)',line.split("MA4252 trial ",1)[1]))
        k=(d["temperature"],int(d["size"]),d["live"],int(d["limit"]))
        a=(int(d["round"]),int(d["arm"]))
        assert a not in out[k]
        assert int(d["resident"])==(0 if k[0]=="cold" else int(d["pages"]))
        out[k][a]=(int(d["alloc"]),int(d["ns"]),int(d["sampled"]),int(d["float"]),d["error"],int(d["pages"]))
    assert len(out)==30
    signature={}
    for k,rows in out.items():
        assert set(rows)=={(j,a) for j in range(rounds) for a in range(4)}
        x={v[2:] for v in rows.values()}
        assert len(x)==1
        signature[k]=x.pop()
    return out,signature

n,nf=load(sys.argv[1],6);r,rf=load(sys.argv[2],2)
assert nf==rf
print("temp records live budget stock/sorted/sparse/readonly_alloc stock/sorted/sparse/readonly_ns readonly_wins_vs_stock/6 readonly_wins_vs_sparse/6")
for k,row in sorted(n.items()):
    m=[tuple(round(median(row[q,a][j] for q in range(6))) for j in range(2)) for a in range(4)]
    print(*k,"/".join(str(x[0]) for x in m),"/".join(str(x[1]) for x in m),
          sum(row[q,3][1]<row[q,0][1] for q in range(6)),sum(row[q,3][1]<row[q,2][1] for q in range(6)))
