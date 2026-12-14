#!/usr/bin/env python3
"""Generate line hunks for audit changes only, excluding generated identity sections."""
import re, subprocess, sys, tempfile
from pathlib import Path
a,b,p=map(Path,sys.argv[1:])
owner,audit=[x.read_text() for x in (a,b)]
rules=[r"// Source map\n(?:.*\n)*?(?=// =+\n)",
       r"// BEGIN rgProducerSums\n.*?\n// END rgProducerSums",
       r"// BEGIN rgProducerSource\n.*?\n// END rgProducerSource"]
for r in rules:
    ref=re.search(r,owner,re.S if not r.startswith("// Source map") else 0)
    assert ref,r
    audit,n=re.subn(r,lambda _:ref[0],audit,count=1,flags=re.S if not r.startswith("// Source map") else 0)
    assert n==1,r
with tempfile.TemporaryDirectory() as d:
    file=Path(d)/"end.go"
    file.write_text(audit)
    diff=subprocess.run(["diff","-U3","--label","a/zeros3.go","--label","b/zeros3.go",str(a),str(file)],capture_output=True)
    assert diff.returncode==1 and not diff.stderr
    raw=diff.stdout
for marker in (b"BEGIN rgProducerSource",b"BEGIN rgProducerSums",b"// Source map"):
    assert marker not in raw, marker
p.write_bytes(raw)
