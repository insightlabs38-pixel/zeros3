import json,re,sys
from collections import defaultdict
from statistics import median
from pathlib import Path
def summary(src,tag,base,arms,pairs,shapes):
    rows=defaultdict(dict)
    for l in Path(src).read_text().splitlines():
        if tag+" shape=" not in l:continue
        d=dict(re.findall(r"(\w+)=([\w-]+)",l))
        k=d.pop("shape"),d.pop("budget"),d.pop("phase")
        x=d.pop("arm"),int(d.pop("pair"))
        assert x not in rows[k]
        rows[k][x]={k:int(v) for k,v in d.items()}
    assert set(k[0] for k in rows)==set(shapes)
    out={}
    for k,r in sorted(rows.items()):
        assert len(r)==pairs*len(arms),(k,len(r))
        assert len({x["requests"] for x in r.values()})==len({x["bytes"] for x in r.values()})==1
        o={}
        for arm in arms:
            z={}
            for f in ("cpu","wall","alloc"):
                a,b=([r[x,p][f] for p in range(pairs)] for x in (base,arm))
                z[f]=dict(values=b,ratio=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)),delta=median(y-x for x,y in zip(a,b)))
            o[arm]=z
        out["/".join(k)]=o
    return out
if __name__=="__main__":
    out=summary(sys.argv[1],"MA2798","owner",("owner","placebo","old-skip","guarded"),6,("tiny",))
    assert len(out)==6
    print(json.dumps(out,indent=2))
