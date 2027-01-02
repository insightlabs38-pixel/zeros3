#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$(realpath "$0")")/../.."
python - <<'PY'
from pathlib import Path
import urllib.request,json,hashlib
for s in Path('studies/5676/out/fixture.sha256').read_text().splitlines():
 h,name=s.split(None,1);p=Path(name)
 if p.exists()and hashlib.sha256(p.read_bytes()).hexdigest()==h:continue
 dist,ver,*_=p.name.split('-');q=json.load(urllib.request.urlopen(f'https://pypi.org/pypi/{dist}/{ver}/json',timeout=30))
 f=next(x for x in q['urls']if x['filename']==p.name);assert f['digests']['sha256']==h
 b=urllib.request.urlopen(f['url'],timeout=60).read();assert hashlib.sha256(b).hexdigest()==h;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
PY
sha256sum -c studies/5676/out/fixture.sha256
PYTHONHASHSEED=0 python studies/5676/reference.py studies/5676/out /tmp/nibabel-5.5.0-py3-none-any.whl /tmp/pysam-0.24.1-cp312-cp312-manylinux_2_24_x86_64.manylinux_2_28_x86_64.whl /tmp/zs-wheel5235/tensorstore-0.1.87-cp312-cp312-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl
