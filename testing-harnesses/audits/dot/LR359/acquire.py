import base64
from collections import defaultdict
import hashlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tarfile
import urllib.parse

sets=[("webpack","webpack",5,range(90,93),"lib/"),("eslint","eslint",9,range(18,27),"lib/"),("yaml","yaml",2,range(5,8),"dist/")]
def get(url,limit=20<<20):
    assert url.startswith("https://registry.npmjs.org/")
    return subprocess.run(["curl","--proto","=https","--fail","--silent","--show-error","--max-time","45",
                           "--max-filesize",str(limit),url],capture_output=True,check=True).stdout

root=Path(sys.argv[1]).resolve()
for name,pkg,major,minors,prefix in sets:
    dst=root/name
    dst.mkdir(parents=True,exist_ok=True)
    meta=json.loads(get("https://registry.npmjs.org/"+urllib.parse.quote(pkg,safe="@"),45<<20))
    raw=[]
    for k in meta["versions"]:
        p=k.split(".")
        if len(p)!=3 or not all(x.isdecimal() for x in p):continue
        raw.append((tuple(map(int,p)),k))
    sel=[s for p,s in sorted(raw) if p[0]==major and p[1] in minors][-6:]
    if len(sel)<4:raise ValueError("fewer eligible stable releases than planned")
    rows=[];wire=[]
    keep=None
    by={}
    for ver in reversed(sel):
        dist=meta["versions"][ver]["dist"]
        b=get(dist["tarball"])
        sha512="sha512-"+base64.b64encode(hashlib.sha512(b).digest()).decode()
        if sha512!=dist["integrity"]:raise ValueError("registry wire integrity mismatch")
        wire.append((pkg,ver,len(b),sha512))
        with tarfile.open(fileobj=io.BytesIO(b),mode="r:gz") as t:
            members={m.name[len("package/"):]:m for m in t if m.isfile() and m.name.startswith("package/"+prefix)
                     and m.name.endswith((".js",".mjs",".cjs")) and 4096<=m.size<=512*1024}
            if keep is None:
                keep=sorted(members)[:64]
                if len(keep)<8:raise ValueError("too few independent paths")
            rows_ver=[]
            for key in keep:
                if key not in members:continue
                m=members[key];data=t.extractfile(m).read(m.size+1)
                if len(data)!=m.size:raise ValueError("wrong member size")
                sha=hashlib.sha256(data).hexdigest();p=dst/sha
                if not p.exists():p.write_bytes(data)
                rows_ver.append((pkg+"/"+key,str(sel.index(ver)),ver,sha,str(len(data)),str(p)))
            by[ver]=rows_ver
    for ver in sel:rows.extend(by[ver])
    (dst/"manifest.tsv").write_text("\n".join("\t".join(r) for r in rows)+"\n")
    (dst/"wire.tsv").write_text("\n".join("\t".join(map(str,r)) for r in reversed(wire))+"\n")
    print(name,",".join(sel),"paths",len(keep),"versions",len(rows),"wire_bytes",sum(r[2] for r in wire),flush=True)
