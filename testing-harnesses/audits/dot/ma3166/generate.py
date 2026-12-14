#!/usr/bin/env python3
from hashlib import sha1
from pathlib import Path
import difflib
import sys

base,section,dest=map(Path,sys.argv[1:4])
body=base.read_bytes()
oid=sha1(f"blob {len(body)}\0".encode()+body).hexdigest()
assert oid=="de5f5fbab4ce3d1c919e4d284bf084c8b00271fc"
s=body.decode()
mark="## Online and offline operations\n"
assert s.count(mark)==1
assert "### Scrubbing sealed packs" not in s
revised=s.replace(mark,section.read_text().strip()+"\n\n"+mark,1)
# The original file lacks a final LF; this hunk does not touch EOF.
d=difflib.unified_diff(s.splitlines(keepends=True),revised.splitlines(keepends=True),
    fromfile="a/docs/OPERATIONS.md",tofile="b/docs/OPERATIONS.md",n=4)
dest.write_text("".join(d))
