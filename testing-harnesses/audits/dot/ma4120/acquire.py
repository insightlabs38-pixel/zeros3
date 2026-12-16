"""Verify official release checksums and read ordinary ELF payloads without executing them."""
from pathlib import Path,PurePosixPath
import concurrent.futures as cf
import hashlib
import io
import json
import re
import subprocess
import tarfile

D=Path(__file__).resolve().parent
OUT=D/"data";OUT.mkdir(exist_ok=True)
def h(b):return hashlib.sha256(b).hexdigest()
def get(url,ceiling,timeout=18):
    return subprocess.run(["curl","-fsSL","--max-time",str(timeout),"--max-filesize",str(ceiling),url],
        check=True,stdout=subprocess.PIPE).stdout

def acquire(a,old):
    name=a["name"]
    label=a["repo"].split("/")[-1]+"-"+a["tag"]+".elf"
    f=OUT/label
    prior=old.get(label)
    if prior:
        assert prior["url"]==a["url"] and prior["asset_id"]==a["id"] and prior["size"]==a["size"]
        if f.exists() and h(f.read_bytes())==prior["sha256"]:return prior
        expect=prior["archive_sha256"]
    else:
        values=set()
        if a["digest"]:
            assert a["digest"].startswith("sha256:")
            values.add(a["digest"].split(":",1)[1].lower())
        for source in a["checksum_sources"]:
            raw=get(source,1<<20).decode("ascii")
            for l in raw.splitlines():
                m=re.fullmatch(r"([0-9a-fA-F]{64})(?:[ \t]+\*?(.*))?",l.strip())
                if m and (m[2]==name or not m[2] and source.endswith(name+".sha256")):
                    values.add(m[1].lower())
        assert len(values)==1,(a["repo"],a["tag"],values)
        expect=values.pop()
    archive=get(a["url"],min(a["size"],8<<20),24)
    assert len(archive)==a["size"] and h(archive)==expect,(a["repo"],a["tag"])
    if name.endswith(".tar.gz"):
        with tarfile.open(fileobj=io.BytesIO(archive),mode="r:gz") as t:
            matches=[m for m in t.getmembers() if m.isfile() and PurePosixPath(m.name).name=="rg"]
            assert len(matches)==1 and 0<matches[0].size<=16<<20
            with t.extractfile(matches[0]) as b: raw=b.read(16<<20)
    else:raw=archive
    assert raw[:6]==b"\x7fELF\x02\x01" and raw[18:20]==bytes([62,0])
    rec=dict(file=label,repo=a["repo"],tag=a["tag"],asset_id=a["id"],url=a["url"],size=a["size"],
             archive_sha256=expect,sha256=h(raw),elf_size=len(raw))
    if prior:assert prior==rec
    f.write_bytes(raw)
    return rec

if __name__=="__main__":
    p=D/"manifest.json"
    prior={x["file"]:x for x in json.loads(p.read_text())} if p.exists() else {}
    jobs=json.loads((D/"assets.json").read_text())
    with cf.ThreadPoolExecutor(max_workers=2) as w:
        rows=list(w.map(lambda a:acquire(a,prior),jobs))
    if not prior:p.write_text(json.dumps(rows,indent=2)+"\n")
    else:assert rows==list(prior.values())
    for r in rows:print(r["file"],r["elf_size"],r["sha256"])
