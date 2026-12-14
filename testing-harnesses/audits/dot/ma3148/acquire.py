#!/usr/bin/env python3
"""Bounded, verified public npm data; no package installation."""
import base64
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import shutil
import re
import sys
import subprocess
import tarfile

root=Path(__file__).resolve().parent
tmp=root/"tmp"
obj=tmp/"obj"
obj.mkdir(parents=True,exist_ok=True)
raw=root/"raw"
vers=[f"0.{n}.0" for n in (150,151,153,154,156,158,160,161)]
limit=120 << 20
minimum_free=1300 << 20

def fetch(url,maxlen):
    if not url.startswith("https://registry.npmjs.org/three/"):
        raise RuntimeError("unexpected npm origin")
    body=subprocess.run(["curl","--proto","=https","--max-redirs","0","--fail","--silent","--show-error",
                         "--max-time","40","--max-filesize",str(maxlen),url], check=True,capture_output=True).stdout
    if not body or len(body)>maxlen:
        raise RuntimeError("artifact over declared bound")
    return body

def atom(p,b):
    temp=p.with_suffix(p.suffix+".tmp")
    temp.write_bytes(b)
    temp.replace(p)

def reused(row):
    key,sha,n=row
    if not re.fullmatch(r"[0-9a-f]{64}",sha):
        return False
    p=obj/sha
    return p.is_file() and p.stat().st_size==n and hashlib.sha256(p.read_bytes()).hexdigest()==sha


def lookup(ver):
    meta=json.loads(fetch(f"https://registry.npmjs.org/three/{ver}",512<<10))
    expected=f"https://registry.npmjs.org/three/-/three-{ver}.tgz"
    if meta["name"]!="three" or meta["version"]!=ver or meta["dist"]["tarball"]!=expected:
        raise RuntimeError("unexpected registry metadata")
    return {"version":ver,"url":expected,"integrity":meta["dist"]["integrity"]}

lockfile=raw/"tarball-lock.json"
if not lockfile.is_file():
    atom(lockfile,(json.dumps([lookup(v) for v in vers],indent=2)+"\n").encode())
lock=json.loads(lockfile.read_bytes())
if [item["version"] for item in lock]!=vers:
    raise RuntimeError("unexpected pinned release sequence")
for item in lock:
    expected=f"https://registry.npmjs.org/three/-/three-{item['version']}.tgz"
    pref,sep,sri=item["integrity"].partition("-")
    if item["url"]!=expected or pref!="sha512" or not sep or len(base64.b64decode(sri,validate=True))!=64:
        raise RuntimeError("unexpected pinned registry identity")
if sys.argv[1:]==["--lock-only"]:
    print("verified npm lock:",len(lock))
    sys.exit(0)
if sys.argv[1:]:
    raise SystemExit("only --lock-only is recognized")
all_rows=[]
integrity=[]
for item in lock:
    ver=item["version"]
    receipt=tmp/(ver+".verified.json")
    if receipt.is_file():
        previous=json.loads(receipt.read_bytes())
        if previous["version"]!=ver or previous["integrity"]!=item["integrity"] or not all(reused(r) for r in previous["rows"]):
            raise RuntimeError("local cached artifact does not match its witness")
        proof=previous
    else:
        if shutil.disk_usage(tmp).free < minimum_free:
            raise SystemExit("insufficient free disk for bounded fixture acquisition")
        body=fetch(item["url"],20<<20)
        sri="sha512-"+base64.b64encode(hashlib.sha512(body).digest()).decode("ascii")
        if sri!=item["integrity"]:
            raise RuntimeError("registry integrity mismatch")
        proof={"version":ver,"integrity":sri,"wire_bytes":len(body),"rows":[]}
        with tarfile.open(fileobj=io.BytesIO(body),mode="r|gz") as t:
            for m in t:
                path=PurePosixPath(m.name)
                if not m.isfile() or m.size<64<<10 or m.size>16<<20 or path.parts[:2]!=("package","build") or len(path.parts)<3 or ".." in path.parts:
                    continue
                chunk=t.extractfile(m).read()
                if len(chunk)!=m.size:
                    raise RuntimeError("short npm archive member")
                sha=hashlib.sha256(chunk).hexdigest()
                file=obj/sha
                if file.is_file():
                    if not reused((m.name,sha,len(chunk))):
                        raise RuntimeError("hash-named member mismatch")
                else:
                    if sum(p.stat().st_size for p in obj.iterdir())+len(chunk)>limit:
                        raise RuntimeError("fixture byte cap reached")
                    atom(file,chunk)
                proof["rows"].append(["three/"+"/".join(path.parts[1:]),sha,len(chunk)])
        if not proof["rows"]:
            raise RuntimeError("empty selection")
        proof["rows"].sort()
        atom(receipt,(json.dumps(proof)+"\n").encode())
    integrity.append({k:proof[k] for k in ("version","integrity","wire_bytes")})
    all_rows.extend((k,ver,sha,n) for k,sha,n in proof["rows"])
    print(ver,len(proof["rows"]),flush=True)

atom(raw/"tarballs.json",(json.dumps(integrity,indent=2)+"\n").encode())
atom(raw/"manifest.tsv",("".join(f"{k}\t{v}\t{s}\t{n}\n" for k,v,s,n in all_rows)).encode())
