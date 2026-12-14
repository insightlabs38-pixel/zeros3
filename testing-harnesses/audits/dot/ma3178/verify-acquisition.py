#!/usr/bin/env python3
from hashlib import sha256
import json
from pathlib import Path

root=Path(__file__).resolve().parent
rows=[line.split("\t") for line in (root/"raw/manifest.tsv").read_text().splitlines()]
keys={r[0] for r in rows}
versions={r[1] for r in rows}
unique={}
for key,ver,h,n in rows:
    p=root/"tmp/obj"/h
    b=p.read_bytes()
    assert len(b)==int(n) and sha256(b).hexdigest()==h
    unique[h]=int(n)
assert len(versions)==10
j=json.loads((root/"raw/tarballs.json").read_text())
lock={t["version"]:t["integrity"] for t in json.loads((root/"raw/tarball-lock.json").read_text())}
assert {t["version"] for t in j}==versions==set(lock)
assert all(t["integrity"]==lock[t["version"]] and t["wire_bytes"]>0 for t in j)
doc={"verified_versions":len(versions),"selected_path_version_rows":len(rows),"paths":len(keys),
     "unique_member_bytes":sum(unique.values()),"unpacked_selected_bytes":sum(int(r[3]) for r in rows),
     "acquired_wire_bytes":sum(t["wire_bytes"] for t in j),"executed_package_code":False}
print(json.dumps(doc,indent=2))
