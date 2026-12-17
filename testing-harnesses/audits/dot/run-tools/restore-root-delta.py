#!/usr/bin/env python3
"""Restore checked immutable ZeroS3 root files, reusing verified matches."""
import argparse
import hashlib
import json
import re
import shutil
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

def blob(p):
    h=hashlib.sha1(f"blob {p.stat().st_size}\0".encode())
    with p.open("rb") as fd:
        for b in iter(lambda:fd.read(131072), b""): h.update(b)
    return h.hexdigest()

def main():
    a=argparse.ArgumentParser()
    a.add_argument("manifest", type=Path)
    a.add_argument("previous", type=Path)
    a.add_argument("dest", type=Path)
    x=a.parse_args()
    m=json.loads(x.manifest.read_text())
    repo,ref=m["repository"],m["revision"]
    if repo!="insightlabs38-pixel/zeros3" or not re.fullmatch("[0-9a-f]{40}",ref):
        raise SystemExit("expected the immutable authorized ZeroS3 pin")
    paths={}
    for v in m["files"]:
        p,h=v["path"],v["git_blob"]
        if p in paths or not re.fullmatch(r"(go\.(mod|sum)|zeros3[a-zA-Z0-9_]*\.go)",p) or not re.fullmatch(r"[0-9a-f]{40}",h):
            raise SystemExit(f"unsupported root manifest member: {p}")
        paths[p]=h
    if paths.get("zeros3.go")!=m["engine"]:
        raise SystemExit("engine pin mismatch")
    x.dest.mkdir(parents=True,exist_ok=True)
    def one(row):
        name,want=row
        dst,old=x.dest/name,x.previous/name
        if dst.is_file() and not dst.is_symlink():
            if blob(dst)!=want: raise ValueError(f"existing destination differs: {name}")
            return "already"
        if dst.is_symlink() or dst.exists(): raise ValueError(f"unsafe destination: {name}")
        with tempfile.TemporaryDirectory(dir=x.dest) as d:
            tmp=Path(d)/"incoming"
            if old.is_file() and not old.is_symlink() and blob(old)==want:
                shutil.copyfile(old,tmp)
                mode="reuse"
            else:
                u=f"https://raw.githubusercontent.com/{repo}/{ref}/{name}"
                subprocess.run(["curl","-fSsL","--connect-timeout","10","--max-time","60","--retry","1",u,"-o",str(tmp)],check=True)
                mode="fetch"
            if blob(tmp)!=want: raise ValueError(f"unexpected root blob: {name}")
            tmp.rename(dst)
        return mode
    with ThreadPoolExecutor(max_workers=3) as pool:
        result=list(pool.map(one,sorted(paths.items())))
    for p in x.dest.iterdir():
        if p.name not in paths: raise SystemExit(f"unexpected input {p.name}")
    print(f"Verified {len(paths)} root files at {ref}; engine {m['engine']}; "
          f"{result.count('reuse')} checked reuse, {result.count('fetch')} fetched, {result.count('already')} existing verified.")

if __name__=="__main__": main()
