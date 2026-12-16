"""Acquire bounded row-aligned public slices at matched immutable revisions."""
import hashlib
import json
from pathlib import Path
import sys
from concurrent.futures import ThreadPoolExecutor

D=Path(__file__).resolve().parent
sys.path.insert(0,str(D.parent/"lr970"))
from acquire import grab
OUT=D/"data"
OUT.mkdir(exist_ok=True)
CAP=512<<10

def sha(b):return hashlib.sha256(b).hexdigest()

def get(x,prior):
    w=4 if x["dtype"]=="F32" else 2
    nr,nc=x["shape"]
    row=nc*w
    count=CAP//row
    assert count>0 and nr>=count
    offsetRow=(nr-count)//3
    first=x["offset"]-x["relative"]
    off=first+offsetRow*row
    n=count*row
    assert 0<n<=CAP and first+nr*row<=x["total"] and off+n<=first+nr*row
    f=x["file"].replace(".raw","-rows.raw")
    meta=dict(family=x["family"],role=x["role"],file=f,dtype=x["dtype"],step=x["step"],
              shape=[count,nc],count=n,original_shape=x["shape"],row_start=offsetRow,
              revision=x["rev"],source=x["source"],offset=off,header_sha256=x["header_sha256"],total=x["total"])
    keep=prior.get(f)
    if keep:
        assert all(keep[k]==v for k,v in meta.items())
        path=OUT/f
        if path.exists() and sha(path.read_bytes())==keep["sha256"]:return keep
    raw,total=grab(x["source"],x["rev"],off,n)
    assert total==x["total"] and len(raw)==n
    meta["sha256"]=sha(raw)
    if keep:assert keep==meta
    (OUT/f).write_bytes(raw)
    return meta

def main():
    expect=D/"manifest.json"
    prior={r["file"]:r for r in json.loads(expect.read_text())} if expect.exists() else {}
    rows=json.loads((D.parent/"lr970"/"manifest.json").read_text())
    assert len(rows)==27
    with ThreadPoolExecutor(max_workers=2) as pool:
        out=list(pool.map(lambda x:get(x,prior),rows))
    for r in out:
        assert all((r["dtype"],r["shape"],r["row_start"])==(s["dtype"],s["shape"],s["row_start"])
                   for s in out if (r["family"],r["role"])==(s["family"],s["role"]))
    if prior:assert [prior[r["file"]] for r in out]==out
    else:expect.write_text(json.dumps(out,indent=2)+"\n")
    print("verified",len(out),"row-aligned slices",sum(r["count"] for r in out),"bytes")

if __name__=="__main__":
    main()
