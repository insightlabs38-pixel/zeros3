#!/usr/bin/env python3
"""Acquire bounded byte ranges from pinned public Safetensors files."""
from pathlib import Path
import concurrent.futures
import hashlib
import json
import re
import struct
import sys
import time
import urllib.request

cfg=json.loads(Path(sys.argv[1]).read_text())
out=Path(sys.argv[2]); out.mkdir(parents=True,exist_ok=True)
heads_only="--headers-only" in sys.argv
extra_only="--validation-only" in sys.argv
large_only="--large-only" in sys.argv
def sha(b): return hashlib.sha256(b).hexdigest()
def do(pair):
    key, x=pair
    assert re.fullmatch(r"[a-zA-Z0-9._/-]+",x["repo"])
    assert re.fullmatch(r"[a-f0-9]{40}",x["sha"])
    assert re.fullmatch(r"[-a-zA-Z0-9.]+\.safetensors",x["file"])
    total=None
    budget=0
    def fetch(off,n):
        nonlocal total,budget
        if not (0<n<=524288 and off>=0): raise ValueError("extent too large")
        budget+=n
        if budget>12*1024*1024:raise ValueError("model slice budget exceeded")
        span=f"{off}-{off+n-1}"
        url=f"https://huggingface.co/{x['repo']}/resolve/{x['sha']}/{x['file']}?download=true&slice={span}"
        req=urllib.request.Request(url,headers={"Range":f"bytes={span}","Accept-Encoding":"identity"})
        for attempt in range(2):
            try:
                with urllib.request.urlopen(req,timeout=21) as response:
                    m=re.fullmatch(r"bytes (\d+)-(\d+)/(\d+)",response.headers.get("Content-Range",""))
                    if response.status!=206 or not m or tuple(map(int,m.groups()[:2]))!=(off,off+n-1):
                        raise ValueError(f"range contract failed for {key} {span}")
                    lim=int(m.group(3))
                    if total is not None and total!=lim:raise ValueError("whole size changed")
                    total=lim
                    data=response.read(n+1)
                    if len(data)!=n:raise ValueError("short/long extent")
                    return data
            except (TimeoutError, urllib.error.URLError) as e:
                if attempt or getattr(e,"code",None) in (401,403,404):raise
                time.sleep(0.4)
    hsz,=struct.unpack("<Q",fetch(0,8))
    if not 0<hsz<=524288: raise ValueError("header size cap")
    hdr=fetch(8,hsz)
    fmt=json.loads(hdr)
    (out/(key+".header.json")).write_bytes(hdr)
    if heads_only:
        print(key,x["stage"],x["sha"],total,len(fmt),flush=True)
        return
    spec=cfg["tensor_roles"][x["family"]]
    if large_only:
        k=cfg["large"]["role"]
        spec={k:spec[k]}
    q=[]
    for role,name in spec.items():
        t=fmt[name]
        w={"F32":4,"F16":2,"BF16":2}[t["dtype"]]
        n0,n1=t["shape"]
        a,b=t["data_offsets"]
        stride=n1*w
        if b-a!=stride*n0:raise ValueError("bad model geometry")
        take=min(n0//2,524288//stride)
        if take<48:raise ValueError("insufficient matrix rows")
        if large_only:
            start=cfg["large"]["start"]
            lrows=cfg["large"]["rows"]
            if start<0 or start+lrows>n0: raise ValueError("large lane out of tensor")
            partitions=[("large",start,lrows)]
        elif extra_only:
            start = n0//2 + take
            vtake=min(take,n0-start)
            if vtake<48: continue
            partitions=[("validation",start,vtake)]
        else:
            partitions=[("fit",0,take),("holdout",n0//2,take)]
        for part,start,numrows in partitions:
            off=8+hsz+a+start*stride
            size=numrows*stride
            dat=b"".join(fetch(off+i,min(524288,size-i)) for i in range(0,size,524288))
            fn=f"{key}-{role}-{part}.bin"
            (out/fn).write_bytes(dat)
            q.append(dict(role=role,name=name,dtype=t["dtype"],rows=numrows,cols=n1,start_row=start,cohort=part,off=off,n=size,source_file_bytes=total,sha256=sha(dat),file=fn,header_sha256=sha(hdr)))
    (out/(key+(".large.json" if large_only else (".validation.json" if extra_only else ".json")))).write_text(json.dumps(dict(x, slices=q),indent=2)+"\n")
    print(key,x["stage"],x["sha"],total,len(q),budget,flush=True)
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as e:
    list(e.map(do,[(k,x) for k,x in cfg["models"].items() if not large_only or k in cfg["large"]["models"]]))
