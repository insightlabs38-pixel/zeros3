#!/usr/bin/env python3
"""Build a disposable focused Go test matrix, with exact selected bodies."""
import argparse
from collections import Counter
import hashlib
import errno
import os
import shutil
import json
from pathlib import Path
import re

# Go test registration requires a non-lowercase continuation of these
# names. The owner corpus uses ASCII. Preserve any complex files untouched.
declaration=re.compile(rb"(?m)^func ((?:Test|Benchmark|Fuzz|Example)[A-Z0-9_][A-Za-z0-9_]*)\(")
mentions=re.compile(rb"\b(?:Test|Benchmark|Fuzz|Example)[A-Z0-9_][A-Za-z0-9_]*\b")
# Unexported name: not a test registration entry, function body stays exact.
prefix=b"unregisteredDotAudit"

def h(data):
    return hashlib.sha256(data).hexdigest()

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("pristine")
    p.add_argument("output")
    p.add_argument("keep",nargs="+")
    o=p.parse_args()
    root=Path(o.pristine).resolve(strict=True)
    out=Path(o.output).resolve()
    assert root.is_dir() and out!=root and not out.exists()
    files=sorted(root.iterdir())
    assert all(f.is_file() for f in files), "only the flat pinned owner matrix is supported"
    keep=set(map(str.encode,o.keep))|{b"TestMain"}
    counts=Counter()
    candidates={}
    retained=Counter()
    for f in files:
        data=f.read_bytes()
        if f.suffix==".go":
            counts.update(mentions.findall(data))
        if f.name.endswith("_test.go"):
            candidates[f.name]=data
            retained.update(k for k in declaration.findall(data) if k in keep)
        assert prefix not in data, f"reserved prefix is already in use: {f.name}"
    assert all(retained[x]==1 for x in keep), f"selected entries: {retained}"
    out.mkdir()
    changed=[]
    remaining=Counter()
    for f in files:
        if f.name not in candidates:
            # The owner has //go:embed zeros3.go. Go rejects symlinks as
            # embedded input. A hard link (or exact cross-device copy)
            # is regular without unnecessarily duplicating the engine.
            dest=out/f.name
            if f.name=="zeros3.go":
                src=f.resolve(strict=True)
                try:
                    os.link(src,dest)
                except OSError as exc:
                    if exc.errno!=errno.EXDEV:raise
                    shutil.copyfile(src,dest)
                assert dest.is_file() and not dest.is_symlink()
                assert h(dest.read_bytes())==h(f.read_bytes())
            else:
                dest.symlink_to(f)
            continue
        data=candidates[f.name]
        names=[]
        def repl(m):
            n=m[1]
            if n in keep or counts[n]!=1:
                return m[0]  # Conservative: unselected but referenced names also remain.
            names.append(n.decode())
            return b"func "+prefix+n+b"("
        after=declaration.sub(repl,data)
        if not names:
            (out/f.name).symlink_to(f)
        else:
            (out/f.name).write_bytes(after)
            # Reverse every temporary entry rename and prove all source bytes.
            undo=after
            for n in names:
                named=n.encode()
                a=b"func "+prefix+named+b"("
                assert undo.count(a)==1
                undo=undo.replace(a,b"func "+named+b"(",1)
            assert undo==data
            changed.append({"file":f.name,"original":h(data),"temporary":h(after),"count":len(names)})
        remaining.update(declaration.findall(after))
    assert all(remaining[x]==1 for x in keep)
    print(json.dumps({
        "kept_selected":sorted(k.decode() for k in keep),
        "renamed_unreferenced_entries":sum(r["count"] for r in changed),
        "still_registered_entries":sum(remaining.values()),
        "files":changed,
    },sort_keys=True))
if __name__=="__main__":main()
