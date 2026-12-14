#!/usr/bin/env python3
from hashlib import sha256
from pathlib import Path
import json, sys, tarfile
root=Path(sys.argv[1])
out=Path(sys.argv[2])
all={}
for line in (root/'lr874/archive-inputs.sha256').read_text().splitlines():
    digest,name=line.split()
    if not any(k in name for k in ('8.22.0','8.24.0','3.8.7','3.8.9')):continue
    p=root/name
    assert sha256(p.read_bytes()).hexdigest()==digest
    with tarfile.open(p) as f:
        all[p.name]=sorted(m.name.split('/',1)[1] for m in f if m.isfile() and '/' in m.name)
out.write_text(json.dumps(all,sort_keys=True))
