#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780;d="$base/zs-sif3530";mkdir -p "$d/program"
bash recovery-support/restore-squashfs3511.sh
if ! test -f "$base/zs-erofs3448/hybrid3495-original-a.img";then python studies/3495/writer.py "$base" "$base/zs-erofs3448/source" original >"$d/erofs-replay.json";cmp studies/3495/out/original.json "$d/erofs-replay.json";fi
if python - "$d" <<'PY'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1])
for x in json.load(open('studies/3530/out/result.json')):
 p=d/(x['Profile']+'-a.sif');assert p.is_file()and hashlib.sha256(p.read_bytes()).hexdigest()==x['SHA256']
PY
then exit 0;fi
cp studies/3530/producer.go "$d/program/main.go";cp studies/3530/go.mod studies/3530/go.sum "$d/program/"
export GOMODCACHE="$d/modcache" GOCACHE=/tmp/zs-resume/cache GOPATH="$d/gopath" GOTOOLCHAIN=local GOMAXPROCS=2
(cd "$d/program"; "$base/zs-dot.xdz0Ui/toolchain/go/bin/go" run . "$base") > "$d/reproduced3530.json"
cmp studies/3530/out/result.json "$d/reproduced3530.json"
