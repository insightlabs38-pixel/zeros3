"""Fetch only six bounded, pinned 2 MiB payload slices, never the full tensor."""
import hashlib
import json
from math import prod
from pathlib import Path
import sys
from concurrent.futures import ThreadPoolExecutor

D=Path(__file__).resolve().parent
sys.path.insert(0,str(D.parent/"lr970"))
from acquire import grab
OUT=D/"data"
OUT.mkdir(exist_ok=True)
N=2<<20

def sha(b):return hashlib.sha256(b).hexdigest()

def get(x,prior):
    w=4 if x["dtype"]=="F32" else 2
    body0=x["offset"]-x["relative"]
    size=prod(x["shape"])*w
    assert size>=N and body0+size<=x["total"]
    off=body0+((size-N)//(2*w))*w
    assert body0<=off and off+N<=body0+size
    f=f'{x["family"]}-{x["role"]}-long.raw'
    row=dict(family=x["family"],role=x["role"],file=f,dtype=x["dtype"],
             revision=x["rev"],source=x["source"],size=N,offset=off,shape=x["shape"],
             source_size=x["total"],header_sha256=x["header_sha256"])
    target=OUT/f
    expected=prior.get(f)
    if expected:
        assert all(expected[k]==v for k,v in row.items())
        if target.exists() and sha(target.read_bytes())==expected["sha256"]:return expected
    data,total=grab(x["source"],x["rev"],off,N)
    assert total==x["total"] and len(data)==N
    row["sha256"]=sha(data)
    if expected:assert row==expected
    target.write_bytes(data)
    return row

def main():
    mp=D/"manifest.json"
    prior={x["file"]:x for x in json.loads(mp.read_text())} if mp.exists() else {}
    mx={"olmo":23000,"pythia":143000}
    all_rows=json.loads((D.parent/"lr970"/"manifest.json").read_text())
    xs=[r for r in all_rows if r["family"] in mx and r["step"]==mx[r["family"]] and r["role"] in {"embedding","mlp"}]
    assert len(xs)==4
    # The OLMo base trajectory is F32. Add an independent BF16 Instruct
    # source from LR964 instead of reinterpreting its original bits.
    bf=[x for x in json.loads((D.parent/"lr964"/"manifest.json").read_text())
        if x["family"]=="olmo" and x["role"] in {"embedding","mlp"}]
    assert len(bf)==2
    sealed=[]
    names=[f'olmo-instruct-{x["role"]}-long.raw' for x in bf]
    if all(f in prior for f in names):
        for x,f in zip(bf,names,strict=True):
            row=prior[f]
            assert (row["dtype"],row["revision"],row["source"],row["size"],row["source_size"],row["header_sha256"])==(
                "BF16",x["revision"],x["url"],N,x["source_size"],x["header_sha256"])
            fp=OUT/f
            if not fp.exists() or sha(fp.read_bytes())!=row["sha256"]:
                data,total=grab(row["source"],row["revision"],row["offset"],N)
                assert total==row["source_size"] and sha(data)==row["sha256"]
                fp.write_bytes(data)
            sealed.append(row)
    else:
        prefix,total=grab(bf[0]["url"],bf[0]["revision"],0,256<<10)
        n=int.from_bytes(prefix[:8],"little")
        assert 0<n<=len(prefix)-8 and all(x["url"]==bf[0]["url"] and
            sha(prefix[:8+n])==x["header_sha256"] and total==x["source_size"] for x in bf)
        hdr=json.loads(prefix[8:8+n])
        for x in bf:
            t=hdr[x["tensor"]]
            assert t["dtype"]=="BF16"
            start,end=t["data_offsets"]
            assert end-start==2*prod(t["shape"])
            xs.append(dict(family="olmo-instruct",role=x["role"],dtype=t["dtype"],
                offset=8+n+start,relative=0,shape=t["shape"],total=total,rev=x["revision"],
                source=x["url"],header_sha256=x["header_sha256"]))
    with ThreadPoolExecutor(max_workers=2) as pool:
        rows=list(pool.map(lambda x:get(x,prior),xs))+sealed
    assert len(rows)==6 and set(prior).issubset({r["file"] for r in rows})
    if len(prior)==len(rows):assert [prior[r["file"]] for r in rows]==rows
    else:mp.write_text(json.dumps(rows,indent=2)+"\n")
    for r in rows:print(r["file"],r["dtype"],r["size"],r["sha256"],flush=True)

if __name__=="__main__":
    main()
