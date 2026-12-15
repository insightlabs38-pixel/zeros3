from pathlib import Path
from urllib.request import urlopen
import gzip,hashlib,json

root=Path(__file__).resolve().parent
tmp=root/"tmp"
tmp.mkdir(exist_ok=True)
spec=json.loads((root/"inputs.json").read_bytes())
zero_chunk=bytes(1<<20)
zero_page=bytes(4096)
for row in spec["rows"]:
    visible=row["type"]
    gz=tmp/f"{visible}.gz"
    if gz.is_file():
        compressed=gz.read_bytes()
    else:
        with urlopen(spec["directory"]+row["name"],timeout=50) as r:
            compressed=r.read((24<<20)+1)
    assert len(compressed)<=(24<<20) and hashlib.sha256(compressed).hexdigest()==row["sha256"],visible
    if not gz.is_file():
        pending=gz.with_suffix(".gz.new")
        pending.write_bytes(compressed)
        pending.replace(gz)
    output=tmp/f"{visible}.raw"
    pending=output.with_suffix(".raw.new")
    h=hashlib.sha256()
    n,zero_pages=0,0
    with gzip.open(gz,"rb") as raw,pending.open("wb") as out:
        while b:=raw.read(1<<20):
            n+=len(b)
            assert n<=192<<20,visible
            h.update(b)
            if len(b)==len(zero_chunk) and b==zero_chunk:
                out.seek(len(b),1)
                zero_pages+=256
            else:
                out.write(b)
                zero_pages+=sum(b[i:i+4096]==zero_page for i in range(0,len(b),4096))
        out.truncate(n)
    pending.replace(output)
    print(json.dumps({"type":visible,"compressed_b":len(compressed),"compressed_sha256":row["sha256"],"raw_b":n,"raw_sha256":h.hexdigest(),"raw_zero_4k_pages":zero_pages,"raw_phys_512b":output.stat().st_blocks},sort_keys=True),flush=True)
