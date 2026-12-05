#!/usr/bin/env python3
"""Reproduce the exact bounded public ranges listed in the frozen receipt."""
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import csv,hashlib,re,subprocess,sys
manifest=Path(sys.argv[1])
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
cache=Path(sys.argv[3]) if len(sys.argv)>3 else out
def get(row):
    name=row['name']+'.bin'; p=out/name
    want=row['sha256']; a=int(row['offset']); n=int(row['bytes']); total=int(row['object_bytes'])
    for f in (p,cache/name):
        if f.is_file():
            data=f.read_bytes()
            if hashlib.sha256(data).hexdigest()==want:
                if f!=p:p.write_bytes(data)
                return
    path=f"https://huggingface.co/{row['repo']}/resolve/{row['rev']}/{row['object']}"
    data=p.with_suffix(".partial"); h=p.with_suffix(".headers")
    cmd=['curl','-fsSL','-m','40','--max-filesize',str(n),'-D',str(h),'-o',str(data)]
    if not (a==0 and n==total):cmd+=['--range',f'{a}-{a+n-1}']
    subprocess.run(cmd+[path+f'?download=true&slice={a}-{n}'],check=True)
    if not (a==0 and n==total):
        expected=rf'^content-range: bytes {a}-{a+n-1}/{total}\s*$'
        if not re.search(expected,h.read_text(),re.I|re.M):raise ValueError(f"wrong range: {name}")
    b=data.read_bytes()
    if len(b)!=n or hashlib.sha256(b).hexdigest()!=want:raise ValueError(f"content disagrees: {name}")
    data.rename(p);h.unlink()
with manifest.open() as f:rows=list(csv.DictReader(f,delimiter='\t'))
with ThreadPoolExecutor(max_workers=3) as ex:
    list(ex.map(get, rows))
(out/'manifest.tsv').write_bytes(manifest.read_bytes())
print(f"{len(rows)} pinned input rows checked")
