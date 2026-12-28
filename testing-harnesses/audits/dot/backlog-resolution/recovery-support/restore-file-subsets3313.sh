#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;dest="$base/zs-file-subsets3313";p=/tmp/zs-chdb3306
verify(){ python - "$dest" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1]);r=json.load(open('studies/3313/out/result.json'))
for x in r:
 q=p/x['file'];assert q.is_file() and hashlib.sha256(q.read_bytes()).hexdigest()==x['sha']
PY
}
if verify;then exit 0;fi
bash recovery-support/restore-annotated-file3307.sh
# If the 3307 output already existed, its restore wrapper may skip the tool.
# Its pinned wheel is only needed for regeneration; don't silently substitute.
if ! test -f "$p/lib/chdb/_chdb.abi3.so";then
 mkdir -p "$p";curl -fLsS --max-time 120 'https://files.pythonhosted.org/packages/d6/d8/702d73bbed34fd97d26c5882ba5e2c92cd722ac9fde8a9caa741f574b3f4/chdb_core-26.12.0-cp39-abi3-manylinux1_x86_64.manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_5_x86_64.whl' -o "$p/core.whl"
 echo "018fd6d957fa9c3d70f1aa93cad9c0aa944a38187eb57a7273b6c6d0a8539e4d  $p/core.whl"|sha256sum -c
 python - "$p" <<'PY'
import zipfile,pathlib,sys
p=pathlib.Path(sys.argv[1]);z=zipfile.ZipFile(p/'core.whl');assert sum(x.file_size for x in z.infolist())<900<<20
for x in z.infolist():
 q=pathlib.PurePosixPath(x.filename);assert not q.is_absolute() and '..' not in q.parts
z.extractall(p/'lib')
PY
fi
PYTHONPATH="$p/lib" python studies/3313/producer.py "$base/zs-file-reference3138" "$dest" > "$dest/restore-manifest.json";cmp "$dest/restore-manifest.json" studies/3313/out/result.json;verify
