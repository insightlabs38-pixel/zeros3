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
BYTES = 512 << 10
MODELS = [
    ("qwen", "Qwen/Qwen3-0.6B", "e6de91484c29aa9480d55605af694f39b081c455"),
    ("smol", "HuggingFaceTB/SmolLM2-135M", "93efa2f097d58c2a74874c7e644dbc9b0cee75a2"),
    ("olmo", "allenai/OLMo-2-0425-1B-Instruct", "48d788eca847d4d7548f375ad03d3c9312f6139e"),
]
ROLES = [
    ("embedding", "model.embed_tokens.weight"),
    ("attention", "model.layers.0.self_attn.q_proj.weight"),
    ("mlp", "model.layers.5.mlp.down_proj.weight"),
]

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

expected_path = HERE / "manifest.json"
expected = json.loads(expected_path.read_text()) if expected_path.exists() else None
prior = {x["file"]: x for x in expected or []}
receipts = []
for label, repo, rev in MODELS:
    url = f"https://huggingface.co/{repo}/resolve/{rev}/model.safetensors"
    if expected is not None:
        records = [x for x in expected if x["family"]==label]
        for x in records:
            assert x["url"]==url and x["revision"]==rev and x["size"]==BYTES
            fp=OUT/x["file"]
            if not fp.exists() or len(fp.read_bytes())!=x["size"] or sha(fp.read_bytes())!=x["sha256"]:
                raw,total=grab(url,rev,x["offset"],x["size"])
                assert sha(raw)==x["sha256"] and total==x["source_size"]
                fp.write_bytes(raw)
            receipts.append(x)
        continue
    prefix,total = grab(url,rev,0,256<<10)
    n = int.from_bytes(prefix[:8],"little")
    assert 0<n<=len(prefix)-8
    hdr = json.loads(prefix[8:8+n])
    for role,key in ROLES:
        tensor = hdr[key]
        start,end = tensor["data_offsets"]
        assert end-start>=BYTES and tensor["dtype"] in ("BF16","F16","F32"), tensor
        dtype = tensor["dtype"]
        word = 4 if dtype=="F32" else 2
        off = 8+n+start+((end-start-BYTES)//4//word)*word
        assert off+BYTES<=8+n+end<=total
        f = f"{label}-{role}.raw"
        raw,total_got=grab(url,rev,off,BYTES)
        assert total_got==total
        (OUT/f).write_bytes(raw)
        receipts.append(dict(family=label,role=role,tensor=key,dtype=dtype,revision=rev,url=url,
            file=f,offset=off,size=BYTES,source_size=total,header_sha256=sha(prefix[:8+n]),
            sha256=sha(raw)))
if expected is not None:
    assert receipts==expected and len(receipts)==len(MODELS)*len(ROLES)
else:
    assert len(receipts)==len(MODELS)*len(ROLES)
    expected_path.write_text(json.dumps(receipts,indent=2)+"\n")
print(*(f'{x["file"]} {x["dtype"]} {x["sha256"]}' for x in receipts),sep="\n")
