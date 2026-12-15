from pathlib import Path
import hashlib
import re
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parent
seen=set()
for line in (r/'SHA256SUMS').read_text().splitlines():
    expected,entry=line.split()
    if not re.fullmatch(r'ma3558/archive/[A-Za-z0-9_.-]+',entry) or entry in seen:
        raise ValueError('unexpected archived input')
    seen.add(entry)
    if hashlib.sha256((r.parent/entry).read_bytes()).hexdigest()!=expected:
        raise ValueError('archived input identity mismatch: '+entry)
assert len(seen)==7
b.write_bytes(a.read_bytes())
for f in ('part-port.py','cursor-port.py'):
    subprocess.run([sys.executable,str(r/'archive'/f),str(b)],check=True)
