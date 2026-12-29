#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
bash recovery-support/restore-erofs3448.sh
d="$base/zs-erofs3448"
if ! test -f "$d/writer3463-a.img" || ! echo "514bc70ee027a1fc051d43332b9853e1ab0222e8a4a7e2eaa4171d5c9b9b0cfc  $d/writer3463-a.img"|sha256sum -c --status;then
 python studies/3463/writer.py "$base" > "$d/reproduced3463.json"
 cmp "$d/reproduced3463.json" studies/3463/out/result.json
fi
