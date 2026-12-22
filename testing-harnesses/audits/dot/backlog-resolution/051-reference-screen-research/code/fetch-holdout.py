#!/usr/bin/env python3
"""Fixed held-out raw wheels: two latest stable charset-normalizer releases before DF132 cutoff, the first six manylinux x86_64 ABI files per release. Data only; verified SHA256, no package installation."""
import hashlib,json,re,subprocess,sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
def curl(url):
 return subprocess.run(["curl","-fsSL","--retry","1","--max-time","45",url],stdout=subprocess.PIPE,check=True).stdout
root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
doc=json.loads(curl("https://pypi.org/pypi/charset-normalizer/json"))
releases=sorted(((min(f["upload_time_iso_8601"] for f in fs),v,fs) for v,fs in doc["releases"].items() if fs and re.fullmatch(r"[0-9.]+",v)),reverse=True)
jobs=[]
for t,v,fs in [r for r in releases if r[0]<"2026-12-01"][:2]:
 files=sorted((f for f in fs if f["filename"].endswith(".whl") and "manylinux" in f["filename"] and "x86_64" in f["filename"]),key=lambda f:f["filename"])[:6]
 for f in files:
  jobs.append((v,f))
def fetch(job):
 v,f=job;data=curl(f["url"])
 assert hashlib.sha256(data).hexdigest()==f["digests"]["sha256"]
 p=root/v/f["filename"];p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(data)
 return (v,f["filename"],len(data),hashlib.sha256(data).hexdigest(),f["url"])
with ThreadPoolExecutor(max_workers=4) as pool: rows=list(pool.map(fetch,jobs))
assert len(rows)>=8
(root/"manifest.tsv").write_text("".join("\t".join(map(str,r))+"\n" for r in rows))
print("holdout",len(rows),sum(r[2] for r in rows),"versions",sorted({r[0] for r in rows}))
