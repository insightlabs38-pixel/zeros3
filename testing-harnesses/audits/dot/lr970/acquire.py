"""Acquire only explicitly bounded immutable public Safetensors byte ranges."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
OUT = HERE / "data"
OUT.mkdir(exist_ok=True)
from concurrent.futures import ThreadPoolExecutor

BYTES = 256 << 10
MODELS = {
    "smol": ("HuggingFaceTB/SmolLM2-135M-intermediate-checkpoints", (
        (1440000,"7d524e6e0203ec6caf26212aa04545791720a7f5"),
        (1680000,"0358168bedba488ef105b46bcab4fba876bc4d08"),
        (1920000,"7b33576aa44871e16089e3eb7b108639f3cd6f7d"),
    ), ("model.embed_tokens.weight","model.layers.0.self_attn.q_proj.weight","model.layers.5.mlp.down_proj.weight")),
    "pythia": ("EleutherAI/pythia-70m", (
        (140000,"75712a7276ef7c13ed2d45d39715e11e4bc1fe6d"),
        (142000,"98ed6786d8d131baeb4f687da6a06fbdb9d97bbc"),
        (143000,"de3e4e2d6cbb3b1a51f90fe153ea51fcd8c7c852"),
    ), ("gpt_neox.embed_in.weight","gpt_neox.layers.0.attention.query_key_value.weight","gpt_neox.layers.3.mlp.dense_4h_to_h.weight")),
    "olmo": ("allenai/OLMo-2-0425-1B", (
        (19000,"3796ece5d541492072d7691109a9b5b76dd831e9"),
        (22000,"73a8332f5f249e61473ac89e8e1ee61674cc1fc3"),
        (23000,"51ba6598a9e4e0368d8134d79839aa7e895a1e68"),
    ), ("model.embed_tokens.weight","model.layers.0.self_attn.q_proj.weight","model.layers.5.mlp.down_proj.weight")),
}

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def grab(url, rev, lo, count):
    hi = lo + count - 1
    with tempfile.TemporaryDirectory(dir=OUT) as tmp:
        body, heads = Path(tmp) / "body", Path(tmp) / "headers"
        subprocess.run(
            ["curl", "-fsSL", "--max-time", "22", "--max-filesize", str(count),
             "--range", f"{lo}-{hi}", "-D", str(heads), "-o", str(body),
             f"{url}?download=true&range_sample={lo}-{hi}"],
            check=True,
        )
        hdr = heads.read_text()
        matches = re.findall(r"^content-range: bytes (\d+)-(\d+)/(\d+)$", hdr, re.I|re.M)
        commits = re.findall(r"^x-repo-commit: (.+)$", hdr, re.I|re.M)
        statuses = re.findall(r"^HTTP/\S+ (\d+)\b", hdr, re.M)
        raw = body.read_bytes()
        if len(raw)!=count or not statuses or statuses[-1]!="206" or not commits or commits[-1]!=rev or not matches or tuple(map(int,matches[-1][:2]))!=(lo,hi):
            raise RuntimeError("range, body size, or immutable revision disagrees")
        return raw, int(matches[-1][2])

def collect(job, expected):
    family, repo, step, rev, keys = job
    base = f"https://huggingface.co/{repo}/resolve/{rev}"
    path = "model.safetensors"
    if family=="olmo" and not expected:
        # Check whether this immutable revision uses a shard index.
        index = subprocess.run(["curl","-fsSL","--max-time","12","--max-filesize","1048576",
            f"{base}/model.safetensors.index.json"],capture_output=True)
        weight_map = json.loads(index.stdout)["weight_map"] if index.returncode==0 else {}
    else:
        weight_map={}
    partial=OUT/f".{family}-{step}.json"
    if not expected and partial.exists():
        expected={x["file"]:x for x in json.loads(partial.read_text())}
    rows=[]
    headers={}
    for role,key in zip(("embedding","attention","mlp"), keys, strict=True):
        f=f"{family}-{step}-{role}.raw"
        if expected:
            x=expected[f]
            assert x["rev"]==rev and x["source"].startswith(base+"/") and x["key"]==key and x["count"]==BYTES
            dest=OUT/f
            if not dest.exists() or sha(dest.read_bytes())!=x["sha256"]:
                data,total=grab(x["source"],rev,x["offset"],x["count"])
                assert total==x["total"] and sha(data)==x["sha256"]
                dest.write_bytes(data)
            rows.append(x)
            continue
        url=f"{base}/{weight_map.get(key,path)}"
        if url not in headers:
            prefix,total=grab(url,rev,0,256<<10)
            n=int.from_bytes(prefix[:8],"little")
            assert 0<n<=len(prefix)-8,(url,n)
            headers[url]=json.loads(prefix[8:8+n]),n,total,sha(prefix[:8+n])
        hdr,n,total,header_sha=headers[url]
        spec=hdr[key]
        first,last=spec["data_offsets"]
        assert spec["dtype"] in {"BF16","F16","F32"} and last-first>=BYTES,(url,spec)
        width=4 if spec["dtype"]=="F32" else 2
        relative=((last-first-BYTES)//(4*width))*width
        offset=8+n+first+relative
        assert offset+BYTES<=8+n+last<=total
        data,total2=grab(url,rev,offset,BYTES)
        assert total2==total
        (OUT/f).write_bytes(data)
        rows.append(dict(file=f,family=family,step=step,role=role,rev=rev,key=key,
            dtype=spec["dtype"],shape=spec["shape"],relative=relative,source=url,total=total,
            offset=offset,count=BYTES,sha256=sha(data),header_sha256=header_sha))
    temp=partial.with_suffix(".tmp")
    temp.write_text(json.dumps(rows,indent=2)+"\n")
    temp.replace(partial)
    return rows

if __name__=="__main__":
    mp=HERE/"manifest.json"
    prior={x["file"]:x for x in json.loads(mp.read_text())} if mp.exists() else {}
    jobs=[(family,repo,step,rev,keys) for family,(repo,revs,keys) in MODELS.items() for step,rev in revs]
    with ThreadPoolExecutor(max_workers=2) as pool:
        rows=[x for result in pool.map(lambda j: collect(j,prior),jobs) for x in result]
    assert len(rows)==27 and len({x["file"] for x in rows})==27
    for a in rows:
        for b in (r for r in rows if (r["family"],r["role"])==(a["family"],a["role"])):
            assert (a["shape"],a["relative"],a["dtype"])==(b["shape"],b["relative"],b["dtype"])
    if not prior:
        mp.write_text(json.dumps(rows,indent=2)+"\n")
    print("verified",len(rows),"samples")
