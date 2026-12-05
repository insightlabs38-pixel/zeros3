#!/usr/bin/env bash
# From a detached checkout of the pinned DF38 source, call bash run.sh /absolute/run-dir.
set -euo pipefail
experiment=$(cd "$(dirname "$0")" && pwd)
work=$(realpath -m "${1:?absolute experiment directory on a writable non-tmpfs filesystem}")
mkdir -p "$work"/{fixtures,tmp,overlay}
cp "$experiment/corpus.json" "$work/fixtures/manifest.json"
python3 - "$work/fixtures" <<'PY'
import hashlib,json,pathlib,subprocess,sys
d=pathlib.Path(sys.argv[1])
for item in json.loads((d/'manifest.json').read_text()):
    p=d/item['Name']
    if not p.exists():
        subprocess.run(['curl','--fail','--location','--max-time','120',item['URL'],'-o',str(p)],check=True)
    if hashlib.sha256(p.read_bytes()).hexdigest()!=item['SHA256']:
        raise SystemExit(f'digest mismatch: {p}')
PY
test "$(sha256sum zeros3.go | cut -d' ' -f1)" = 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9
python3 - "$experiment" "$work" <<'PY'
import json,pathlib,sys
exp,work=map(pathlib.Path,sys.argv[1:])
files={str(pathlib.Path.cwd()/f'lr27_{k}_test.go'):str(exp/f'{k}_test.go') for k in ('tiny','codec','snapshot')}
(work/'overlay.json').write_text(json.dumps({'Replace':files}))
PY
export LR27_CORPUS="$work/fixtures" TMPDIR="$work/tmp"
go test -overlay "$work/overlay.json" -timeout 15m -count "${COUNT:-1}" -v -run "${FILTER:-^TestLR27TinyObjects$}" . | tee "$work/results.log"
