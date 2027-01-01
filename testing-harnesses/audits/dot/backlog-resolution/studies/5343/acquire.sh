#!/usr/bin/env bash
set -euo pipefail
root=/tmp/zs-mnist5343;mkdir -p "$root"
for f in t10k-images-idx3-ubyte.gz t10k-labels-idx1-ubyte.gz;do
 if [[ ! -f "$root/$f" ]];then t=$(mktemp "$root/download.XXXXXX");curl -fLsS --retry 2 --max-time 90 "https://storage.googleapis.com/cvdf-datasets/mnist/$f" -o "$t";mv "$t" "$root/$f";fi
done
(cd "$root";printf '%s\n' '9fb629c4189551a2d022fa330f9573f3  t10k-images-idx3-ubyte.gz' 'ec29112dd5afa0611ce80d1b7f02629c  t10k-labels-idx1-ubyte.gz'|md5sum -c -)
python - <<'PY'
import pathlib,hashlib,json
r=pathlib.Path('/tmp/zs-mnist5343');files=[{'name':p.name,'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()} for p in sorted(r.glob('t10k*'))]
print(json.dumps({'mirror':'https://storage.googleapis.com/cvdf-datasets/mnist/','files':files},indent=2))
PY
