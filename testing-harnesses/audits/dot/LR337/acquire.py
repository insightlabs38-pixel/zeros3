#!/usr/bin/env python3
"""Reacquire exact F25 manifest objects with registry and per-member hashes. Never unpack paths."""
import base64
import gzip
import hashlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tarfile

families={"typebox":"@sinclair/typebox","vuecore":"@vue/runtime-core","spdx":"spdx-license-list"}

def curl(url,limit):
    assert url.startswith("https://registry.npmjs.org/")
    return subprocess.run(["curl","--proto","=https","--fail","--silent","--show-error","--max-time","40","--max-filesize",str(limit),url],check=True,capture_output=True).stdout

out=Path(sys.argv[1]).resolve()
for label,pkg in families.items():
    rows=[r.split("\t")[:5] for r in (out/"manifests"/f"{label}.tsv").read_text().splitlines()]
    output=out/"corpus"/label
    output.mkdir(parents=True,exist_ok=True)
    byver={}
    for k,vi,v,hashhex,sz in rows:
        byver.setdefault(v,[]).append((k,vi,hashhex,int(sz)))
    result=[]
    for v,entries in byver.items():
        assert all(u.isdecimal() for u in v.split("."))
        meta=json.loads(curl(f"https://registry.npmjs.org/{pkg.replace('/','%2f')}/{v}",3<<20))
        if meta["version"]!=v or meta["name"]!=pkg:
            raise ValueError("registry metadata mismatch")
        dist=meta["dist"]
        wire=curl(dist["tarball"],24<<20)
        integrity="sha512-"+base64.b64encode(hashlib.sha512(wire).digest()).decode()
        if integrity!=dist["integrity"]:
            raise ValueError(f"bad registry integrity {pkg}@{v}")
        with tarfile.open(fileobj=io.BytesIO(wire),mode="r:gz") as t:
            for key,vi,sha,n in entries:
                if label=="spdx":
                    b=wire
                else:
                    assert key.startswith(pkg+"/")
                    m=t.getmember("package/"+key[len(pkg)+1:])
                    if not m.isfile() or m.size!=n:
                        raise ValueError(f"unexpected member {key}")
                    b=t.extractfile(m).read(n+1)
                if len(b)!=n or hashlib.sha256(b).hexdigest()!=sha:
                    raise ValueError(f"bad owned object {label}:{key}@{v}")
                path=output/sha
                if not path.exists(): path.write_bytes(b)
                result.append("\t".join((key,vi,v,sha,str(n),str(path))))
    assert len(result)==len(rows)
    (output/"manifest.tsv").write_text("\n".join(result)+"\n")
    print(label,"versions",",".join(byver),"rows",len(result),flush=True)
