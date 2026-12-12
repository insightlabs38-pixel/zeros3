#!/usr/bin/env python3
"""Recover only checked root Go files from an immutable ZeroS3 archive."""
import argparse
import hashlib
import json
import re
import subprocess
import tarfile
import tempfile
from pathlib import Path

def blob(b):
    return hashlib.sha1(f"blob {len(b)}\0".encode() + b).hexdigest()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("manifest",type=Path)
    p.add_argument("destination",type=Path)
    p.add_argument("--archive",type=Path)
    o=p.parse_args()
    spec=json.loads(o.manifest.read_text())
    repo,ref=spec["repository"],spec["revision"]
    if repo!="insightlabs38-pixel/zeros3" or not re.fullmatch(r"[0-9a-f]{40}",ref):
        raise SystemExit("immutable ZeroS3 revision required")
    expected={}
    for n in spec["files"]:
        path,sha=n["path"],n["git_blob"]
        if not re.fullmatch(r"(go\.(mod|sum)|zeros3[a-zA-Z0-9_]*\.go)",path) or not re.fullmatch(r"[0-9a-f]{40}",sha):
            raise SystemExit(f"unexpected root file {path}")
        if path in expected:
            raise SystemExit(f"duplicate manifest path {path}")
        expected[path]=sha
    if expected.get("zeros3.go")!=spec["engine"]:
        raise SystemExit("engine identity mismatch in manifest")
    prefix=f"zeros3-{ref}/"
    with tempfile.TemporaryDirectory() as d:
        if o.archive is None:
            arc=Path(d)/"base.tar.gz"
            subprocess.run(["curl","-fsSL","--connect-timeout","15","--max-time","180","--retry","2",f"https://codeload.github.com/{repo}/tar.gz/{ref}","-o",str(arc)],check=True)
        else:
            arc=o.archive
        seen={}
        with tarfile.open(arc,"r:gz") as t:
            for n in t:
                if not n.isfile() or not n.name.startswith(prefix):
                    continue
                k=n.name[len(prefix):]
                if k not in expected:
                    continue
                if k in seen:
                    raise SystemExit(f"duplicate archive file {k}")
                b=t.extractfile(n).read()
                if blob(b)!=expected[k]:
                    raise SystemExit(f"unexpected blob {k}")
                seen[k]=b
        if set(seen)!=set(expected):
            raise SystemExit(f"missing root files: {sorted(set(expected)-set(seen))}")
        o.destination.mkdir(parents=True,exist_ok=True)
        for k,b in sorted(seen.items()):
            x=o.destination/k
            if x.exists() and (not x.is_file() or x.is_symlink() or blob(x.read_bytes())!=expected[k]):
                raise SystemExit(f"different existing destination {k}")
        for k,b in sorted(seen.items()):
            x=o.destination/k
            if not x.exists():
                with x.open("xb") as f:
                    f.write(b)
    print(f"Verified {len(expected)} root blobs at {ref}; engine {spec['engine']}.")

if __name__=="__main__":
    main()
