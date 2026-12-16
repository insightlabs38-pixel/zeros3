"""Additional immutable row windows for the interleaved-retirement control."""
import hashlib
import json
from pathlib import Path
import sys
from concurrent.futures import ThreadPoolExecutor

D=Path(__file__).resolve().parent
sys.path.insert(0,str(D.parent/"lr970"))
from acquire import grab

NEW={
  "smol":("HuggingFaceTB/SmolLM2-135M-intermediate-checkpoints",1200000,"365e069c459ebfd503fa6e1b7a491ca23a0e1d2b"),
  "pythia":("EleutherAI/pythia-70m",141000,"3235dc7ddba743420f14030f22dbe2d360806993"),
  "olmo":("allenai/OLMo-2-0425-1B",21000,"47b1dc0a091805981dd8baf814b45bfcc83bd1f8"),
}
OUT=D/"data";OUT.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()

def main():
    meta=D/"manifest.json"
    prior={r["file"]:r for r in json.loads(meta.read_text())} if meta.exists() else {}
    old=json.loads((D.parent/"lr970"/"manifest.json").read_text())
    rows=json.loads((D.parent/"ma4106"/"manifest.json").read_text())
    jobs=[]
    for f,(repo,step,rev) in NEW.items():
        refs={x["role"]:x for x in old if x["family"]==f}
        geo={x["role"]:x for x in rows if x["family"]==f}
        files=[f"{f}-{step}-{role}-rows.raw" for role in ("embedding","attention","mlp")]
        if all(name in prior for name in files):
            for name,role in zip(files,("embedding","attention","mlp"),strict=True):
                p=prior[name];g=geo[role]
                assert (p["revision"],p["step"],p["dtype"],p["shape"],p["row_start"],p["count"])==(
                    rev,step,g["dtype"],g["shape"],g["row_start"],g["count"])
                assert p["source"].startswith(f"https://huggingface.co/{repo}/resolve/{rev}/")
                jobs.append(p)
            continue
        cache={}
        for role,name in zip(("embedding","attention","mlp"),files,strict=True):
            ref,g=refs[role],geo[role]
            tail=ref["source"].rsplit("/",1)[1]
            url=f"https://huggingface.co/{repo}/resolve/{rev}/{tail}"
            if url not in cache:
                prefix,total=grab(url,rev,0,256<<10)
                length=int.from_bytes(prefix[:8],"little")
                assert 0<length<=len(prefix)-8
                cache[url]=(json.loads(prefix[8:8+length]),length+8,total,sha(prefix[:8+length]))
            hd,base,total,digest=cache[url];spec=hd[ref["key"]]
            assert spec["dtype"]==g["dtype"] and spec["shape"]==g["original_shape"]
            w=4 if g["dtype"]=="F32" else 2
            lo,hi=spec["data_offsets"]
            off=base+lo+g["row_start"]*g["shape"][1]*w
            assert off+g["count"]<=base+hi<=total
            jobs.append(dict(family=f,role=role,file=name,dtype=g["dtype"],step=step,shape=g["shape"],
                count=g["count"],original_shape=g["original_shape"],row_start=g["row_start"],
                revision=rev,source=url,offset=off,header_sha256=digest,total=total))
    def retrieve(x):
        dest=OUT/x["file"]
        if "sha256" in x and dest.exists() and sha(dest.read_bytes())==x["sha256"]:return x
        data,total=grab(x["source"],x["revision"],x["offset"],x["count"])
        assert total==x["total"] and len(data)==x["count"]
        h=sha(data)
        if "sha256" in x:assert h==x["sha256"]
        x["sha256"]=h
        dest.write_bytes(data)
        return x
    with ThreadPoolExecutor(max_workers=2) as pool:
        out=list(pool.map(retrieve,jobs))
    assert len(out)==9
    if prior:assert out==list(prior.values())
    else:meta.write_text(json.dumps(out,indent=2)+"\n")
    print("verified",len(out),"extra row windows",sum(x["count"] for x in out),"bytes")

if __name__=="__main__":
    main()
