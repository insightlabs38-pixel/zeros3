from collections import defaultdict
from pathlib import Path
from statistics import median
rows=defaultdict(dict)
for line in (Path(__file__).parent/"raw/signed.log").read_text().splitlines():
    if "MA852 " not in line:continue
    d={a:(int(b) if b.isdecimal() else b) for a,b in (v.split("=") for v in line.split("MA852 ",1)[1].split())}
    rows[d["kind"],d["n"]][d["r"],d["m"]]=d
assert len(rows)==12
for k,v in rows.items():
    assert len(v)==14
    h=set()
    for r in range(7):
        assert v[r,0]["rep_reads"]==v[r,1]["rep_reads"] and v[r,0]["hints"]==0
        h.add(v[r,1]["hints"])
    assert len(h)==1
    print(k,"sized actual hints",*h)
    for col in ("cpu","wall","B","N"):
        a=[v[r,0][col] for r in range(7)];b=[v[r,1][col] for r in range(7)]
        print(" ",col,median(a),median(b),round(median(q/p for p,q in zip(a,b)),3),sum(q<p for p,q in zip(a,b)))
