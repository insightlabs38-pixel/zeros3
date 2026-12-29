#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-erofs3448.sh
d="$base/zs-erofs3448"
if test -f "$d/legacy-1.img" && echo "804d58ed0430240fbf8d5229a5910f2f7969a8d3fe036f8efe912941424e88e9  $d/legacy-1.img"|sha256sum -c --status;then exit 0;fi
python studies/3456/producer.py "$base" > "$d/reproduced3456.json"
cmp "$d/reproduced3456.json" studies/3456/out/result.json
