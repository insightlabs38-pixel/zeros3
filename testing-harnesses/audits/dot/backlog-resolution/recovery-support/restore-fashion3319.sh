#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;dest="$base/zs-fv-fashion3319";src="$base/zs-fashion3319/t10k-images-idx3-ubyte.gz"
verify(){ python - "$dest" <<'PY'
import pathlib,json,hashlib,sys
p=pathlib.Path(sys.argv[1]);r=json.load(open('studies/3319/out/result.json'))
for x in r['receipts']:
 q=p/x['file'];assert q.is_file() and hashlib.sha256(q.read_bytes()).hexdigest()==x['sha']
assert hashlib.sha256((p/'expected.json').read_bytes()).hexdigest()==r['expected_sha']
PY
}
if verify;then exit 0;fi
if ! test -f "$src";then mkdir -p "$(dirname "$src")";curl -fLsS --max-time 60 https://raw.githubusercontent.com/zalandoresearch/fashion-mnist/b2617bb6d3ffa2e429640350f613e3291e10b141/data/fashion/t10k-images-idx3-ubyte.gz -o "$src";fi
test "$(sha256sum "$src"|cut -d' ' -f1)" = 346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073
python studies/3319/producer.py "$src" "$dest" > "$dest/restore-manifest.json";cmp "$dest/restore-manifest.json" studies/3319/out/result.json;verify
