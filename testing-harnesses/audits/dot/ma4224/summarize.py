"""Count typed-base corrections only at the tested policy grid."""
from pathlib import Path
import re,sys

def read(path):
    rows,base={},{}
    for l in Path(path).read_text().splitlines():
        if ' MA4224 frontier ' in l:
            r=dict(re.findall(r'(\w+)=([^\s]+)',l))
            k=(r.pop("family"),r.pop("geometry"),int(r.pop("weight")))
            assert k not in rows
            rows[k]=r
        elif ' MA4224 base-quotes ' in l:
            r=dict(re.findall(r'(\w+)=([^\s]+)',l))
            base[r['family'],r['mode']]=(int(r["offers"]),int(r["intervals"]))
    assert len(rows)==120 and len(base)==6
    return rows,base

a,b=map(read,sys.argv[1:])
assert a==b
rows,counts=a
for f in ("pythia","olmo"):
    print(f,"actual fixed base spans",counts[f,"base-layout"])
    last=None
    for w in sorted({k[2] for k in rows}):
        q=[rows[f,m,w] for m in ("stock","layout","base-layout")]
        spec=tuple(int(x['zn7']) for x in q)
        if spec!=last or w in (20,360,5120):
            print(w,*(f"{x['zn7']}:{x['bytes']}:{x['cold4']}" for x in q))
            last=spec
    w=360
    s,t,u=(rows[f,m,w]['zn7'] for m in ("stock","layout","base-layout"))
    assert (s,t,u)==("1","1","0")
